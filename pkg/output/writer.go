package output

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/fxamacker/cbor/v2"
	"github.com/hayat711/ade/pkg/models"
)

// Writer handles output in multiple formats
type Writer struct {
	outputDir string
}

// New creates a new output writer
func New(outputDir string) *Writer {
	return &Writer{
		outputDir: outputDir,
	}
}

// Write writes data in the specified format
func (w *Writer) Write(data *models.OutputData, baseName, format string) error {
	// Ensure output directory exists
	if err := os.MkdirAll(w.outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	switch strings.ToLower(format) {
	case "cbor":
		return w.writeCBOR(data, baseName)
	case "json":
		return w.writeJSON(data, baseName)
	case "csv":
		return w.writeCSV(data, baseName)
	case "mocca2":
		return w.writeMOCCA2(data, baseName)
	default:
		return fmt.Errorf("unsupported format: %s", format)
	}
}

// writeCBOR writes data in CBOR format (original format)
func (w *Writer) writeCBOR(data *models.OutputData, baseName string) error {
	path := filepath.Join(w.outputDir, baseName+".cbor")
	
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create CBOR file: %w", err)
	}
	defer file.Close()

	encoder := cbor.NewEncoder(file)
	if err := encoder.Encode(data); err != nil {
		return fmt.Errorf("failed to encode CBOR: %w", err)
	}

	return nil
}

// writeJSON writes data in JSON format (original format)
func (w *Writer) writeJSON(data *models.OutputData, baseName string) error {
	path := filepath.Join(w.outputDir, baseName+".json")
	
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create JSON file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(data); err != nil {
		return fmt.Errorf("failed to encode JSON: %w", err)
	}

	return nil
}

// writeCSV writes comprehensive CSV files (metadata + chromatogram + peaks)
func (w *Writer) writeCSV(data *models.OutputData, baseName string) error {
	// Create CSV writer with comma delimiter
	csvWriter := NewCSVWriter(',')
	
	// Base path for CSV files
	basePath := filepath.Join(w.outputDir, baseName+".csv")
	
	// Write all CSV files (metadata, chromatogram, peaks)
	if err := csvWriter.Write(data, basePath); err != nil {
		return fmt.Errorf("failed to write CSV files: %w", err)
	}

	return nil
}

// writeMOCCA2 writes data in MOCCA2-compatible format
func (w *Writer) writeMOCCA2(data *models.OutputData, baseName string) error {
	
	
	
	// Convert data points to separate arrays
	times := make([]float64, len(data.X.Data))
	intensities := make([]float64, len(data.X.Data))
	
	for i, point := range data.X.Data {
		times[i] = float64(point.Time)
		intensities[i] = float64(point.Intensity)
	}

	// Extract wavelength from signal (e.g., "DAD1A,Sig=230,4  Ref=off")
	wavelength := extractWavelength(data.X.Signal)

	// Convert peaks to MOCCA2 format
	adePeaks := make([]map[string]float64, len(data.Y))
	for i, peak := range data.Y {
		adePeaks[i] = map[string]float64{
			"begin_time": peak.BeginTime,
			"end_time":   peak.EndTime,
		}
	}

	// Classify sample type
	sampleName := data.X.Name
	sampleType := "sample"
	if strings.Contains(strings.ToLower(sampleName), "blank") {
	sampleType = "blank"
	} else if strings.Contains(strings.ToLower(sampleName), "wash") {
	sampleType = "wash"
	}


	// Use parsed ISO time or fall back
	acqTime := data.X.AcqTimeISO
	if acqTime == "" {
	// Fallback: try to parse on the fly
	if t, err := ParseAgilentDate(data.X.Date); err == nil {
		acqTime = t
	}
	}

	// Create MOCCA2-compatible structure
	mocca2Data := map[string]interface{}{
		// Core chromatogram data
		"name":        baseName,
		"time":        times,
		"data":        [][]float64{intensities}, // 2D array: [wavelength][time]
		"wavelengths": []float64{wavelength},
		"time_units":  "min",
		"data_units":  data.X.Unit,
		
		// Metadata
		"metadata": map[string]interface{}{
			"sample_name": data.X.Name,
			"date":        data.X.Date,
			"type":              sampleType,          // ← NEW
    			"acquisition_time":  acqTime,             // ← NEW
			"method":      data.X.Method,
			"signal":      data.X.Signal,
			"unit":        data.X.Unit,
		},
		
		// ADE peak detection results (for comparison)
		"ade_peaks": adePeaks,
	}

	// Write to file
	path := filepath.Join(w.outputDir, baseName+".mocca2.json")
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create MOCCA2 file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(mocca2Data); err != nil {
		return fmt.Errorf("failed to encode MOCCA2 data: %w", err)
	}

	return nil
}

// extractWavelength extracts wavelength from signal string
// Examples:
//   "DAD1A,Sig=230,4  Ref=off" -> 230.0
//   "DAD1A,Sig=254,16 Ref=360,100" -> 254.0
func extractWavelength(signal string) float64 {
	// Default wavelength
	defaultWL := 230.0

	// Try to parse from signal string
	parts := strings.Split(signal, "=")
	if len(parts) < 2 {
		return defaultWL
	}

	// Get the wavelength part (after "Sig=")
	wlPart := strings.Split(parts[1], ",")
	if len(wlPart) < 1 {
		return defaultWL
	}

	// Parse the number
	var wl float64
	if _, err := fmt.Sscanf(strings.TrimSpace(wlPart[0]), "%f", &wl); err == nil {
		return wl
	}

	return defaultWL
}



// ReadMOCCA2 reads a MOCCA2 JSON file
func ReadMOCCA2(path string) (map[string]interface{}, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	var data map[string]interface{}
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&data); err != nil {
		return nil, fmt.Errorf("failed to decode MOCCA2 JSON: %w", err)
	}

	return data, nil
}

func (w *Writer) sendToBackend(data map[string]interface{}) error {
    jsonData, _ := json.Marshal(data)
    resp, err := http.Post("http://localhost:8000/analyze", "application/json", bytes.NewBuffer(jsonData))
    if err != nil {
        return err
    }
    defer resp.Body.Close()
    
    // Save the backend response (which has the analysis & validation)
    // to a new JSON file or database
    return nil
}