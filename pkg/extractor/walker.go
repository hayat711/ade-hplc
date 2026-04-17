package extractor

import (
	"archive/zip"
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Walker handles directory traversal and file discovery
type Walker struct {
	NameToHash map[string]string   // filename -> MD5 hash
	HashToPath map[string]string   // MD5 hash -> file path
	Verbose    bool
}

// FileSet represents the manifest XML structure (case-insensitive)
type FileSet struct {
	XMLName xml.Name `xml:""`
	Files   Files    `xml:"Files"`
}

type Files struct {
	File []File `xml:"File"`
}

type File struct {
	Name string `xml:"Path,attr"`
	Hash string `xml:"Identifier,attr"`
}

// NewWalker creates a new directory walker
func NewWalker(verbose bool) *Walker {
	return &Walker{
		NameToHash: make(map[string]string),
		HashToPath: make(map[string]string),
		Verbose:    verbose,
	}
}

// WalkDir recursively walks a directory tree and discovers manifests and bundles
func (w *Walker) WalkDir(root string) error {
	if w.Verbose {
		fmt.Printf("🔍 Walking directory: %s\n", root)
	}

	return filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			if w.Verbose {
				fmt.Printf("⚠️  Error accessing %s: %v\n", path, err)
			}
			return nil // Continue walking
		}

		if info.IsDir() {
			return nil
		}

		// Skip small files
		if info.Size() < 4 {
			return nil
		}

		// Read file data
		data, err := os.ReadFile(path)
		if err != nil {
			if w.Verbose {
				fmt.Printf("⚠️  Error reading %s: %v\n", path, err)
			}
			return nil
		}

		// Check if it's a ZIP file (including .bin files)
		if len(data) >= 4 && data[0] == 'P' && data[1] == 'K' && 
		   data[2] == 0x03 && data[3] == 0x04 {
			w.processZipBundle(path, data)
			return nil
		}

		// Check for standalone manifest XML (UTF-8 BOM + '<')
		if len(data) >= 4 && data[0] == 0xEF && data[1] == 0xBB && 
		   data[2] == 0xBF && data[3] == '<' {
			if err := w.parseManifestXML(path, data[3:]); err != nil && w.Verbose {
				fmt.Printf("⚠️  Failed to parse manifest %s: %v\n", path, err)
			}
			return nil
		}

		return nil
	})
}

// processZipBundle handles ZIP files (including .bin files)
func (w *Walker) processZipBundle(path string, data []byte) {
	// Calculate MD5 hash of entire file
	hash := md5.Sum(data)
	hashStr := hex.EncodeToString(hash[:])

	// Register the bundle
	w.HashToPath[hashStr] = path

	if w.Verbose {
		bundleType := "unknown"
		pathLower := strings.ToLower(path)
		if strings.HasSuffix(pathLower, ".dx") {
			bundleType = ".dx"
		} else if strings.HasSuffix(pathLower, ".rx") {
			bundleType = ".rx"
		} else if strings.HasSuffix(pathLower, ".bin") {
			bundleType = ".bin"
		}
		fmt.Printf("📦 Bundle registered: %s [%s] -> %s\n", filepath.Base(path), bundleType, hashStr[:8])
	}

	// Try to extract and parse manifest from inside the ZIP
	w.tryExtractManifestFromZip(path, data, hashStr)
}

// tryExtractManifestFromZip attempts to find and parse manifest XML inside ZIP
func (w *Walker) tryExtractManifestFromZip(path string, data []byte, bundleHash string) {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return // Not a valid ZIP, skip silently
	}

	// Look for manifest files inside the ZIP
	manifestNames := []string{
		"FileSet.xml",
		"Fileset.xml", 
		"fileset.xml",
		"manifest.xml",
		"Manifest.xml",
	}

	for _, f := range reader.File {
		fileName := filepath.Base(f.Name)
		
		// Check if this is a manifest file
		isManifest := false
		for _, manifestName := range manifestNames {
			if strings.EqualFold(fileName, manifestName) {
				isManifest = true
				break
			}
		}

		if !isManifest {
			continue
		}

		// Read the manifest file
		rc, err := f.Open()
		if err != nil {
			continue
		}

		manifestData, err := io.ReadAll(rc)
		rc.Close()
		
		if err != nil {
			continue
		}

		// Strip UTF-8 BOM if present
		if len(manifestData) >= 3 && manifestData[0] == 0xEF && 
		   manifestData[1] == 0xBB && manifestData[2] == 0xBF {
			manifestData = manifestData[3:]
		}

		// Parse the manifest
		if err := w.parseManifestXML(path, manifestData); err != nil && w.Verbose {
			fmt.Printf("⚠️  Failed to parse manifest in %s: %v\n", path, err)
		} else if w.Verbose {
			fmt.Printf("✅ Found manifest in: %s\n", filepath.Base(path))
		}
		
		break // Found and processed manifest
	}
}

