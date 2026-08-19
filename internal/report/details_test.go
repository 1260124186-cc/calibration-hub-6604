package report

import (
	"calibration-hub/internal/calibration"
	"calibration-hub/internal/domain"
	"calibration-hub/internal/observation"
	"testing"
)

func TestAcceptedOutlierStillNeedsAttention(t *testing.T) {
	detail := PlanDetail{Plan: domain.CalibrationPlan{Stage: domain.StageAccepted}, Device: domain.DeviceProfile{Tolerance: 0.25}, Progress: calibration.Progress{Percent: 100}, Quality: observation.QualitySummary{MaxDeviation: 0.8}}
	if !NeedsAttention(detail) {
		t.Fatal("accepted plan with an outlier should need attention")
	}
}
