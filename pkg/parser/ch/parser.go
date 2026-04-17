// Package ch provides parsing for Agilent .CH binary files
package ch

import (
	"encoding/binary"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/hayat711/ade/pkg/models"
)

// Parser handles .CH file parsing
type Parser struct {
	// Add options/configuration if needed
}

// New creates a new CH parser
func New() *Parser {
	return &Parser{}
}

// Parse parses a .CH file buffer and returns channel data
func (p *Parser) Parse(data []byte) (*models.CHData, error) {
	return Parse179(data)
}

// Parse179 parses .CH files in format 179
func Parse179(data []byte) (*models.CHData, error) {
	if len(data) < 0x1800 {
		return nil, fmt.Errorf("buffer too small: %d bytes (expected at least 0x1800)", len(data))
	}

	ch := &models.CHData{}

	// Read strings at various offsets
	var err error

	ch.Unit, err = readStringAt(data, 0x104C)
	if err != nil {
		return nil, fmt.Errorf("failed to read unit: %w", err)
	}

	if ch.Unit != "mAU" {
		return nil, fmt.Errorf("invalid unit: %s (expected mAU)", ch.Unit)
	}

	ch.Name, err = readStringAt(data, 0x035A)
	if err != nil {
		return nil, fmt.Errorf("failed to read name: %w", err)
	}

	ch.Date, err = readStringAt(data, 0x0957)
	if err != nil {
		return nil, fmt.Errorf("failed to read date: %w", err)
	}

	ch.Method, err = readStringAt(data, 0x0A0E)
	if err != nil {
		return nil, fmt.Errorf("failed to read method: %w", err)
	}

	// Parse acquisition time
	if isoTime, err := ParseAgilentDate(ch.Date); err == nil {
		ch.AcqTimeISO = isoTime
	}

	ch.Signal, err = readStringAt(data, 0x1075)
	if err != nil {
		return nil, fmt.Errorf("failed to read signal: %w", err)
	}

	// Read scale factor (f64 at 0x127C, big-endian)
	if len(data) < 0x127C+8 {
		return nil, fmt.Errorf("buffer too small for scale factor")
	}
	scaleBits := binary.BigEndian.Uint64(data[0x127C : 0x127C+8])
	scale := float32(math.Float64frombits(scaleBits))

	// Read start time (f32 at 0x11A, big-endian)
	if len(data) < 0x11A+4 {
		return nil, fmt.Errorf("buffer too small for start time")
	}
	startBits := binary.BigEndian.Uint32(data[0x11A : 0x11A+4])
	start := math.Float32frombits(startBits)
	start = start / 1000.0 / 60.0 // Convert ms to minutes

	// Read end time (f32 at 0x11E, big-endian)
	if len(data) < 0x11E+4 {
		return nil, fmt.Errorf("buffer too small for end time")
	}
	endBits := binary.BigEndian.Uint32(data[0x11E : 0x11E+4])
	end := math.Float32frombits(endBits)
	end = end / 1000.0 / 60.0 // Convert ms to minutes

	// Read intensity data (starts at 0x1800, f64 little-endian values)
	dataLen := (len(data) - 0x1800) / 8
	ch.Data = make([]models.DataPoint, 0, dataLen)

	for i := 0; i < dataLen; i++ {
		offset := 0x1800 + (i * 8)
		if offset+8 > len(data) {
			break
		}

		// Calculate time point
		time := start + end*(float32(i)/float32(dataLen-1))

		// Read intensity (f64 little-endian)
		intensityBits := binary.LittleEndian.Uint64(data[offset : offset+8])
		intensity := float32(math.Float64frombits(intensityBits))
		intensity = intensity * scale

		ch.Data = append(ch.Data, models.DataPoint{
			Time:      time,
			Intensity: intensity,
		})
	}

	return ch, nil
}

// readStringAt reads a length-prefixed UTF-16 string at the given offset
// Format: 1 byte length, then length * 2 bytes of UTF-16 LE data
func readStringAt(data []byte, offset int) (string, error) {
	if offset >= len(data) {
		return "", fmt.Errorf("offset %d out of bounds", offset)
	}

	length := int(data[offset])
	if length == 0 {
		return "", nil
	}

	strOffset := offset + 1
	strEnd := strOffset + (length * 2)

	if strEnd > len(data) {
		return "", fmt.Errorf("string data extends beyond buffer bounds")
	}

	// Read UTF-16 LE encoded string
	utf16Data := data[strOffset:strEnd]
	runes := make([]rune, 0, length)

	for i := 0; i < len(utf16Data); i += 2 {
		if i+1 >= len(utf16Data) {
			break
		}
		char := uint16(utf16Data[i]) | uint16(utf16Data[i+1])<<8
		runes = append(runes, rune(char))
	}

	return string(runes), nil
}

// ParseWithFormat attempts to parse a .CH file with automatic format detection
func ParseWithFormat(data []byte) (*models.CHData, error) {
	// Try format 179 first (most common)
	ch, err := Parse179(data)
	if err == nil {
		return ch, nil
	}

	// Could add other format parsers here in the future
	return nil, fmt.Errorf("failed to parse .CH file: %w", err)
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