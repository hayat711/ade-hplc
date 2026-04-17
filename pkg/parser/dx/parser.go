// Package dx provides parsing for Agilent .dx (ACMD) files
package dx

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"

	"github.com/hayat711/ade/pkg/models"
)

// Parser handles .dx file parsing
type Parser struct{}

// New creates a new DX parser
func New() *Parser {
	return &Parser{}
}

// ParseFromZip parses ACMD from a zip.Reader
func (p *Parser) ParseFromZip(zipReader *zip.Reader) (*models.ACMD, error) {
	return ParseACMDFromZip(zipReader)
}

// ParseFromBytes parses ACMD from raw bytes
func (p *Parser) ParseFromBytes(data []byte) (*models.ACMD, error) {
	var acmd models.ACMD
	if err := xml.Unmarshal(data, &acmd); err != nil {
		return nil, fmt.Errorf("failed to parse ACMD XML: %w", err)
	}
	return &acmd, nil
}

// ParseACMDFromZip opens and parses injection.acmd from a zip archive
func ParseACMDFromZip(zipReader *zip.Reader) (*models.ACMD, error) {
	file, err := zipReader.Open("injection.acmd")
	if err != nil {
		return nil, fmt.Errorf("failed to open injection.acmd: %w", err)
	}
	defer file.Close()

	var acmd models.ACMD
	if err := xml.NewDecoder(file).Decode(&acmd); err != nil {
		return nil, fmt.Errorf("failed to decode ACMD XML: %w", err)
	}

	return &acmd, nil
}

// ReadCHFileFromZip reads a .CH file from the zip archive
func ReadCHFileFromZip(zipReader *zip.Reader, traceID string) ([]byte, error) {
	filename := traceID + ".CH"
	file, err := zipReader.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open %s: %w", filename, err)
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read %s: %w", filename, err)
	}

	return data, nil
}

// FindSignalByChannel finds a signal by channel name
func FindSignalByChannel(acmd *models.ACMD, channelName string) (*models.Signal, error) {
	for i := range acmd.InjectionInfo.Signals.Signal {
		if acmd.InjectionInfo.Signals.Signal[i].ChannelName == channelName {
			return &acmd.InjectionInfo.Signals.Signal[i], nil
		}
	}
	return nil, fmt.Errorf("signal not found for channel: %s", channelName)
}

// ListChannels returns all available channel names
func ListChannels(acmd *models.ACMD) []string {
	var channels []string
	for _, signal := range acmd.InjectionInfo.Signals.Signal {
		channels = append(channels, signal.ChannelName)
	}
	return channels
}

// GetTraceID gets the trace ID for a given channel
func GetTraceID(acmd *models.ACMD, channelName string) (string, error) {
	signal, err := FindSignalByChannel(acmd, channelName)
	if err != nil {
		return "", err
	}
	return signal.TraceID, nil
}