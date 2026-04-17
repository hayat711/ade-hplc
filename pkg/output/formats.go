package output

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/fxamacker/cbor/v2"
	"github.com/hayat711/ade/pkg/models"
)

// WriteCBOR writes data in CBOR format
func WriteCBOR(data *models.OutputData, filepath string) error {
	em, err := cbor.EncOptions{
		Sort:        cbor.SortCanonical,
		Time:        cbor.TimeRFC3339,
		IndefLength: cbor.IndefLengthForbidden,
	}.EncMode()
	if err != nil {
		return fmt.Errorf("failed to create CBOR encoder: %w", err)
	}

	cborData, err := em.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal CBOR: %w", err)
	}

	if err := os.WriteFile(filepath, cborData, 0644); err != nil {
		return fmt.Errorf("failed to write CBOR file: %w", err)
	}

	return nil
}

// WriteJSON writes data in JSON format with pretty printing
func WriteJSON(data *models.OutputData, filepath string) error {
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}

	if err := os.WriteFile(filepath, jsonData, 0644); err != nil {
		return fmt.Errorf("failed to write JSON file: %w", err)
	}

	return nil
}

// WriteCSV writes data in CSV format (creates three files)
func WriteCSV(data *models.OutputData, metadataPath, outputDir, baseName string) error {
	// Write metadata CSV
	if err := writeMetadataCSV(data, metadataPath); err != nil {
		return fmt.Errorf("failed to write metadata CSV: %w", err)
	}

	// Write chromatogram data CSV
	chromatogramPath := filepath.Join(outputDir, baseName+"_chromatogram.csv")
	if err := writeChromatogramCSV(data, chromatogramPath); err != nil {
		return fmt.Errorf("failed to write chromatogram CSV: %w", err)
	}

	// Write peaks CSV
	peaksPath := filepath.Join(outputDir, baseName+"_peaks.csv")
	if err := writePeaksCSV(data, peaksPath); err != nil {
		return fmt.Errorf("failed to write peaks CSV: %w", err)
	}

	return nil
}

func writeMetadataCSV(data *models.OutputData, filepath string) error {
	file, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	if err := writer.Write([]string{"Field", "Value"}); err != nil {
		return err
	}

	rows := [][]string{
		{"Name", data.X.Name},
		{"Date", data.X.Date},
		{"Method", data.X.Method},
		{"Signal", data.X.Signal},
		{"Unit", data.X.Unit},
		{"Data Points", strconv.Itoa(len(data.X.Data))},
		{"Peak Count", strconv.Itoa(len(data.Y))},
	}

	for _, row := range rows {
		if err := writer.Write(row); err != nil {
			return err
		}
	}

	return nil
}

func writeChromatogramCSV(data *models.OutputData, filepath string) error {
	file, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	if err := writer.Write([]string{"Time (min)", fmt.Sprintf("Intensity (%s)", data.X.Unit)}); err != nil {
		return err
	}

	for _, point := range data.X.Data {
		row := []string{
			formatFloat32(point.Time),
			formatFloat32(point.Intensity),
		}
		if err := writer.Write(row); err != nil {
			return err
		}
	}

	return nil
}

func writePeaksCSV(data *models.OutputData, filepath string) error {
	file, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	if err := writer.Write([]string{"Peak Number", "Begin Time (min)", "End Time (min)", "Duration (min)"}); err != nil {
		return err
	}

	for i, peak := range data.Y {
		duration := peak.EndTime - peak.BeginTime
		row := []string{
			strconv.Itoa(i + 1),
			formatFloat64(peak.BeginTime),
			formatFloat64(peak.EndTime),
			formatFloat64(duration),
		}
		if err := writer.Write(row); err != nil {
			return err
		}
	}

	return nil
}

func formatFloat32(f float32) string {
	return strconv.FormatFloat(float64(f), 'f', 6, 32)
}

func formatFloat64(f float64) string {
	return strconv.FormatFloat(f, 'f', 6, 64)
}

// ReadCBOR reads a CBOR file and returns OutputData
func ReadCBOR(filepath string) (*models.OutputData, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to read CBOR file: %w", err)
	}

	var output models.OutputData
	if err := cbor.Unmarshal(data, &output); err != nil {
		return nil, fmt.Errorf("failed to unmarshal CBOR: %w", err)
	}

	return &output, nil
}

// ReadJSON reads a JSON file and returns OutputData
func ReadJSON(filepath string) (*models.OutputData, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to read JSON file: %w", err)
	}

	var output models.OutputData
	if err := json.Unmarshal(data, &output); err != nil {
		return nil, fmt.Errorf("failed to unmarshal JSON: %w", err)
	}

	return &output, nil
}

// ParseAgilentDate converts Agilent date string to ISO8601
// Examples:
//   "14-May-25, 16:40:20" → "2025-05-14T16:40:20+09:00"
//   "9-Apr-24, 08:15:30"  → "2024-04-09T08:15:30+09:00"
//
// Note: Timezone is assumed to be +09:00 (KST). Adjust if needed.
func ParseAgilentDate(agilentDate string) (string, error) {
    // Split into date and time parts
    parts := strings.Split(agilentDate, ", ")
    if len(parts) != 2 {
        return "", fmt.Errorf("invalid Agilent date format: expected 'dd-MMM-yy, HH:mm:ss', got %q", agilentDate)
    }

    datePart := strings.TrimSpace(parts[0]) // e.g., "14-May-25"
    timePart := strings.TrimSpace(parts[1]) // e.g., "16:40:20"

    // Combine into a single string parsable by time.Parse
    fullStr := datePart + " " + timePart // "14-May-25 16:40:20"

    // Parse using layout: "2-Jan-06 15:04:05"
    t, err := time.Parse("2-Jan-06 15:04:05", fullStr)
    if err != nil {
        return "", fmt.Errorf("failed to parse date %q: %w", agilentDate, err)
    }

    // Assume Korea Standard Time (+09:00)
    kst, err := time.LoadLocation("Asia/Seoul")
    if err != nil {
        // Fallback to fixed offset if location not available
        kst = time.FixedZone("KST", 9*3600)
    }
    t = t.In(kst)

    return t.Format(time.RFC3339), nil
}