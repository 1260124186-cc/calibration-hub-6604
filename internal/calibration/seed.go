package calibration

import (
	"time"

	"calibration-hub/internal/domain"
	"calibration-hub/internal/store"
)

func DefaultDevices() []domain.DeviceProfile {
	return []domain.DeviceProfile{
		{ID: "sensor-alpha", Name: "alpha optical sensor", Zone: "wet-lab", Tolerance: 0.25, Maintenance: "Tuesday 09:00", Enabled: true},
		{ID: "sensor-beta", Name: "beta thermal probe", Zone: "thermal-lab", Tolerance: 0.40, Maintenance: "Thursday 14:00", Enabled: true},
		{ID: "sensor-gamma", Name: "gamma pressure cell", Zone: "field-lab", Tolerance: 0.15, Maintenance: "Friday 11:00", Enabled: true},
	}
}

func SeedSamplingPlan(repository store.Repository) error {
	now := time.Now().UTC()
	plan := domain.CalibrationPlan{
		ID: "demo-sampling", DeviceID: "sensor-alpha", Operator: "seed-operator",
		TargetMin: 10, TargetMax: 20, Stage: domain.StageSampling,
		Steps:     []domain.PlanStep{{Number: 1, Target: 12, Label: "point-1", Required: true}, {Number: 2, Target: 18, Label: "point-2", Required: true}},
		CreatedAt: now, UpdatedAt: now, Revision: 1,
	}
	return repository.CreatePlan(plan)
}
