package observation

type RecordInput struct {
	Step       int     `json:"step"`
	Measured   float64 `json:"measured"`
	CapturedBy string  `json:"captured_by"`
}

type Result struct {
	ObservationID  string  `json:"observation_id"`
	PlanID         string  `json:"plan_id"`
	Deviation      float64 `json:"deviation"`
	ReadyForReview bool    `json:"ready_for_review"`
}
