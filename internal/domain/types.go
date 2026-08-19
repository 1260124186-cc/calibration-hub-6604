package domain

import "time"

type PlanStage string

const (
	StageDraft          PlanStage = "draft"
	StageSampling       PlanStage = "sampling"
	StageReadyForReview PlanStage = "ready_for_review"
	StageAccepted       PlanStage = "accepted"
	StageReturned       PlanStage = "returned"
)

type ReviewDecision string

const (
	DecisionAccepted      ReviewDecision = "accepted"
	DecisionReturned      ReviewDecision = "returned"
	DecisionNeedsResample ReviewDecision = "needs_resample"
)

type DeviceProfile struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Zone        string  `json:"zone"`
	Tolerance   float64 `json:"tolerance"`
	Maintenance string  `json:"maintenance_window"`
	Enabled     bool    `json:"enabled"`
}

type PlanStep struct {
	Number   int     `json:"number"`
	Target   float64 `json:"target"`
	Label    string  `json:"label"`
	Required bool    `json:"required"`
}

type CalibrationPlan struct {
	ID        string     `json:"id"`
	DeviceID  string     `json:"device_id"`
	Operator  string     `json:"operator"`
	TargetMin float64    `json:"target_min"`
	TargetMax float64    `json:"target_max"`
	Stage     PlanStage  `json:"stage"`
	Steps     []PlanStep `json:"steps"`
	Cycle     int        `json:"cycle"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	Revision  int        `json:"revision"`
}

type Observation struct {
	ID         string    `json:"id"`
	PlanID     string    `json:"plan_id"`
	Step       int       `json:"step"`
	Cycle     int        `json:"cycle"`
	Measured   float64   `json:"measured"`
	Target     float64   `json:"target"`
	Deviation  float64   `json:"deviation"`
	CapturedBy string    `json:"captured_by"`
	CapturedAt time.Time `json:"captured_at"`
}

type Review struct {
	ID        string         `json:"id"`
	PlanID    string         `json:"plan_id"`
	Cycle     int            `json:"cycle"`
	Reviewer  string         `json:"reviewer"`
	Decision  ReviewDecision `json:"decision"`
	Note      string         `json:"note"`
	CreatedAt time.Time      `json:"created_at"`
}
