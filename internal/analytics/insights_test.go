package analytics

import (
	"testing"
	"calibration-hub/internal/domain"
)

func TestAnalyzeCountsNegativeOutlierAsOutsideTolerance(t *testing.T) {
	plan := domain.CalibrationPlan{ID: "p", DeviceID: "sensor-alpha", Stage: domain.StageReadyForReview, Steps: []domain.PlanStep{{Number: 1, Target: 12, Required: true}}}
	device := domain.DeviceProfile{ID: "sensor-alpha", Tolerance: 0.25}
	insight := Analyze(plan, device, []domain.Observation{{PlanID: "p", Step: 1, Target: 12, Measured: 11, Deviation: -1}})
	if insight.OutsideTolerance != 1 { t.Fatalf("outside tolerance = %d, want 1", insight.OutsideTolerance) }
}
