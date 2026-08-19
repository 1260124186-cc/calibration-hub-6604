package analytics

import (
	"math"
	"sort"

	"calibration-hub/internal/domain"
)

type ObservationInsight struct {
	PlanID            string           `json:"plan_id"`
	DeviceID          string           `json:"device_id"`
	Stage             domain.PlanStage `json:"stage"`
	SampleCount       int              `json:"sample_count"`
	ExpectedCount     int              `json:"expected_count"`
	CoveragePercent   int              `json:"coverage_percent"`
	AverageDeviation  float64          `json:"average_deviation"`
	AbsoluteDeviation float64          `json:"absolute_deviation"`
	MaximumDeviation  float64          `json:"maximum_deviation"`
	MinimumDeviation  float64          `json:"minimum_deviation"`
	WithinTolerance   int              `json:"within_tolerance"`
	OutsideTolerance  int              `json:"outside_tolerance"`
	MissingSteps      []int            `json:"missing_steps"`
	OutlyingSteps     []int            `json:"outlying_steps"`
	Trend             string           `json:"trend"`
	Confidence        string           `json:"confidence"`
}

func Analyze(plan domain.CalibrationPlan, device domain.DeviceProfile, observations []domain.Observation) ObservationInsight {
	insight := ObservationInsight{
		PlanID: plan.ID, DeviceID: device.ID, Stage: plan.Stage, ExpectedCount: len(plan.Steps),
		MinimumDeviation: 0, MissingSteps: []int{}, OutlyingSteps: []int{}, Trend: "insufficient_data", Confidence: "low",
	}
	byStep := map[int]domain.Observation{}
	for _, observation := range observations {
		byStep[observation.Step] = observation
	}
	for _, step := range plan.Steps {
		observation, captured := byStep[step.Number]
		if !captured {
			insight.MissingSteps = append(insight.MissingSteps, step.Number)
			continue
		}
		insight.SampleCount++
		insight.AverageDeviation += observation.Deviation
		absolute := math.Abs(observation.Deviation)
		insight.AbsoluteDeviation += absolute
		if insight.SampleCount == 1 || observation.Deviation < insight.MinimumDeviation {
			insight.MinimumDeviation = observation.Deviation
		}
		if insight.SampleCount == 1 || observation.Deviation > insight.MaximumDeviation {
			insight.MaximumDeviation = observation.Deviation
		}
		if observation.WithinTolerance(device.Tolerance * 2) {
			insight.WithinTolerance++
		} else {
			insight.OutsideTolerance++
			insight.OutlyingSteps = append(insight.OutlyingSteps, observation.Step)
		}
	}
	if insight.ExpectedCount > 0 {
		insight.CoveragePercent = insight.SampleCount * 100 / insight.ExpectedCount
	}
	if insight.SampleCount > 0 {
		insight.AverageDeviation = round(insight.AverageDeviation/float64(insight.SampleCount), 4)
		insight.AbsoluteDeviation = round(insight.AbsoluteDeviation/float64(insight.SampleCount), 4)
	}
	sort.Ints(insight.MissingSteps)
	sort.Ints(insight.OutlyingSteps)
	insight.Trend = classifyTrend(insight, device.Tolerance)
	insight.Confidence = classifyConfidence(insight)
	return insight
}

func classifyTrend(insight ObservationInsight, tolerance float64) string {
	if insight.SampleCount == 0 {
		return "insufficient_data"
	}
	if insight.OutsideTolerance > 0 {
		if insight.MaximumDeviation > tolerance && insight.MinimumDeviation < -tolerance {
			return "mixed_drift"
		}
		if insight.MaximumDeviation > tolerance {
			return "positive_drift"
		}
		return "negative_drift"
	}
	if math.Abs(insight.AverageDeviation) <= tolerance*0.15 {
		return "centered"
	}
	if insight.AverageDeviation > 0 {
		return "slightly_high"
	}
	return "slightly_low"
}

func classifyConfidence(insight ObservationInsight) string {
	if insight.ExpectedCount == 0 || insight.SampleCount == 0 {
		return "low"
	}
	if insight.CoveragePercent < 50 {
		return "low"
	}
	if insight.CoveragePercent < 100 || insight.OutsideTolerance > 0 {
		return "medium"
	}
	return "high"
}

func round(value float64, digits int) float64 {
	factor := math.Pow10(digits)
	return math.Round(value*factor) / factor
}
