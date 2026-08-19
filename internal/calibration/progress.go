package calibration

import (
	"calibration-hub/internal/domain"
)

type Progress struct {
	PlanID    string           `json:"plan_id"`
	Stage     domain.PlanStage `json:"stage"`
	Required  int              `json:"required_steps"`
	Captured  int              `json:"captured_steps"`
	Missing   []int            `json:"missing_steps"`
	Percent   int              `json:"percent"`
	CanReview bool             `json:"can_review"`
}

func BuildProgress(plan domain.CalibrationPlan, observations []domain.Observation) Progress {
	required := RequiredStepCount(plan)
	captured := 0
	seen := map[int]bool{}
	for _, observation := range observations {
		if !seen[observation.Step] {
			seen[observation.Step] = true
			captured++
		}
	}
	percent := 0
	if required > 0 {
		percent = captured * 100 / required
		if percent > 100 {
			percent = 100
		}
	}
	missing := MissingStepNumbers(plan, observations)
	return Progress{PlanID: plan.ID, Stage: plan.Stage, Required: required, Captured: captured, Missing: missing, Percent: percent, CanReview: plan.Stage.CanReview()}
}

func IsComplete(progress Progress) bool {
	return progress.Required > 0 && progress.Captured >= progress.Required && len(progress.Missing) == 0
}

func HumanProgress(progress Progress) string {
	if IsComplete(progress) {
		return "all required observations are captured"
	}
	return "additional observations are required before review"
}
