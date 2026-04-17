// Package test provides utilities for generating synthetic test data
package test

import (
	"archive/zip"
	"crypto/md5"
	"encoding/binary"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"math"
	"os"
	"path/filepath"
)

// GenerateTestFixtures creates a complete set of synthetic Agilent data files
func GenerateTestFixtures(outputDir string) error {
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Generate multiple samples
	samples := []struct {
		name       string
		peaks      int
		dataPoints int
		maxIntensity float64
	}{
		{"sample1", 3, 1000, 500.0},
		{"sample2", 5, 2000, 800.0},
		{"sample3", 2, 1500, 300.0},
		{"quality_control", 4, 1800, 600.0},
		{"standard_mix", 6, 2500, 1000.0},
	}

	for _, sample := range samples {
		if err := generateSamplePair(outputDir, sample.name, sample.peaks, sample.dataPoints, sample.maxIntensity); err != nil {
			return fmt.Errorf("failed to generate %s: %w", sample.name, err)
		}
	}

	// Generate manifest file
	if err := generateManifest(outputDir, len(samples)); err != nil {
		return fmt.Errorf("failed to generate manifest: %w", err)
	}

	fmt.Printf("✅ Generated %d sample pairs in: %s\n", len(samples), outputDir)
	return nil
}

// generateSamplePair creates a matching .dx and .rx file pair
func generateSamplePair(dir, name string, peakCount, dataPoints int, maxIntensity float64) error {
	dxPath := filepath.Join(dir, name+".dx")
	rxPath := filepath.Join(dir, name+".rx")

	// Generate .CH data
	chData := generateCHData(name, dataPoints, maxIntensity)

	// Generate .dx file (contains injection.acmd and .CH file)
	if err := generateDXFile(dxPath, name, chData); err != nil {
		return err
	}

	// Generate .rx file (contains Base/InjectionACAML)
	if err := generateRXFile(rxPath, name, peakCount); err != nil {
		return err
	}

	return nil
}

// generateCHData creates synthetic .CH binary data
func generateCHData(name string, dataPoints int, maxIntensity float64) []byte {
	buf := make([]byte, 0x1800+dataPoints*8)

	// Write unit "mAU" at 0x104C
	buf[0x104C] = 3
	binary.LittleEndian.PutUint16(buf[0x104D:], 'm')
	binary.LittleEndian.PutUint16(buf[0x104F:], 'A')
	binary.LittleEndian.PutUint16(buf[0x1051:], 'U')

	// Write sample name at 0x035A
	nameRunes := []rune(name)
	buf[0x035A] = byte(len(nameRunes))
	for i, r := range nameRunes {
		binary.LittleEndian.PutUint16(buf[0x035B+i*2:], uint16(r))
	}

	// Write date at 0x0957
	dateStr := "14-Dec-24, 15:30:42"
	dateRunes := []rune(dateStr)
	buf[0x0957] = byte(len(dateRunes))
	for i, r := range dateRunes {
		binary.LittleEndian.PutUint16(buf[0x0958+i*2:], uint16(r))
	}

	// Write method at 0x0A0E
	methodStr := "TestMethod.M"
	methodRunes := []rune(methodStr)
	buf[0x0A0E] = byte(len(methodRunes))
	for i, r := range methodRunes {
		binary.LittleEndian.PutUint16(buf[0x0A0F+i*2:], uint16(r))
	}

	// Write signal at 0x1075
	signalStr := "DAD1A, Sig=254,4 Ref=360,100"
	signalRunes := []rune(signalStr)
	buf[0x1075] = byte(len(signalRunes))
	for i, r := range signalRunes {
		binary.LittleEndian.PutUint16(buf[0x1076+i*2:], uint16(r))
	}

	// Write scale factor at 0x127C (1.0)
	binary.BigEndian.PutUint64(buf[0x127C:], math.Float64bits(1.0))

	// Write start time at 0x11A (0 ms)
	binary.BigEndian.PutUint32(buf[0x11A:], math.Float32bits(0.0))

	// Write end time at 0x11E (duration in ms)
	duration := float32(dataPoints) * 0.01 * 60000 // Convert to ms
	binary.BigEndian.PutUint32(buf[0x11E:], math.Float32bits(duration))

	// Generate synthetic chromatogram data with realistic peaks
	for i := 0; i < dataPoints; i++ {
		time := float64(i) / float64(dataPoints)
		intensity := generateChromatogramPoint(time, maxIntensity)
		
		offset := 0x1800 + i*8
		binary.LittleEndian.PutUint64(buf[offset:], math.Float64bits(intensity))
	}

	return buf
}

