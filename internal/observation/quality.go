package observation

import (
	"math"
	"sort"

	"calibration-hub/internal/domain"
)

type QualitySummary struct {
	Count            int     `json:"count"`
	AverageDeviation float64 `json:"average_deviation"`
	MaxDeviation     float64 `json:"max_deviation"`
	MinMeasured      float64 `json:"min_measured"`
	MaxMeasured      float64 `json:"max_measured"`
	WithinTolerance  int     `json:"within_tolerance"`
}

func Summarize(items []domain.Observation, tolerance float64) QualitySummary {
	if len(items) == 0 {
		return QualitySummary{}
	}
	summary := QualitySummary{Count: len(items), MinMeasured: items[0].Measured, MaxMeasured: items[0].Measured}
	for _, item := range items {
		summary.AverageDeviation += item.Deviation
		absolute := math.Abs(item.Deviation)
		if absolute > summary.MaxDeviation {
			summary.MaxDeviation = absolute
		}
		if item.Measured < summary.MinMeasured {
			summary.MinMeasured = item.Measured
		}
		if item.Measured > summary.MaxMeasured {
			summary.MaxMeasured = item.Measured
		}
		if absolute <= tolerance {
			summary.WithinTolerance++
		}
	}
	summary.AverageDeviation = round(summary.AverageDeviation/float64(summary.Count), 4)
	summary.MaxDeviation = round(summary.MaxDeviation, 4)
	return summary
}

func LargestDeviation(items []domain.Observation) (domain.Observation, bool) {
	if len(items) == 0 {
		return domain.Observation{}, false
	}
	ordered := append([]domain.Observation(nil), items...)
	sort.Slice(ordered, func(left, right int) bool {
		return math.Abs(ordered[left].Deviation) > math.Abs(ordered[right].Deviation)
	})
	return ordered[0], true
}

func StableMeasurements(items []domain.Observation, spreadLimit float64) bool {
	if len(items) < 2 {
		return true
	}
	minimum, maximum := items[0].Measured, items[0].Measured
	for _, item := range items[1:] {
		if item.Measured < minimum {
			minimum = item.Measured
		}
		if item.Measured > maximum {
			maximum = item.Measured
		}
	}
	return maximum-minimum <= spreadLimit
}
