package ch

import (
	"fmt"
	"math"

	"github.com/hayat711/ade/pkg/models"
)

// Validate performs basic validation on parsed channel data
func Validate(ch *models.CHData) error {
	if ch.Name == "" {
		return fmt.Errorf("channel name is empty")
	}
	if ch.Unit == "" {
		return fmt.Errorf("unit is empty")
	}
	if len(ch.Data) == 0 {
		return fmt.Errorf("no data points found")
	}

	// Check for reasonable data ranges
	for i, dp := range ch.Data {
		if math.IsNaN(float64(dp.Time)) || math.IsInf(float64(dp.Time), 0) {
			return fmt.Errorf("invalid time value at point %d", i)
		}
		if math.IsNaN(float64(dp.Intensity)) || math.IsInf(float64(dp.Intensity), 0) {
			return fmt.Errorf("invalid intensity value at point %d", i)
		}
	}

	return nil
}

// ValidateStrict performs strict validation including data range checks
func ValidateStrict(ch *models.CHData) error {
	if err := Validate(ch); err != nil {
		return err
	}

	// Additional strict checks
	if ch.Date == "" {
		return fmt.Errorf("date is empty")
	}
	if ch.Method == "" {
		return fmt.Errorf("method is empty")
	}
	if ch.Signal == "" {
		return fmt.Errorf("signal is empty")
	}

	// Check time ordering
	for i := 1; i < len(ch.Data); i++ {
		if ch.Data[i].Time < ch.Data[i-1].Time {
			return fmt.Errorf("time values are not monotonically increasing at point %d", i)
		}
	}

	return nil
}

// CheckQuality performs quality checks and returns warnings
func CheckQuality(ch *models.CHData) []string {
	var warnings []string

	if len(ch.Data) == 0 {
		warnings = append(warnings, "no data points")
		return warnings
	}

	// Check for negative intensities
	negativeCount := 0
	for _, dp := range ch.Data {
		if dp.Intensity < 0 {
			negativeCount++
		}
	}
	if negativeCount > 0 {
		warnings = append(warnings, fmt.Sprintf("%d negative intensity values", negativeCount))
	}

	// Check for flat baseline (might indicate detector issue)
	if len(ch.Data) > 100 {
		firstHundred := ch.Data[:100]
		var sum float32
		for _, dp := range firstHundred {
			sum += dp.Intensity
		}
		avg := sum / float32(len(firstHundred))

		variance := float32(0)
		for _, dp := range firstHundred {
			diff := dp.Intensity - avg
			variance += diff * diff
		}
		variance /= float32(len(firstHundred))

		if variance < 0.01 {
			warnings = append(warnings, "baseline appears flat (possible detector issue)")
		}
	}

	// Check for data saturation
	stats := CalculateStatistics(ch)
	if stats.MaxIntensity > 2000 {
		warnings = append(warnings, "high signal intensity (possible saturation)")
	}

	// Check duration
	if len(ch.Data) > 1 {
		duration := ch.Data[len(ch.Data)-1].Time - ch.Data[0].Time
		if duration < 1.0 {
			warnings = append(warnings, "very short run duration")
		}
	}

	return warnings
}

// IsValid performs basic validation and returns true if data is valid
func IsValid(ch *models.CHData) bool {
	return Validate(ch) == nil
}