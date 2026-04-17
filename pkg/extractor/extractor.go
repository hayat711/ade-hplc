// Package extractor provides the main data extraction engine
package extractor

import (
	"archive/zip"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/hayat711/ade/pkg/config"
	"github.com/hayat711/ade/pkg/models"
	"github.com/hayat711/ade/pkg/output"
	"github.com/hayat711/ade/pkg/parser/ch"
	"github.com/hayat711/ade/pkg/parser/dx"
	"github.com/hayat711/ade/pkg/parser/rx"
)

// Extractor handles the extraction process
type Extractor struct {
	config     *config.Config
	walker     *Walker
	workerPool *WorkerPool
	stats      *Stats
	mu         sync.RWMutex
	verbose    bool
}

// Stats tracks extraction statistics
type Stats struct {
	FilesScanned   int
	BundlesFound   int
	PairsMatched   int
	FilesExtracted int
	Errors         int
	mu             sync.Mutex
}

// New creates a new extractor with the given configuration
func New(cfg *config.Config) *Extractor {
	return &Extractor{
		config:     cfg,
		walker:     NewWalker(false), // Use new walker with manifest detection
		workerPool: NewWorkerPool(cfg.MaxWorkers),
		stats:      &Stats{},
		verbose:    false,
	}
}

// SetVerbose enables verbose output
func (e *Extractor) SetVerbose(v bool) {
	e.verbose = v
	e.walker.Verbose = v
}

// Run executes the extraction process
func (e *Extractor) Run() (*models.ExtractionStats, error) {
	// Phase 1: Walk directories and discover files
	if e.verbose {
		fmt.Println("\n🔎 Phase 1: Scanning directories...")
	}
	
	for _, dataDir := range e.config.DataDirs {
		if _, err := os.Stat(dataDir); os.IsNotExist(err) {
			if e.verbose {
				fmt.Printf("   ⚠️  Directory not found: %s\n", dataDir)
			}
			continue
		}
		
		if e.verbose {
			fmt.Printf("   📁 Scanning: %s\n", dataDir)
		}
		
		if err := e.walker.WalkDir(dataDir); err != nil {
			if e.verbose {
				fmt.Printf("   ❌ Error scanning directory: %v\n", err)
			}
			e.stats.IncrementErrors()
			continue
		}
	}

	// Get walker stats
	manifestEntries, bundleCount := e.walker.GetStats()
	e.stats.SetScanned(manifestEntries + bundleCount)
	e.stats.SetBundles(bundleCount)

	if e.verbose {
		fmt.Printf("\n   ✅ Scan complete\n")
		fmt.Printf("   Manifest entries: %d\n", manifestEntries)
		fmt.Printf("   Bundle files: %d\n", bundleCount)
	}

	// Diagnostic output
	if e.verbose || bundleCount > 0 {
		e.walker.PrintDiagnostics()
	}

	// Phase 2: Match .dx and .rx pairs
	if e.verbose {
		fmt.Println("\n🔗 Phase 2: Matching file pairs...")
	}
	
	pairs := e.matchPairs()
	e.stats.SetPairsMatched(len(pairs))

	if len(pairs) == 0 {
		if e.verbose {
			fmt.Println("\n   ⚠️  No pairs matched")
			fmt.Println("\n   💡 Troubleshooting tips:")
			fmt.Println("      1. Check if manifest.xml exists in data directory")
			fmt.Println("      2. Verify .dx and .rx files are in same location")
			fmt.Println("      3. Ensure files are valid ZIP archives (PK header)")
			fmt.Println("      4. Check if hashes in manifest match actual files")
		}
		return e.getStats(), nil
	}

	if e.verbose {
		fmt.Printf("   ✅ Found %d pairs to process\n", len(pairs))
	}

	// Phase 3: Extract data using worker pool
	if e.verbose {
		fmt.Println("\n🔧 Phase 3: Extracting and processing data...")
	}
	
	if err := e.workerPool.Process(pairs, e.extractPair); err != nil {
		return e.getStats(), err
	}

	return e.getStats(), nil
}

