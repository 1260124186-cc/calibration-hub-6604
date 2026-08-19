package domain

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

func NewPlanStep(number int, target float64) PlanStep {
	return PlanStep{Number: number, Target: target, Label: fmt.Sprintf("point-%d", number), Required: true}
}

func (plan CalibrationPlan) HasStep(number int) bool {
	for _, step := range plan.Steps {
		if step.Number == number {
			return true
		}
	}
	return false
}

func (plan CalibrationPlan) StepTarget(number int) (float64, bool) {
	for _, step := range plan.Steps {
		if step.Number == number {
			return step.Target, true
		}
	}
	return 0, false
}

func (plan CalibrationPlan) StepLabels() []string {
	labels := make([]string, 0, len(plan.Steps))
	for _, step := range plan.Steps {
		labels = append(labels, step.Label)
	}
	return labels
}

func (plan CalibrationPlan) RangeSpan() float64 {
	return plan.TargetMax - plan.TargetMin
}

func (plan CalibrationPlan) IsOwnedBy(operator string) bool {
	return strings.EqualFold(strings.TrimSpace(plan.Operator), strings.TrimSpace(operator))
}

func (plan CalibrationPlan) AgeAt(current time.Time) time.Duration {
	if current.Before(plan.CreatedAt) {
		return 0
	}
	return current.Sub(plan.CreatedAt)
}

func SortedSteps(steps []PlanStep) []PlanStep {
	result := append([]PlanStep(nil), steps...)
	sort.Slice(result, func(left, right int) bool { return result[left].Number < result[right].Number })
	return result
}

func ValidatePlanShape(plan CalibrationPlan) error {
	if err := RequireText("plan_id", plan.ID, 120); err != nil {
		return err
	}
	if err := RequireText("device_id", plan.DeviceID, 80); err != nil {
		return err
	}
	if err := RequireText("operator", plan.Operator, 80); err != nil {
		return err
	}
	if err := ValidatePlanBounds(plan.TargetMin, plan.TargetMax); err != nil {
		return err
	}
	if len(plan.Steps) < 2 {
		return ValidationError{Field: "steps", Message: "must not be empty"}
	}
	last := 0
	for _, step := range SortedSteps(plan.Steps) {
		if step.Number <= last {
			return ValidationError{Field: "steps", Message: "numbers must be unique and positive"}
		}
		if err := RequireText("step_label", step.Label, 80); err != nil {
			return err
		}
		if err := RequireRange("step_target", step.Target, plan.TargetMin, plan.TargetMax); err != nil {
			return err
		}
		last = step.Number
	}
	return nil
}
