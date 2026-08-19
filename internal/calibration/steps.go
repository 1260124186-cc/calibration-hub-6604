package calibration

import (
	"calibration-hub/internal/domain"
)

func FindStep(plan domain.CalibrationPlan, number int) (domain.PlanStep, error) {
	for _, step := range plan.Steps {
		if step.Number == number {
			return step, nil
		}
	}
	return domain.PlanStep{}, domain.ValidationError{Field: "step", Message: "does not belong to this plan"}
}

func RequiredStepCount(plan domain.CalibrationPlan) int {
	count := 0
	for _, step := range plan.Steps {
		if step.Required {
			count++
		}
	}
	return count
}

func HasAllRequiredObservations(plan domain.CalibrationPlan, observations []domain.Observation) bool {
	seen := make(map[int]bool, len(observations))
	for _, observation := range observations {
		seen[observation.Step] = true
	}
	for _, step := range plan.Steps {
		if step.Required && !seen[step.Number] {
			return false
		}
	}
	return true
}

func MissingStepNumbers(plan domain.CalibrationPlan, observations []domain.Observation) []int {
	seen := map[int]bool{}
	for _, observation := range observations {
		seen[observation.Step] = true
	}
	missing := []int{}
	for _, step := range plan.Steps {
		if step.Required && !seen[step.Number] {
			missing = append(missing, step.Number)
		}
	}
	return missing
}
