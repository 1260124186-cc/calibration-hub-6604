package observation

import (
	"sort"

	"calibration-hub/internal/domain"
)

type StepSeries struct {
	Step       int     `json:"step"`
	Target     float64 `json:"target"`
	Measured   float64 `json:"measured"`
	Deviation  float64 `json:"deviation"`
	CapturedBy string  `json:"captured_by"`
}

func BuildSeries(plan domain.CalibrationPlan, observations []domain.Observation) []StepSeries {
	byStep := map[int]domain.Observation{}
	for _, observation := range observations {
		byStep[observation.Step] = observation
	}
	series := make([]StepSeries, 0, len(plan.Steps))
	for _, step := range plan.Steps {
		item := StepSeries{Step: step.Number, Target: step.Target}
		if observation, exists := byStep[step.Number]; exists {
			item.Measured = observation.Measured
			item.Deviation = observation.Deviation
			item.CapturedBy = observation.CapturedBy
		}
		series = append(series, item)
	}
	sort.Slice(series, func(left, right int) bool { return series[left].Step < series[right].Step })
	return series
}

func CapturedStepCount(series []StepSeries) int {
	count := 0
	for _, item := range series {
		if item.CapturedBy != "" {
			count++
		}
	}
	return count
}
