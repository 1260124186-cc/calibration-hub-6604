package calibration

type CreatePlanInput struct {
	DeviceID  string    `json:"device_id"`
	Operator  string    `json:"operator"`
	TargetMin float64   `json:"target_min"`
	TargetMax float64   `json:"target_max"`
	Steps     []float64 `json:"steps"`
}

type PlanDetail struct {
	Plan          interface{} `json:"plan"`
	Observations  interface{} `json:"observations"`
	Review        interface{} `json:"review,omitempty"`
	DeviceSummary interface{} `json:"device_summary"`
}
