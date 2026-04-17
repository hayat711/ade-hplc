package extractor

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"strings"
	"sync"

	"github.com/hayat711/ade/pkg/models"
)


// Matcher handles file pairing logic
type Matcher struct {
	nameToHash map[string]string
	hashToPath map[string]string
	mu         sync.RWMutex
	verbose    bool
}

// NewMatcher creates a new file matcher
func NewMatcher() *Matcher {
	return &Matcher{
		nameToHash: make(map[string]string),
		hashToPath: make(map[string]string),
		verbose:    false,
	}
}

// SetVerbose enables verbose logging
func (m *Matcher) SetVerbose(v bool) {
	m.verbose = v
}

// AddManifestEntry adds a manifest entry
func (m *Matcher) AddManifestEntry(name, hash string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	// Normalize the name (remove leading slashes, backslashes)
	name = strings.TrimPrefix(name, "/")
	name = strings.TrimPrefix(name, "\\")
	name = strings.ReplaceAll(name, "\\", "/")
	
	m.nameToHash[name] = hash
	
	if m.verbose {
		fmt.Printf("      Added to manifest: %s -> %s\n", name, hash[:8])
	}
}

// AddBundle adds a ZIP bundle
func (m *Matcher) AddBundle(path string, data []byte) error {
	hash := md5.Sum(data)
	hashStr := hex.EncodeToString(hash[:])

	m.mu.Lock()
	defer m.mu.Unlock()
	m.hashToPath[hashStr] = path

	if m.verbose {
		fmt.Printf("      Added bundle: %s (hash: %s)\n", path, hashStr[:8])
	}

	return nil
}

// GetPairs returns matched .dx/.rx pairs
func (m *Matcher) GetPairs() []*models.ExtractionJob {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var pairs []*models.ExtractionJob
	
	if m.verbose {
		fmt.Printf("\n🔍 Attempting to match pairs...\n")
		fmt.Printf("   Manifest entries: %d\n", len(m.nameToHash))
		fmt.Printf("   Bundle files: %d\n", len(m.hashToPath))
		fmt.Printf("\n   Manifest contents:\n")
		for name, hash := range m.nameToHash {
			fmt.Printf("      %s -> %s\n", name, hash[:8])
		}
		fmt.Printf("\n   Bundle hashes:\n")
		for hash, path := range m.hashToPath {
			fmt.Printf("      %s -> %s\n", hash[:8], path)
		}
	}

	// Try multiple matching strategies
	for name := range m.nameToHash {
		if !strings.HasSuffix(strings.ToLower(name), ".rx") {
			continue
		}

		// Strategy 1: Standard .rx -> .dx replacement
		dxName := strings.TrimSuffix(name, ".rx") + ".dx"
		dxName2 := strings.TrimSuffix(name, ".RX") + ".DX"
		
		// Strategy 2: Try lowercase
		dxName3 := strings.ToLower(dxName)

		// Try all variations
		dxCandidates := []string{dxName, dxName2, dxName3}
		rxCandidates := []string{name, strings.ToLower(name)}

		for _, dxCandidate := range dxCandidates {
			for _, rxCandidate := range rxCandidates {
				dxHash, hasDx := m.nameToHash[dxCandidate]
				rxHash, hasRx := m.nameToHash[rxCandidate]

				if !hasDx || !hasRx {
					continue
				}

				dxPath, hasDxPath := m.hashToPath[dxHash]
				rxPath, hasRxPath := m.hashToPath[rxHash]

				if !hasDxPath || !hasRxPath {
					if m.verbose {
						fmt.Printf("   ⚠️  Found in manifest but not in bundles:\n")
						fmt.Printf("      DX: %s (hash: %s, found: %v)\n", dxCandidate, dxHash[:8], hasDxPath)
						fmt.Printf("      RX: %s (hash: %s, found: %v)\n", rxCandidate, rxHash[:8], hasRxPath)
					}
					continue
				}

				// Found a match!
				pairs = append(pairs, &models.ExtractionJob{
					Name:   rxCandidate,
					DxPath: dxPath,
					RxPath: rxPath,
				})
				
				if m.verbose {
					fmt.Printf("   ✅ Matched pair: %s\n", strings.TrimSuffix(rxCandidate, ".rx"))
				}

				// Break out of both loops once we find a match
				goto nextRxFile
			}
		}
		
		if m.verbose {
			fmt.Printf("   ❌ No match found for: %s\n", name)
		}
		
	nextRxFile:
	}

	if m.verbose {
		fmt.Printf("\n   Total pairs matched: %d\n\n", len(pairs))
	}

	return pairs
}

