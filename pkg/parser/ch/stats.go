package ch

import (
	"fmt"

	"github.com/hayat711/ade/pkg/models"
)

// CalculateStatistics calculates basic statistics for channel data
func CalculateStatistics(ch *models.CHData) *models.CHStatistics {
	if len(ch.Data) == 0 {
		return &models.CHStatistics{}
	}

	stats := &models.CHStatistics{
		MinTime:      ch.Data[0].Time,
		MaxTime:      ch.Data[0].Time,
		MinIntensity: ch.Data[0].Intensity,
		MaxIntensity: ch.Data[0].Intensity,
		DataPoints:   len(ch.Data),
	}

	var sum float32
	for _, dp := range ch.Data {
		if dp.Time < stats.MinTime {
			stats.MinTime = dp.Time
		}
		if dp.Time > stats.MaxTime {
			stats.MaxTime = dp.Time
		}
		if dp.Intensity < stats.MinIntensity {
			stats.MinIntensity = dp.Intensity
		}
		if dp.Intensity > stats.MaxIntensity {
			stats.MaxIntensity = dp.Intensity
		}
		sum += dp.Intensity
	}

	stats.AvgIntensity = sum / float32(len(ch.Data))
	return stats
}

// Interpolate returns intensity at a specific time using linear interpolation
func Interpolate(ch *models.CHData, time float32) (float32, error) {
	if len(ch.Data) == 0 {
		return 0, fmt.Errorf("no data points")
	}

	// Binary search for the right interval
	left, right := 0, len(ch.Data)-1

	if time <= ch.Data[left].Time {
		return ch.Data[left].Intensity, nil
	}
	if time >= ch.Data[right].Time {
		return ch.Data[right].Intensity, nil
	}

	for left < right-1 {
		mid := (left + right) / 2
		if ch.Data[mid].Time < time {
			left = mid
		} else {
			right = mid
		}
	}

	// Linear interpolation
	t0, t1 := ch.Data[left].Time, ch.Data[right].Time
	i0, i1 := ch.Data[left].Intensity, ch.Data[right].Intensity

	ratio := (time - t0) / (t1 - t0)
	return i0 + ratio*(i1-i0), nil
}

// GetTimeRange returns the time range covered by the data
func GetTimeRange(ch *models.CHData) (start, end float32, ok bool) {
	if len(ch.Data) == 0 {
		return 0, 0, false
	}
	return ch.Data[0].Time, ch.Data[len(ch.Data)-1].Time, true
}

// GetIntensityRange returns the intensity range in the data
func GetIntensityRange(ch *models.CHData) (min, max float32, ok bool) {
	if len(ch.Data) == 0 {
		return 0, 0, false
	}

	min = ch.Data[0].Intensity
	max = ch.Data[0].Intensity

	for _, dp := range ch.Data[1:] {
		if dp.Intensity < min {
			min = dp.Intensity
		}
		if dp.Intensity > max {
			max = dp.Intensity
		}
	}

	return min, max, true
}

// GetDataPointCount returns the number of data points
func GetDataPointCount(ch *models.CHData) int {
	return len(ch.Data)
}

// FindPeakMaxima finds local maxima in the chromatogram
func FindPeakMaxima(ch *models.CHData, threshold float32) []models.DataPoint {
	if len(ch.Data) < 3 {
		return nil
	}

	var maxima []models.DataPoint

	for i := 1; i < len(ch.Data)-1; i++ {
		if ch.Data[i].Intensity > ch.Data[i-1].Intensity &&
			ch.Data[i].Intensity > ch.Data[i+1].Intensity &&
			ch.Data[i].Intensity > threshold {
			maxima = append(maxima, ch.Data[i])
		}
	}

	return maxima
}

// CalculateBaseline estimates the baseline level
func CalculateBaseline(ch *models.CHData) float32 {
	if len(ch.Data) == 0 {
		return 0
	}

	// Simple baseline estimation: average of lowest 10% of points
	n := len(ch.Data) / 10
	if n < 1 {
		n = 1
	}

	// Find n lowest points
	var sum float32
	count := 0

	for i := 0; i < len(ch.Data) && count < n; i++ {
		sum += ch.Data[i].Intensity
		count++
	}

	return sum / float32(count)
}

// GetSignalToNoise calculates signal-to-noise ratio
func GetSignalToNoise(ch *models.CHData) float32 {
	if len(ch.Data) == 0 {
		return 0
	}

	stats := CalculateStatistics(ch)
	baseline := CalculateBaseline(ch)
	signal := stats.MaxIntensity - baseline

	if baseline == 0 {
		return 0
	}

	return signal / baseline
}