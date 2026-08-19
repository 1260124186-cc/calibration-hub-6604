package review

import (
	"testing"

	"calibration-hub/internal/calibration"
	"calibration-hub/internal/domain"
	"calibration-hub/internal/observation"
	"calibration-hub/internal/store"
)

func TestResampleStartsFreshObservationCycleAndAllowsFinalReview(t *testing.T) {
	repository := store.NewMemoryRepository(calibration.DefaultDevices())
	identifiers := domain.NewIDGenerator()
	plans := calibration.NewService(repository, identifiers)
	observations := observation.NewService(repository, plans, identifiers)
	reviews := NewService(repository, plans, identifiers)

	plan, err := plans.Create(calibration.CreatePlanInput{DeviceID: "sensor-alpha", Operator: "maya", TargetMin: 10, TargetMax: 20, Steps: []float64{12, 18}})
	if err != nil {
		t.Fatalf("create plan: %v", err)
	}
	for _, input := range []observation.RecordInput{{Step: 1, Measured: 12.5, CapturedBy: "maya"}, {Step: 2, Measured: 18, CapturedBy: "maya"}} {
		if _, err := observations.Record(plan.ID, input); err != nil {
			t.Fatalf("record rejected-cycle observation: %v", err)
		}
	}
	if _, err := reviews.Submit(plan.ID, SubmitInput{Reviewer: "qin", Decision: domain.DecisionNeedsResample, Note: "step one exceeds tolerance"}); err != nil {
		t.Fatalf("request resample: %v", err)
	}
	for _, input := range []observation.RecordInput{{Step: 1, Measured: 12, CapturedBy: "maya"}, {Step: 2, Measured: 18, CapturedBy: "maya"}} {
		if _, err := observations.Record(plan.ID, input); err != nil {
			t.Fatalf("record fresh-cycle observation: %v", err)
		}
	}
	result, err := reviews.Submit(plan.ID, SubmitInput{Reviewer: "qin", Decision: domain.DecisionAccepted, Note: "replacement readings are within tolerance"})
	if err != nil {
		t.Fatalf("submit final review: %v", err)
	}
	if result.PlanStage != domain.StageAccepted {
		t.Fatalf("stage = %q, want %q", result.PlanStage, domain.StageAccepted)
	}
}