// GetBundleCount returns the number of discovered bundles
func (m *Matcher) GetBundleCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.hashToPath)
}

// GetManifestEntryCount returns the number of manifest entries
func (m *Matcher) GetManifestEntryCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.nameToHash)
}

// DiagnoseMatching provides diagnostic information about matching issues
func (m *Matcher) DiagnoseMatching() {
	m.mu.RLock()
	defer m.mu.RUnlock()

	fmt.Println("\n🔍 Matching Diagnostics:")
	fmt.Printf("   Manifest entries: %d\n", len(m.nameToHash))
	fmt.Printf("   Bundle files: %d\n", len(m.hashToPath))

	// Find .rx files in manifest
	rxFiles := []string{}
	dxFiles := []string{}
	
	for name := range m.nameToHash {
		if strings.HasSuffix(strings.ToLower(name), ".rx") {
			rxFiles = append(rxFiles, name)
		}
		if strings.HasSuffix(strings.ToLower(name), ".dx") {
			dxFiles = append(dxFiles, name)
		}
	}

	fmt.Printf("\n   .RX files in manifest: %d\n", len(rxFiles))
	fmt.Printf("   .DX files in manifest: %d\n", len(dxFiles))

	// Show sample entries
	if len(rxFiles) > 0 {
		fmt.Printf("\n   Sample .RX files:\n")
		for i, name := range rxFiles {
			if i >= 3 {
				break
			}
			hash := m.nameToHash[name]
			_, hasPath := m.hashToPath[hash]
			fmt.Printf("      %s (hash: %s, bundle exists: %v)\n", name, hash[:8], hasPath)
		}
	}

	if len(dxFiles) > 0 {
		fmt.Printf("\n   Sample .DX files:\n")
		for i, name := range dxFiles {
			if i >= 3 {
				break
			}
			hash := m.nameToHash[name]
			_, hasPath := m.hashToPath[hash]
			fmt.Printf("      %s (hash: %s, bundle exists: %v)\n", name, hash[:8], hasPath)
		}
	}

	// Check for hash mismatches
	fmt.Printf("\n   Checking for potential issues:\n")
	missingBundles := 0
	for name, hash := range m.nameToHash {
		if strings.HasSuffix(strings.ToLower(name), ".rx") || strings.HasSuffix(strings.ToLower(name), ".dx") {
			if _, exists := m.hashToPath[hash]; !exists {
				missingBundles++
			}
		}
	}
	
	if missingBundles > 0 {
		fmt.Printf("   ⚠️  %d files in manifest but corresponding bundle not found\n", missingBundles)
		fmt.Printf("   💡 This usually means the manifest is from a different location\n")
	}
}

// Helper functions

func parseManifest(data []byte) (*models.FileSet, error) {
	var manifest models.FileSet
	if err := xml.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("failed to parse manifest XML: %w", err)
	}
	return &manifest, nil
}

func convertUTF16ToUTF8(data []byte) []byte {
	if len(data) < 2 {
		return data
	}

	// Skip BOM
	utf16Data := data[2:]

	var utf8Builder strings.Builder
	for i := 0; i < len(utf16Data)-1; i += 2 {
		char := uint16(utf16Data[i]) | uint16(utf16Data[i+1])<<8
		if char == 0 {
			break
		}
		if char < 128 {
			utf8Builder.WriteByte(byte(char))
		} else {
			utf8Builder.WriteRune(rune(char))
		}
	}

	return []byte(utf8Builder.String())
}

