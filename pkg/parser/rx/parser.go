// Package rx provides parsing for Agilent .rx (ACAML) files
package rx

import (
	"archive/zip"
	"encoding/xml"
	"fmt"

	"github.com/hayat711/ade/pkg/models"
)

// Parser handles .rx file parsing
type Parser struct{}

// New creates a new RX parser
func New() *Parser {
	return &Parser{}
}

// ParseFromZip parses ACAML from a zip.Reader
func (p *Parser) ParseFromZip(zipReader *zip.Reader) (*models.ACAML, error) {
	return ParseACAMLFromZip(zipReader)
}

// ParseFromBytes parses ACAML from raw bytes
func (p *Parser) ParseFromBytes(data []byte) (*models.ACAML, error) {
	var acaml models.ACAML
	if err := xml.Unmarshal(data, &acaml); err != nil {
		return nil, fmt.Errorf("failed to parse ACAML XML: %w", err)
	}
	return &acaml, nil
}

// ParseACAMLFromZip opens and parses Base/InjectionACAML from a zip archive
func ParseACAMLFromZip(zipReader *zip.Reader) (*models.ACAML, error) {
	file, err := zipReader.Open("Base/InjectionACAML")
	if err != nil {
		return nil, fmt.Errorf("failed to open Base/InjectionACAML: %w", err)
	}
	defer file.Close()

	var acaml models.ACAML
	if err := xml.NewDecoder(file).Decode(&acaml); err != nil {
		return nil, fmt.Errorf("failed to decode ACAML XML: %w", err)
	}

	return &acaml, nil
}

// ExtractPeaks extracts all peaks from ACAML data
func ExtractPeaks(acaml *models.ACAML) []models.Peak {
	var peaks []models.Peak

	for _, result := range acaml.Doc.Content.Injections.Result.SignalResult {
		for _, peak := range result.Peak {
			peaks = append(peaks, models.Peak{
				BeginTime: peak.BeginTime.Val,
				EndTime:   peak.EndTime.Val,
			})
		}
	}

	return peaks
}

// HasManualIntegration checks if the injection has manual integration
func HasManualIntegration(acaml *models.ACAML) bool {
	manualFields := []string{"ManuallyDeletedRanges", "ManualIntegration"}

	for _, field := range acaml.Doc.Content.Injections.Result.ComplexCustomFields.CustomField {
		for _, manual := range manualFields {
			if field.Name == manual {
				return true
			}
		}
	}

	return false
}

// GetCustomFields returns all custom field names
func GetCustomFields(acaml *models.ACAML) []string {
	var fields []string
	for _, field := range acaml.Doc.Content.Injections.Result.ComplexCustomFields.CustomField {
		fields = append(fields, field.Name)
	}
	return fields
}

// GetPeakCount returns the total number of peaks
func GetPeakCount(acaml *models.ACAML) int {
	count := 0
	for _, result := range acaml.Doc.Content.Injections.Result.SignalResult {
		count += len(result.Peak)
	}
	return count
}

// ValidatePeaks checks if peak data is valid
func ValidatePeaks(peaks []models.Peak) error {
	if len(peaks) == 0 {
		return fmt.Errorf("no peaks found")
	}

	for i, peak := range peaks {
		if peak.BeginTime >= peak.EndTime {
			return fmt.Errorf("invalid peak %d: begin time >= end time", i)
		}
		if peak.BeginTime < 0 || peak.EndTime < 0 {
			return fmt.Errorf("invalid peak %d: negative time values", i)
		}
	}

	return nil
}