// generateChromatogramPoint creates a realistic chromatogram intensity value
func generateChromatogramPoint(time, maxIntensity float64) float64 {
	// Baseline noise
	baseline := 5.0 + (math.Sin(time*50)*2)

	// Add some realistic peaks at specific retention times
	peaks := []struct {
		center float64
		height float64
		width  float64
	}{
		{0.2, maxIntensity * 0.3, 0.02},
		{0.35, maxIntensity * 0.8, 0.03},
		{0.5, maxIntensity * 1.0, 0.025},
		{0.65, maxIntensity * 0.5, 0.02},
		{0.8, maxIntensity * 0.6, 0.028},
	}

	intensity := baseline
	for _, peak := range peaks {
		// Gaussian peak shape
		diff := time - peak.center
		intensity += peak.height * math.Exp(-0.5*math.Pow(diff/peak.width, 2))
	}

	return intensity
}

// generateDXFile creates a .dx ZIP archive
func generateDXFile(path, name string, chData []byte) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	zipWriter := zip.NewWriter(file)
	defer zipWriter.Close()

	// Create injection.acmd
	acmd := `<?xml version="1.0" encoding="utf-8"?>
<ACMD>
  <InjectionInfo>
    <Signals>
      <Signal>
        <TraceId>TRACE001</TraceId>
        <ChannelName>DAD1A</ChannelName>
      </Signal>
    </Signals>
  </InjectionInfo>
</ACMD>`

	acmdWriter, err := zipWriter.Create("injection.acmd")
	if err != nil {
		return err
	}
	if _, err := acmdWriter.Write([]byte(acmd)); err != nil {
		return err
	}

	// Create .CH file
	chWriter, err := zipWriter.Create("TRACE001.CH")
	if err != nil {
		return err
	}
	if _, err := chWriter.Write(chData); err != nil {
		return err
	}

	return nil
}

// generateRXFile creates a .rx ZIP archive
func generateRXFile(path, name string, peakCount int) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	zipWriter := zip.NewWriter(file)
	defer zipWriter.Close()

	// Generate peaks with realistic retention times
	var peaksXML string
	for i := 0; i < peakCount; i++ {
		beginTime := 0.5 + float64(i)*1.5
		endTime := beginTime + 0.3 + float64(i)*0.1
		
		peaksXML += fmt.Sprintf(`
      <Peak>
        <BeginTime val="%.4f" unit="min" />
        <EndTime val="%.4f" unit="min" />
      </Peak>`, beginTime, endTime)
	}

	// Create Base/InjectionACAML
	acaml := fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<ACAML>
  <Doc>
    <Content>
      <Injections>
        <Result>
          <ComplexCustomFields>
          </ComplexCustomFields>
          <SignalResult>%s
          </SignalResult>
        </Result>
      </Injections>
    </Content>
  </Doc>
