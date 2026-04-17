package models

// PeakInfo represents detailed peak information
type PeakInfo struct {
	Number      int     `json:"number"`
	BeginTime   float64 `json:"begin_time"`
	EndTime     float64 `json:"end_time"`
	RetentionTime float64 `json:"retention_time"`
	Area        float64 `json:"area"`
	Height      float64 `json:"height"`
	Width       float64 `json:"width"`
	Tailing     float64 `json:"tailing_factor"`
	Asymmetry   float64 `json:"asymmetry"`
}