// matchPairs uses the walker's data to find matching .dx/.rx pairs
func (e *Extractor) matchPairs() []*models.ExtractionJob {
	var pairs []*models.ExtractionJob

	if e.verbose {
		fmt.Printf("\n🔍 Attempting to match pairs...\n")
	}

	// Iterate through all .rx files in the manifest
	for name := range e.walker.NameToHash {
		nameLower := strings.ToLower(name)
		if !strings.HasSuffix(nameLower, ".rx") {
			continue
		}

		// Find corresponding .dx file
		// Match the case of the original filename
		var dxName string
		if strings.HasSuffix(name, ".rx") {
			dxName = strings.TrimSuffix(name, ".rx") + ".dx"
		} else if strings.HasSuffix(name, ".RX") {
			dxName = strings.TrimSuffix(name, ".RX") + ".DX"
		} else {
			// Mixed case, try lowercase
			dxName = name[:len(name)-3] + ".dx"
		}

		// Try to find both files
		rxPath, rxOk := e.walker.FindBundlePath(name)
		dxPath, dxOk := e.walker.FindBundlePath(dxName)

		if !rxOk || !dxOk {
			if e.verbose {
				if !rxOk {
					fmt.Printf("   ❌ RX bundle not found: %s\n", name)
				}
				if !dxOk {
					fmt.Printf("   ❌ DX bundle not found: %s\n", dxName)
				}
			}
			continue
		}

		// Found a match!
		pairs = append(pairs, &models.ExtractionJob{
			Name:   name,
			DxPath: dxPath,
			RxPath: rxPath,
		})

		if e.verbose {
			baseName := name[:len(name)-3] // Remove .rx extension
			fmt.Printf("   ✅ Matched pair: %s\n", baseName)
		}
	}

	if e.verbose {
		fmt.Printf("\n   Total pairs matched: %d\n\n", len(pairs))
	}

	return pairs
}

// extractPair extracts data from a .dx/.rx pair
func (e *Extractor) extractPair(job *models.ExtractionJob) error {
	if e.verbose {
		fmt.Printf("      Processing: %s\n", job.Name)
	}
	
	// Read and open .dx file
	dxData, err := os.ReadFile(job.DxPath)
	if err != nil {
		if e.verbose {
			fmt.Printf("      ❌ Failed to read .dx: %v\n", err)
		}
		e.stats.IncrementErrors()
		return fmt.Errorf("failed to read .dx file: %w", err)
	}

	dxReader, err := zip.NewReader(newReaderAt(dxData), int64(len(dxData)))
	if err != nil {
		if e.verbose {
			fmt.Printf("      ❌ Failed to open .dx archive: %v\n", err)
		}
		e.stats.IncrementErrors()
		return fmt.Errorf("failed to open .dx archive: %w", err)
	}

	// Parse ACMD
	dxParser := dx.New()
	acmd, err := dxParser.ParseFromZip(dxReader)
	if err != nil {
		if e.verbose {
			fmt.Printf("      ❌ Failed to parse ACMD: %v\n", err)
		}
		e.stats.IncrementErrors()
		return fmt.Errorf("failed to parse ACMD: %w", err)
	}

	// Find matching channel
	traceID, err := dx.GetTraceID(acmd, e.config.ChannelFilter)
	if err != nil {
		if e.verbose {
			fmt.Printf("      ⚠️  Channel %s not found, skipping\n", e.config.ChannelFilter)
		}
		return nil // No matching channel, skip silently
	}

	// Read channel data
	chData, err := dx.ReadCHFileFromZip(dxReader, traceID)
	if err != nil {
		if e.verbose {
			fmt.Printf("      ❌ Failed to read .CH file: %v\n", err)
		}
		e.stats.IncrementErrors()
		return fmt.Errorf("failed to read .CH file: %w", err)
	}

	// Parse channel
	chParser := ch.New()
	chParsed, err := chParser.Parse(chData)
	if err != nil {
		if e.verbose {
			fmt.Printf("      ❌ Failed to parse .CH file: %v\n", err)
		}
		e.stats.IncrementErrors()
		return fmt.Errorf("failed to parse .CH file: %w", err)
	}

	// Check exclusion patterns
	if e.shouldExclude(chParsed.Name) {
		if e.verbose {
			fmt.Printf("      ⚠️  Excluded by filter: %s\n", chParsed.Name)
		}
		return nil // Skip excluded
	}

	// Read and parse .rx file
	rxData, err := os.ReadFile(job.RxPath)
	if err != nil {
		if e.verbose {
			fmt.Printf("      ❌ Failed to read .rx: %v\n", err)
		}
		e.stats.IncrementErrors()
		return fmt.Errorf("failed to read .rx file: %w", err)
	}

	rxReader, err := zip.NewReader(newReaderAt(rxData), int64(len(rxData)))
	if err != nil {
		if e.verbose {
			fmt.Printf("      ❌ Failed to open .rx archive: %v\n", err)
		}
		e.stats.IncrementErrors()
		return fmt.Errorf("failed to open .rx archive: %w", err)
	}

	rxParser := rx.New()
	acaml, err := rxParser.ParseFromZip(rxReader)
	if err != nil {
		if e.verbose {
			fmt.Printf("      ❌ Failed to parse ACAML: %v\n", err)
		}
		e.stats.IncrementErrors()
		return fmt.Errorf("failed to parse ACAML: %w", err)
	}

	// Extract peaks EARLY (may be empty for blanks)
	peaks := rx.ExtractPeaks(acaml)

	// ✅ Build outputData BEFORE manual check
	outputData := &models.OutputData{
	X: chParsed,
	Y: peaks, // may be empty
	}

	baseName := strings.TrimSuffix(job.Name, ".rx")
	baseName = strings.TrimSuffix(baseName, ".RX")


	// Check for manual integration
	if rx.HasManualIntegration(acaml) {
		if e.verbose {
        fmt.Printf("      ⚠️  Has manual integration\n")
    }
	// Save to /manual/ subdirectory
	manualDir := filepath.Join(e.config.OutputDir, "manual")
	if err := os.MkdirAll(manualDir, 0755); err != nil {
		e.stats.IncrementErrors()
		return fmt.Errorf("failed to create manual dir: %w", err)
	}
	manualWriter := output.New(manualDir)
	for _, format := range e.config.OutputFormats {
		if err := manualWriter.Write(outputData, baseName, format); err != nil {
		if e.verbose {
			fmt.Printf("      ❌ Failed to write manual %s: %v\n", format, err)
		}
		e.stats.IncrementErrors()
		}
	}
	return nil // Skip in main automated pipeline
	}

	// if len(peaks) == 0 {
	// 	if e.verbose {
	// 		fmt.Printf("      ⚠️  No peaks found, skipping\n")
	// 	}
	// 	return nil // No peaks found
	// }

	
	baseName = strings.TrimSuffix(baseName, ".RX")
	writer := output.New(e.config.OutputDir)

	for _, format := range e.config.OutputFormats {
		if err := writer.Write(outputData, baseName, format); err != nil {
			if e.verbose {
				fmt.Printf("      ❌ Failed to write %s: %v\n", format, err)
			}
			e.stats.IncrementErrors()
			return fmt.Errorf("failed to write %s output: %w", format, err)
		}
	}

	e.stats.IncrementExtracted()
	
	if e.verbose {
		fmt.Printf("      ✅ Extracted: %s (%d peaks)\n", baseName, len(peaks))
	}
	
	return nil
}

