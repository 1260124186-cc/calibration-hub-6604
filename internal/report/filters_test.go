package report

import (
	"calibration-hub/internal/domain"
	"testing"
)

func TestFilterByStageAcceptsCaseInsensitiveStageNames(t *testing.T) {
	plans := []domain.CalibrationPlan{{ID: "p1", Stage: domain.StageReadyForReview}, {ID: "p2", Stage: domain.StageSampling}}
	filtered := FilterByStage(plans, "READY_FOR_REVIEW")
	if len(filtered) != 1 || filtered[0].ID != "p1" {
		t.Fatalf("expected case-insensitive ready_for_review filter, got %#v", filtered)
	}
}
