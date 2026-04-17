package models



// EnhancedOutputData includes additional metadata
type EnhancedOutputData struct {
	OutputData
	Sample          *SampleInfo         `json:"sample,omitempty"`
	Method          *MethodInfo         `json:"method,omitempty"`
	Instrument      *InstrumentInfo     `json:"instrument,omitempty"`
	Processing      *ProcessingInfo     `json:"processing,omitempty"`
	Quality         *QualityFlags       `json:"quality,omitempty"`
	Metadata        *ExtractionMetadata `json:"metadata,omitempty"`
	SystemSuit      *SystemSuitability  `json:"system_suitability,omitempty"`
	Compounds       []CompoundInfo      `json:"compounds,omitempty"`
	Timestamp       string              `json:"timestamp"`
	Version         string              `json:"version"`
}

// InstrumentInfo contains basic instrument metadata
type InstrumentInfo struct {
	Name     string `json:"name,omitempty"`
	Model    string `json:"model,omitempty"`
	Serial   string `json:"serial,omitempty"`
	Vendor   string `json:"vendor,omitempty"`
	Software string `json:"software,omitempty"`
}

// CompoundInfo contains information about a detected compound
type CompoundInfo struct {
	Name          string            `json:"name,omitempty"`
	Formula       string            `json:"formula,omitempty"`
	Mass          float64           `json:"mass,omitempty"`
	RetentionTime float64           `json:"retention_time,omitempty"`
	Ion           string            `json:"ion,omitempty"`
	Intensity     float64           `json:"intensity,omitempty"`
	Annotations   map[string]string `json:"annotations,omitempty"`
}

// SystemSuitability contains system suitability checks and results
type SystemSuitability struct {
	Passed    bool              `json:"passed"`
	Checks    map[string]bool   `json:"checks,omitempty"`
	Details   string            `json:"details,omitempty"`
	CheckedAt string            `json:"checked_at,omitempty"`
}

// ProcessingInfo contains metadata about how data was processed
type ProcessingInfo struct {
	Steps      []string          `json:"steps,omitempty"`
	Parameters map[string]string `json:"parameters,omitempty"`
	Software   string            `json:"software,omitempty"`
	Operator   string            `json:"operator,omitempty"`
	Notes      string            `json:"notes,omitempty"`
}





// ExtractionResult represents the result of an extraction job
type ExtractionResult struct {
	Job     *ExtractionJob
	Data    *OutputData
	Error   error
	Success bool
}

// BatchResult represents results from batch processing
type BatchResult struct {
	TotalJobs      int                   `json:"total_jobs"`
	Successful     int                   `json:"successful"`
	Failed         int                   `json:"failed"`
	Results        []*ExtractionResult   `json:"results,omitempty"`
	Stats          *ExtractionStats      `json:"stats"`
	StartTime      string                `json:"start_time"`
	EndTime        string                `json:"end_time"`
	DurationSec    float64               `json:"duration_seconds"`
}

// SummaryReport contains a summary of extracted data
type SummaryReport struct {
	TotalSamples   int                 `json:"total_samples"`
	TotalPeaks     int                 `json:"total_peaks"`
	Samples        []SampleSummary     `json:"samples"`
	GeneratedAt    string              `json:"generated_at"`
	Version        string              `json:"version"`
}

// SampleSummary contains summary information for one sample
type SampleSummary struct {
	Name           string  `json:"name"`
	Date           string  `json:"date"`
	Method         string  `json:"method"`
	PeakCount      int     `json:"peak_count"`
	DataPoints     int     `json:"data_points"`
	Duration       float64 `json:"duration_minutes"`
	MaxIntensity   float64 `json:"max_intensity"`
	AvgIntensity   float64 `json:"avg_intensity"`
}

// ComparisonResult represents a comparison between samples
type ComparisonResult struct {
	Sample1         string             `json:"sample1"`
	Sample2         string             `json:"sample2"`
	PeakCorrelation float64            `json:"peak_correlation"`
	RMSEIntensity   float64            `json:"rmse_intensity"`
	Differences     []string           `json:"differences"`
	Similarity      float64            `json:"similarity_percent"`
}

// ExportOptions contains options for data export
type ExportOptions struct {
	Format          string   `json:"format"`
	IncludeMetadata bool     `json:"include_metadata"`
	Compress        bool     `json:"compress"`
	Fields          []string `json:"fields,omitempty"`
	Delimiter       string   `json:"delimiter,omitempty"`
	DecimalPlaces   int      `json:"decimal_places"`
}