// shouldExclude checks if a sample name should be excluded
func (e *Extractor) shouldExclude(name string) bool {
	lowerName := strings.ToLower(name)
	for _, pattern := range e.config.ExcludePattern {
		if strings.Contains(lowerName, strings.ToLower(pattern)) {
			return true
		}
	}
	return false
}

// getStats returns a copy of the current statistics
func (e *Extractor) getStats() *models.ExtractionStats {
	e.stats.mu.Lock()
	defer e.stats.mu.Unlock()

	return &models.ExtractionStats{
		FilesScanned:   e.stats.FilesScanned,
		BundlesFound:   e.stats.BundlesFound,
		PairsMatched:   e.stats.PairsMatched,
		FilesExtracted: e.stats.FilesExtracted,
		Errors:         e.stats.Errors,
	}
}

// Stats methods
func (s *Stats) IncrementScanned() {
	s.mu.Lock()
	s.FilesScanned++
	s.mu.Unlock()
}

func (s *Stats) SetScanned(count int) {
	s.mu.Lock()
	s.FilesScanned = count
	s.mu.Unlock()
}

func (s *Stats) IncrementBundles() {
	s.mu.Lock()
	s.BundlesFound++
	s.mu.Unlock()
}

func (s *Stats) SetBundles(count int) {
	s.mu.Lock()
	s.BundlesFound = count
	s.mu.Unlock()
}

func (s *Stats) SetPairsMatched(count int) {
	s.mu.Lock()
	s.PairsMatched = count
	s.mu.Unlock()
}

func (s *Stats) IncrementExtracted() {
	s.mu.Lock()
	s.FilesExtracted++
	s.mu.Unlock()
}

func (s *Stats) IncrementErrors() {
	s.mu.Lock()
	s.Errors++
	s.mu.Unlock()
}

// readerAt implements io.ReaderAt for []byte
type readerAt struct {
	data []byte
}

func newReaderAt(data []byte) *readerAt {
	return &readerAt{data: data}
}

func (r *readerAt) ReadAt(p []byte, off int64) (n int, err error) {
	if off >= int64(len(r.data)) {
		return 0, fmt.Errorf("EOF")
	}
	n = copy(p, r.data[off:])
	return n, nil
}