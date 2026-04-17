package test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hayat711/ade/pkg/config"
	"github.com/hayat711/ade/pkg/extractor"
	"github.com/hayat711/ade/pkg/models"
	"github.com/hayat711/ade/pkg/output"
)

func TestEndToEndExtraction(t *testing.T) {
	// This is an integration test that would require actual test data
	// Skip if running in CI or test data is not available
	if os.Getenv("SKIP_INTEGRATION") != "" {
		t.Skip("Skipping integration test")
	}

	tmpDir := t.TempDir()

	// Create configuration
	cfg := config.New()
	cfg.SetDataDir(tmpDir)
	cfg.OutputDir = filepath.Join(tmpDir, "output")
	cfg.OutputFormats = []string{"json", "csv"}
	cfg.MaxWorkers = 2

	// Note: This test requires actual test fixtures
	// In a real scenario, you would:
	// 1. Copy test .dx/.rx files to tmpDir
	// 2. Run extraction
	// 3. Verify output

	if err := cfg.Validate(); err != nil {
		t.Fatalf("Config validation failed: %v", err)
	}

	// Create extractor
	ext := extractor.New(cfg)

	// Run extraction
	stats, err := ext.Run()
	if err != nil {
		t.Fatalf("Extraction failed: %v", err)
	}

	// In a real test with fixtures, verify:
	// - stats.FilesExtracted > 0
	// - Output files exist
	// - Output files have correct content

	t.Logf("Extraction completed: %+v", stats)
}

func TestOutputFormats(t *testing.T) {
	tmpDir := t.TempDir()

	// Create test data
	testData := &models.OutputData{
		X: &models.CHData{
			Name:   "TestSample",
			Date:   "2025-01-01",
			Method: "TestMethod",
			Signal: "DAD1A",
			Unit:   "mAU",
			Data: []models.DataPoint{
				{Time: 0.0, Intensity: 100.0},
				{Time: 1.0, Intensity: 200.0},
				{Time: 2.0, Intensity: 150.0},
			},
		},
		Y: []models.Peak{
			{BeginTime: 0.5, EndTime: 1.5},
			{BeginTime: 2.0, EndTime: 3.0},
		},
	}

	tests := []struct {
		name   string
		format string
	}{
		{"CBOR output", "cbor"},
		{"JSON output", "json"},
		{"CSV output", "csv"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			writer := output.New(tmpDir)
			err := writer.Write(testData, "test", tt.format)
			if err != nil {
				t.Fatalf("Write failed for %s: %v", tt.format, err)
			}

			// Verify file was created
			var expectedFile string
			switch tt.format {
			case "cbor":
				expectedFile = filepath.Join(tmpDir, "test.cbor")
			case "json":
				expectedFile = filepath.Join(tmpDir, "test.json")
			case "csv":
				expectedFile = filepath.Join(tmpDir, "test.csv")
			}

			if _, err := os.Stat(expectedFile); os.IsNotExist(err) {
				t.Errorf("Output file not created: %s", expectedFile)
			}
		})
	}
}

func TestRoundTripCBOR(t *testing.T) {
	tmpDir := t.TempDir()
	cborPath := filepath.Join(tmpDir, "test.cbor")

	// Create test data
	original := &models.OutputData{
		X: &models.CHData{
			Name:   "TestSample",
			Date:   "2025-01-01",
			Method: "TestMethod",
			Signal: "DAD1A",
			Unit:   "mAU",
			Data: []models.DataPoint{
				{Time: 0.0, Intensity: 100.0},
				{Time: 1.0, Intensity: 200.0},
			},
		},
		Y: []models.Peak{
			{BeginTime: 0.5, EndTime: 1.5},
		},
	}

	// Write CBOR
	if err := output.WriteCBOR(original, cborPath); err != nil {
		t.Fatalf("WriteCBOR failed: %v", err)
	}

	// Read CBOR
	loaded, err := output.ReadCBOR(cborPath)
	if err != nil {
		t.Fatalf("ReadCBOR failed: %v", err)
	}

	// Verify data
	if loaded.X.Name != original.X.Name {
		t.Errorf("Name mismatch: got %s, want %s", loaded.X.Name, original.X.Name)
	}

	if len(loaded.X.Data) != len(original.X.Data) {
		t.Errorf("Data length mismatch: got %d, want %d", len(loaded.X.Data), len(original.X.Data))
	}

	if len(loaded.Y) != len(original.Y) {
		t.Errorf("Peaks length mismatch: got %d, want %d", len(loaded.Y), len(original.Y))
	}
}

