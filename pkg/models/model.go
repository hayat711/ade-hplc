// Package models defines core data structures for ADE
package models

import "encoding/xml"

// CHData represents channel chromatogram data
type CHData struct {
	Name   string      `json:"name" cbor:"name"`
	Date   string      `json:"date" cbor:"date"`
	Method string      `json:"method" cbor:"method"`
	Signal string      `json:"signal" cbor:"signal"`
	Unit   string      `json:"unit" cbor:"unit"`
	Data   []DataPoint `json:"data" cbor:"data"`
	AcqTimeISO string `json:"acquisition_time,omitempty"`
}

// DataPoint represents a single chromatogram data point
type DataPoint struct {
	Time      float32 `json:"time" cbor:"time"`
	Intensity float32 `json:"intensity" cbor:"intensity"`
}

// Peak represents a detected chromatographic peak
type Peak struct {
	BeginTime float64 `json:"begin_time" cbor:"begin_time"`
	EndTime   float64 `json:"end_time" cbor:"end_time"`
}

// OutputData is the main output structure combining chromatogram and peaks
type OutputData struct {
	X *CHData `json:"x" cbor:"x"`
	Y []Peak  `json:"y" cbor:"y"`
}

// ACMD represents the injection.acmd XML structure from .dx files
type ACMD struct {
	XMLName       xml.Name      `xml:"ACMD"`
	InjectionInfo InjectionInfo `xml:"InjectionInfo"`
}

// InjectionInfo contains information about the injection
type InjectionInfo struct {
	Signals Signals `xml:"Signals"`
}

// Signals contains signal/channel information
type Signals struct {
	Signal []Signal `xml:"Signal"`
}

// Signal represents a detector channel
type Signal struct {
	TraceID     string `xml:"TraceId"`
	ChannelName string `xml:"ChannelName"`
}

// ACAML represents the Base/InjectionACAML XML structure from .rx files
type ACAML struct {
	XMLName xml.Name `xml:"ACAML"`
	Doc     Doc      `xml:"Doc"`
}

// Doc is the document wrapper in ACAML
type Doc struct {
	Content Content `xml:"Content"`
}

// Content contains the main injection data
type Content struct {
	Injections Injections `xml:"Injections"`
}

// Injections wraps the injection result
type Injections struct {
	Result InjectionResult `xml:"Result"`
}

// InjectionResult contains injection results and peaks
type InjectionResult struct {
	ComplexCustomFields ComplexCustomFields `xml:"ComplexCustomFields"`
	SignalResult        []SignalResult      `xml:"SignalResult"`
}

// ComplexCustomFields contains custom field metadata
type ComplexCustomFields struct {
	CustomField []CustomField `xml:"CustomField"`
}

// CustomField represents a custom metadata field
type CustomField struct {
	Name string `xml:"Name,attr"`
}

// SignalResult contains peak results for a signal
type SignalResult struct {
	Peak []PeakData `xml:"Peak"`
}

// PeakData represents a single peak from integration
type PeakData struct {
	BeginTime ValueWithUnit `xml:"BeginTime"`
	EndTime   ValueWithUnit `xml:"EndTime"`
}

// ValueWithUnit represents a value with its unit
type ValueWithUnit struct {
	Val  float64 `xml:"val,attr"`
	Unit string  `xml:"unit,attr"`
}

// ExtractionStats tracks extraction statistics
type ExtractionStats struct {
	FilesScanned   int
	BundlesFound   int
	PairsMatched   int
	FilesExtracted int
	Errors         int
}

// FileSet represents the manifest XML structure
type FileSet struct {
	XMLName xml.Name `xml:"FileSet"`
	Files   Files    `xml:"Files"`
}

// Files contains file entries
type Files struct {
	File []FileEntry `xml:"File"`
}

// FileEntry represents a file in the manifest
type FileEntry struct {
	Name string `xml:"Path,attr"`
	Hash string `xml:"Identifier,attr"`
}

// ExtractionJob represents a single extraction task
type ExtractionJob struct {
	Name   string
	DxPath string
	RxPath string
}

// ExtractionMetadata tracks metadata about the extraction process
type ExtractionMetadata struct {
	SourceDX      string `json:"source_dx"`
	SourceRX      string `json:"source_rx"`
	ExtractedAt   string `json:"extracted_at"`
	ExtractorVer  string `json:"extractor_version"`
	ChannelFilter string `json:"channel_filter"`
}

// SampleInfo contains detailed sample metadata
type SampleInfo struct {
	Name         string  `json:"name"`
	InjectionID  string  `json:"injection_id"`
	SequenceName string  `json:"sequence_name"`
	Operator     string  `json:"operator"`
	InstrumentID string  `json:"instrument_id"`
	InjVolume    float64 `json:"injection_volume"`
	Dilution     float64 `json:"dilution"`
}

// MethodInfo contains analytical method information
type MethodInfo struct {
	Name        string  `json:"name"`
	Version     string  `json:"version"`
	Description string  `json:"description"`
	FlowRate    float64 `json:"flow_rate"`
	Temperature float64 `json:"temperature"`
}

// QualityFlags contains quality control indicators
type QualityFlags struct {
	ManualIntegration bool     `json:"manual_integration"`
	BaselineWarning   bool     `json:"baseline_warning"`
	OverloadedPeaks   bool     `json:"overloaded_peaks"`
	NegativePeaks     bool     `json:"negative_peaks"`
	Warnings          []string `json:"warnings,omitempty"`
}

// CHStatistics contains statistical information about channel data
type CHStatistics struct {
	MinTime      float32 `json:"min_time"`
	MaxTime      float32 `json:"max_time"`
	MinIntensity float32 `json:"min_intensity"`
	MaxIntensity float32 `json:"max_intensity"`
	AvgIntensity float32 `json:"avg_intensity"`
	DataPoints   int     `json:"data_points"`
}