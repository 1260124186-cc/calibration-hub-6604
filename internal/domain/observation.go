package domain

import (
	"math"
	"sort"
	"time"
)

func (observation Observation) AbsoluteDeviation() float64 {
	return math.Abs(observation.Deviation)
}

func (observation Observation) WithinTolerance(tolerance float64) bool {
	return observation.AbsoluteDeviation() <= tolerance*2
}

func (observation Observation) CapturedLabel() string {
	return observation.CapturedAt.UTC().Format(time.RFC3339)
}

func (observation Observation) ValidateForPlan(plan CalibrationPlan) error {
	if observation.PlanID != plan.ID {
		return ValidationError{Field: "plan_id", Message: "does not match the selected plan"}
	}
	target, exists := plan.StepTarget(observation.Step)
	if !exists {
		return ValidationError{Field: "step", Message: "does not exist in the selected plan"}
	}
	if observation.Target != target {
		return ValidationError{Field: "target", Message: "does not match the selected step"}
	}
	if err := RequireText("captured_by", observation.CapturedBy, 80); err != nil {
		return err
	}
	if err := RequireRange("measured", observation.Measured, plan.TargetMin-50, plan.TargetMax+50); err != nil {
		return err
	}
	if math.Abs(observation.Deviation-(observation.Measured-observation.Target)) > 0.0001 {
		return ValidationError{Field: "deviation", Message: "does not match measured and target values"}
	}
	if observation.CapturedAt.IsZero() {
		return ValidationError{Field: "captured_at", Message: "is required"}
	}
	return nil
}

func SortObservations(items []Observation) []Observation {
	result := append([]Observation(nil), items...)
	sort.Slice(result, func(left, right int) bool {
		if result[left].Step == result[right].Step {
			return result[left].CapturedAt.Before(result[right].CapturedAt)
		}
		return result[left].Step < result[right].Step
	})
	return result
}

func ObservationIssues(items []Observation, tolerance float64) []int {
	issues := []int{}
	for _, observation := range SortObservations(items) {
		if !observation.WithinTolerance(tolerance) {
			issues = append(issues, observation.Step)
		}
	}
	return issues
}
