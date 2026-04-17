package output

import (
	"fmt"
	"os"

	"github.com/fxamacker/cbor/v2"
	"github.com/hayat711/ade/pkg/models"
)

// CBORWriter handles CBOR format writing
type CBORWriter struct {
	mode cbor.EncMode
}

// NewCBORWriter creates a new CBOR writer
func NewCBORWriter() (*CBORWriter, error) {
	mode, err := cbor.EncOptions{
		Sort:        cbor.SortCanonical,
		Time:        cbor.TimeRFC3339,
		IndefLength: cbor.IndefLengthForbidden,
	}.EncMode()
	if err != nil {
		return nil, fmt.Errorf("failed to create CBOR encoder: %w", err)
	}

	return &CBORWriter{mode: mode}, nil
}

// Write writes data in CBOR format
func (w *CBORWriter) Write(data *models.OutputData, filepath string) error {
	cborData, err := w.mode.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal CBOR: %w", err)
	}

	if err := os.WriteFile(filepath, cborData, 0644); err != nil {
		return fmt.Errorf("failed to write CBOR file: %w", err)
	}

	return nil
}



// WriteEnhancedCBOR writes enhanced data in CBOR format
func WriteEnhancedCBOR(data *models.EnhancedOutputData, filepath string) error {
	mode, err := cbor.EncOptions{
		Sort:        cbor.SortCanonical,
		Time:        cbor.TimeRFC3339,
		IndefLength: cbor.IndefLengthForbidden,
	}.EncMode()
	if err != nil {
		return fmt.Errorf("failed to create CBOR encoder: %w", err)
	}

	cborData, err := mode.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal enhanced CBOR: %w", err)
	}

	if err := os.WriteFile(filepath, cborData, 0644); err != nil {
		return fmt.Errorf("failed to write enhanced CBOR file: %w", err)
	}

	return nil
}



// ReadEnhancedCBOR reads an enhanced CBOR file
func ReadEnhancedCBOR(filepath string) (*models.EnhancedOutputData, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to read enhanced CBOR file: %w", err)
	}

	var output models.EnhancedOutputData
	if err := cbor.Unmarshal(data, &output); err != nil {
		return nil, fmt.Errorf("failed to unmarshal enhanced CBOR: %w", err)
	}

	return &output, nil
}

// CBORToJSON converts a CBOR file to JSON
func CBORToJSON(cborPath, jsonPath string) error {
	data, err := ReadCBOR(cborPath)
	if err != nil {
		return fmt.Errorf("failed to read CBOR: %w", err)
	}

	return WriteJSON(data, jsonPath)
}

// IsCBORFile checks if a file is valid CBOR
func IsCBORFile(filepath string) bool {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return false
	}

	var output models.OutputData
	return cbor.Unmarshal(data, &output) == nil
}