func TestRoundTripJSON(t *testing.T) {
	tmpDir := t.TempDir()
	jsonPath := filepath.Join(tmpDir, "test.json")

	// Create test data
	original := &models.OutputData{
		X: &models.CHData{
			Name:   "TestSample",
			Date:   "2025-01-01",
			Method: "TestMethod",
			Signal: "DAD1A",
			Unit:   "mAU",
			Data: []models.DataPoint{
				{Time: 0.0, Intensity: 100.0},
				{Time: 1.0, Intensity: 200.0},
			},
		},
		Y: []models.Peak{
			{BeginTime: 0.5, EndTime: 1.5},
		},
	}

	// Write JSON
	if err := output.WriteJSON(original, jsonPath); err != nil {
		t.Fatalf("WriteJSON failed: %v", err)
	}

	// Read JSON
	loaded, err := output.ReadJSON(jsonPath)
	if err != nil {
		t.Fatalf("ReadJSON failed: %v", err)
	}

	// Verify data
	if loaded.X.Name != original.X.Name {
		t.Errorf("Name mismatch: got %s, want %s", loaded.X.Name, original.X.Name)
	}

	if len(loaded.X.Data) != len(original.X.Data) {
		t.Errorf("Data length mismatch: got %d, want %d", len(loaded.X.Data), len(original.X.Data))
	}

	if len(loaded.Y) != len(original.Y) {
		t.Errorf("Peaks length mismatch: got %d, want %d", len(loaded.Y), len(original.Y))
	}
}

func TestFormatConversion(t *testing.T) {
	tmpDir := t.TempDir()
	cborPath := filepath.Join(tmpDir, "test.cbor")
	jsonPath := filepath.Join(tmpDir, "test.json")

	// Create test data
	testData := &models.OutputData{
		X: &models.CHData{
			Name: "TestSample",
			Unit: "mAU",
			Data: []models.DataPoint{
				{Time: 0.0, Intensity: 100.0},
			},
		},
		Y: []models.Peak{
			{BeginTime: 0.5, EndTime: 1.5},
		},
	}

	// Write as CBOR
	if err := output.WriteCBOR(testData, cborPath); err != nil {
		t.Fatalf("WriteCBOR failed: %v", err)
	}

	// Convert to JSON
	if err := output.CBORToJSON(cborPath, jsonPath); err != nil {
		t.Fatalf("CBORToJSON failed: %v", err)
	}

	// Verify JSON file exists
	if _, err := os.Stat(jsonPath); os.IsNotExist(err) {
		t.Error("JSON file not created")
	}

	// Read JSON and verify
	loaded, err := output.ReadJSON(jsonPath)
	if err != nil {
		t.Fatalf("ReadJSON failed: %v", err)
	}

	if loaded.X.Name != testData.X.Name {
		t.Errorf("Name mismatch after conversion")
	}
}

func BenchmarkExtraction(b *testing.B) {
	// Skip if no test data available
	if os.Getenv("SKIP_INTEGRATION") != "" {
		b.Skip("Skipping integration benchmark")
	}

	tmpDir := b.TempDir()

	cfg := config.New()
	cfg.SetDataDir(tmpDir)
	cfg.OutputDir = filepath.Join(tmpDir, "output")
	cfg.MaxWorkers = 4

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ext := extractor.New(cfg)
		_, _ = ext.Run()
	}
}