</ACAML>`, peaksXML)

	// Create directory structure
	acamlWriter, err := zipWriter.Create("Base/InjectionACAML")
	if err != nil {
		return err
	}
	if _, err := acamlWriter.Write([]byte(acaml)); err != nil {
		return err
	}

	return nil
}

// generateManifest creates a manifest XML file
func generateManifest(dir string, sampleCount int) error {
	type File struct {
		XMLName xml.Name `xml:"File"`
		Path    string   `xml:"Path,attr"`
		ID      string   `xml:"Identifier,attr"`
	}

	type Files struct {
		XMLName xml.Name `xml:"Files"`
		File    []File   `xml:"File"`
	}

	type FileSet struct {
		XMLName xml.Name `xml:"FileSet"`
		Files   Files    `xml:"Files"`
	}

	manifest := FileSet{
		Files: Files{
			File: []File{},
		},
	}

	// Read all generated files and compute their hashes
	files, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	for _, f := range files {
		if f.IsDir() {
			continue
		}

		fullPath := filepath.Join(dir, f.Name())
		data, err := os.ReadFile(fullPath)
		if err != nil {
			continue
		}

		hash := md5.Sum(data)
		hashStr := hex.EncodeToString(hash[:])

		manifest.Files.File = append(manifest.Files.File, File{
			Path: f.Name(),
			ID:   hashStr,
		})
	}

	// Write manifest
	manifestPath := filepath.Join(dir, "manifest.xml")
	manifestFile, err := os.Create(manifestPath)
	if err != nil {
		return err
	}
	defer manifestFile.Close()

	// Write UTF-8 BOM
	manifestFile.Write([]byte{0xEF, 0xBB, 0xBF})

	// Write XML
	encoder := xml.NewEncoder(manifestFile)
	encoder.Indent("", "  ")
	if err := encoder.Encode(manifest); err != nil {
		return err
	}

	return nil
}

// GenerateComplexTestData creates more complex test scenarios
func GenerateComplexTestData(outputDir string) error {
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return err
	}

	// Generate samples with edge cases
	testCases := []struct {
		name         string
		description  string
		peaks        int
		dataPoints   int
		maxIntensity float64
		skipManual   bool
	}{
		{
			name:         "high_intensity",
			description:  "Sample with very high signal intensity",
			peaks:        4,
			dataPoints:   2000,
			maxIntensity: 2000.0,
			skipManual:   false,
		},
		{
			name:         "many_peaks",
			description:  "Sample with many closely spaced peaks",
			peaks:        15,
			dataPoints:   3000,
			maxIntensity: 600.0,
			skipManual:   false,
		},
		{
			name:         "low_signal",
			description:  "Sample with low signal intensity",
			peaks:        2,
			dataPoints:   1000,
			maxIntensity: 50.0,
			skipManual:   false,
		},
		{
			name:         "blank_sample",
			description:  "Blank sample (should be filtered)",
			peaks:        0,
			dataPoints:   500,
			maxIntensity: 10.0,
			skipManual:   false,
		},
		{
			name:         "wash_cycle",
			description:  "Wash cycle (should be filtered)",
			peaks:        1,
			dataPoints:   800,
			maxIntensity: 20.0,
			skipManual:   false,
		},
	}

	for _, tc := range testCases {
		if err := generateSamplePair(outputDir, tc.name, tc.peaks, tc.dataPoints, tc.maxIntensity); err != nil {
			return err
		}
	}

	if err := generateManifest(outputDir, len(testCases)); err != nil {
		return err
	}

	// Create README
	readme := `# ADE Test Fixtures

This directory contains synthetic test data for ADE.

## Samples

- **sample1-5**: Normal samples with varying peak counts
- **quality_control**: QC sample with known peak pattern
- **standard_mix**: Standard mixture with multiple peaks
- **high_intensity**: Tests high signal handling
- **many_peaks**: Tests peak resolution
- **low_signal**: Tests noise handling
- **blank_sample**: Should be filtered (contains "blank")
- **wash_cycle**: Should be filtered (contains "wash")

## File Structure

Each sample consists of:
- .dx file: Contains injection.acmd and TRACE001.CH
- .rx file: Contains Base/InjectionACAML with peak data
- manifest.xml: Maps filenames to MD5 hashes

## Usage

Run ADE with this test data:
` + "```bash\n" +
		`ade -datadir ./test/fixtures -output ./test/output -verbose
` + "```\n"

	readmePath := filepath.Join(outputDir, "README.md")
	if err := os.WriteFile(readmePath, []byte(readme), 0644); err != nil {
		return err
	}

	fmt.Printf("✅ Generated complex test data in: %s\n", outputDir)
	return nil
}