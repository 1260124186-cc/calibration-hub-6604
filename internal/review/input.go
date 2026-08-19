package review

import "calibration-hub/internal/domain"

type SubmitInput struct {
	Reviewer string                `json:"reviewer"`
	Decision domain.ReviewDecision `json:"decision"`
	Note     string                `json:"note"`
}

type Outcome struct {
	Review     domain.Review    `json:"review"`
	PlanStage  domain.PlanStage `json:"plan_stage"`
	MaxAbsDiff float64          `json:"max_abs_deviation"`
	Violations []int            `json:"violating_steps"`
}

func validateSubmitInput(input SubmitInput) error {
	if input.Reviewer == "" || input.Note == "" {
		return domain.ValidationError{Field: "review", Message: "reviewer and note are required"}
	}
	return nil
}