// parseManifestXML parses manifest XML (handles both FileSet and Fileset)
func (w *Walker) parseManifestXML(sourcePath string, data []byte) error {
	// Try to determine the root element
	dataStr := string(data)
	
	// Skip if it's not a FileSet/Fileset manifest
	if !strings.Contains(dataStr, "<Fileset") && !strings.Contains(dataStr, "<FileSet") {
		return nil // Not a file manifest, skip silently
	}

	var fileSet FileSet
	if err := xml.Unmarshal(data, &fileSet); err != nil {
		return fmt.Errorf("xml unmarshal failed: %w", err)
	}

	// Store name -> hash mappings
	if len(fileSet.Files.File) == 0 {
		return nil // Empty manifest, skip
	}

	for _, file := range fileSet.Files.File {
		// Normalize the filename
		name := file.Name
		name = strings.TrimPrefix(name, "/")
		name = strings.TrimPrefix(name, "\\")
		name = strings.ReplaceAll(name, "\\", "/")
		
		w.NameToHash[name] = file.Hash
		
		if w.Verbose {
			fmt.Printf("📋 Manifest entry: %s -> %s\n", name, file.Hash[:8])
		}
	}

	if w.Verbose {
		fmt.Printf("✅ Parsed manifest from %s (%d entries)\n", filepath.Base(sourcePath), len(fileSet.Files.File))
	}

	return nil
}

// GetStats returns walker statistics
func (w *Walker) GetStats() (manifestEntries, bundles int) {
	return len(w.NameToHash), len(w.HashToPath)
}

// FindBundlePath resolves a filename to its physical path via hash lookup
func (w *Walker) FindBundlePath(filename string) (string, bool) {
	// Normalize filename
	filename = strings.TrimPrefix(filename, "/")
	filename = strings.TrimPrefix(filename, "\\")
	filename = strings.ReplaceAll(filename, "\\", "/")
	
	hash, ok := w.NameToHash[filename]
	if !ok {
		return "", false
	}

	path, ok := w.HashToPath[hash]
	return path, ok
}

// PrintDiagnostics prints detailed diagnostic information
func (w *Walker) PrintDiagnostics() {
	fmt.Println("\n🔍 Walker Diagnostics:")
	fmt.Printf("   Manifest entries: %d\n", len(w.NameToHash))
	fmt.Printf("   Bundle files: %d\n", len(w.HashToPath))

	// Count .rx and .dx in manifest
	rxCount, dxCount := 0, 0
	for name := range w.NameToHash {
		nameLower := strings.ToLower(name)
		if strings.HasSuffix(nameLower, ".rx") {
			rxCount++
		} else if strings.HasSuffix(nameLower, ".dx") {
			dxCount++
		}
	}

	fmt.Printf("   .RX files in manifest: %d\n", rxCount)
	fmt.Printf("   .DX files in manifest: %d\n", dxCount)

	// Show sample entries if available
	if len(w.NameToHash) > 0 && w.Verbose {
		fmt.Printf("\n   Sample manifest entries:\n")
		count := 0
		for name, hash := range w.NameToHash {
			if count >= 3 {
				break
			}
			_, hasBundle := w.HashToPath[hash]
			fmt.Printf("      %s -> %s (bundle: %v)\n", name, hash[:8], hasBundle)
			count++
		}
	}

	if len(w.NameToHash) == 0 {
		fmt.Println("\n⚠️  WARNING: No manifest entries found!")
		fmt.Println("   Manifests should be inside .bin ZIP files")
		fmt.Println("   Looking for FileSet.xml or Fileset.xml inside bundles")
	}

	if len(w.HashToPath) == 0 {
		fmt.Println("\n⚠️  WARNING: No bundle files found!")
		fmt.Println("   Looking for ZIP files (.bin, .dx, .rx) with PK signature")
	}

	if len(w.NameToHash) > 0 && len(w.HashToPath) > 0 {
		fmt.Println("\n✅ Both manifests and bundles detected - ready for matching")
	}
}