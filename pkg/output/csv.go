package output

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/hayat711/ade/pkg/models"
)

// CSVWriter handles CSV format writing
type CSVWriter struct {
	delimiter rune
}

// NewCSVWriter creates a new CSV writer
func NewCSVWriter(delimiter rune) *CSVWriter {
	return &CSVWriter{delimiter: delimiter}
}

// Write writes data in CSV format (creates three files)
func (w *CSVWriter) Write(data *models.OutputData, basePath string) error {
	dir := filepath.Dir(basePath)
	baseName := filepath.Base(basePath)
	baseName = baseName[:len(baseName)-len(filepath.Ext(baseName))]

	// Write metadata CSV
	metadataPath := filepath.Join(dir, baseName+".csv")
	if err := w.writeMetadataCSV(data, metadataPath); err != nil {
		return fmt.Errorf("failed to write metadata CSV: %w", err)
	}

	// Write chromatogram data CSV
	chromatogramPath := filepath.Join(dir, baseName+"_chromatogram.csv")
	if err := w.writeChromatogramCSV(data, chromatogramPath); err != nil {
		return fmt.Errorf("failed to write chromatogram CSV: %w", err)
	}

	// Write peaks CSV
	peaksPath := filepath.Join(dir, baseName+"_peaks.csv")
	if err := w.writePeaksCSV(data, peaksPath); err != nil {
		return fmt.Errorf("failed to write peaks CSV: %w", err)
	}

	return nil
}

func (w *CSVWriter) writeMetadataCSV(data *models.OutputData, filepath string) error {
	file, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	writer.Comma = w.delimiter
	defer writer.Flush()

	if err := writer.Write([]string{"Field", "Value"}); err != nil {
		return err
	}
	// Classify type
	sampleName := data.X.Name
	sampleType := "sample"
	if strings.Contains(strings.ToLower(sampleName), "blank") {
	sampleType = "blank"
	} else if strings.Contains(strings.ToLower(sampleName), "wash") {
	sampleType = "wash"
	}


	rows := [][]string{
		{"Name", data.X.Name},
		{"Date", data.X.Date},
		{"Type", sampleType}, 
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

func (w *CSVWriter) writeChromatogramCSV(data *models.OutputData, filepath string) error {
	file, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	writer.Comma = w.delimiter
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

func (w *CSVWriter) writePeaksCSV(data *models.OutputData, filepath string) error {
	file, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	writer.Comma = w.delimiter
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



// WriteSummaryCSV creates a summary CSV of multiple samples
func WriteSummaryCSV(outputs []*models.OutputData, filepath string) error {
	file, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	header := []string{
		"Sample Name",
		"Date",
		"Method",
		"Signal",
		"Peak Count",
		"Data Points",
		"Total Duration (min)",
		"Max Intensity",
		"Avg Intensity",
	}
	if err := writer.Write(header); err != nil {
		return err
	}

	// Write data for each sample
	for _, data := range outputs {
		var totalDuration float64
		var maxIntensity float32
		var avgIntensity float32

		if len(data.X.Data) > 0 {
			totalDuration = float64(data.X.Data[len(data.X.Data)-1].Time - data.X.Data[0].Time)
			
			// Calculate max and average intensity
			sum := float32(0)
			maxIntensity = data.X.Data[0].Intensity
			for _, point := range data.X.Data {
				if point.Intensity > maxIntensity {
					maxIntensity = point.Intensity
				}
				sum += point.Intensity
			}
			avgIntensity = sum / float32(len(data.X.Data))
		}

		row := []string{
			data.X.Name,
			data.X.Date,
			data.X.Method,
			data.X.Signal,
			strconv.Itoa(len(data.Y)),
			strconv.Itoa(len(data.X.Data)),
			formatFloat64(totalDuration),
			formatFloat32(maxIntensity),
			formatFloat32(avgIntensity),
		}
		if err := writer.Write(row); err != nil {
			return err
		}
	}

	return nil
}

// WriteStatsCSV writes extraction statistics in CSV format
func WriteStatsCSV(stats *models.ExtractionStats, filepath string) error {
	file, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	if err := writer.Write([]string{"Metric", "Value"}); err != nil {
		return err
	}

	rows := [][]string{
		{"Files Scanned", strconv.Itoa(stats.FilesScanned)},
		{"Bundles Found", strconv.Itoa(stats.BundlesFound)},
		{"Pairs Matched", strconv.Itoa(stats.PairsMatched)},
		{"Files Extracted", strconv.Itoa(stats.FilesExtracted)},
		{"Errors", strconv.Itoa(stats.Errors)},
	}

	for _, row := range rows {
		if err := writer.Write(row); err != nil {
			return err
		}
	}

	return nil
}

// WritePeakListCSV writes a detailed peak list
func WritePeakListCSV(peaks []models.PeakInfo, filepath string) error {
	file, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	header := []string{
		"Peak Number",
		"Begin Time (min)",
		"End Time (min)",
		"Retention Time (min)",
		"Area",
		"Height",
		"Width",
		"Tailing Factor",
		"Asymmetry",
	}
	if err := writer.Write(header); err != nil {
		return err
	}

	for _, peak := range peaks {
		row := []string{
			strconv.Itoa(peak.Number),
			formatFloat64(peak.BeginTime),
			formatFloat64(peak.EndTime),
			formatFloat64(peak.RetentionTime),
			formatFloat64(peak.Area),
			formatFloat64(peak.Height),
			formatFloat64(peak.Width),
			formatFloat64(peak.Tailing),
			formatFloat64(peak.Asymmetry),
		}
		if err := writer.Write(row); err != nil {
			return err
		}
	}

	return nil
}
