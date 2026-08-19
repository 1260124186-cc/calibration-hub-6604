package review

import (
	"testing"

	"calibration-hub/internal/calibration"
	"calibration-hub/internal/domain"
	"calibration-hub/internal/observation"
	"calibration-hub/internal/store"
)

func TestAcceptedReviewRejectsNegativeOutOfToleranceReadings(t *testing.T) {
	repository := store.NewMemoryRepository(calibration.DefaultDevices())
	identifiers := domain.NewIDGenerator()
	plans := calibration.NewService(repository, identifiers)
	observations := observation.NewService(repository, plans, identifiers)
	reviews := NewService(repository, plans, identifiers)

	plan, err := plans.Create(calibration.CreatePlanInput{DeviceID: "sensor-alpha", Operator: "lina", TargetMin: 10, TargetMax: 20, Steps: []float64{12, 18}})
	if err != nil {
		t.Fatalf("create plan: %v", err)
	}
	for _, input := range []observation.RecordInput{{Step: 1, Measured: 11.45, CapturedBy: "lina"}, {Step: 2, Measured: 17.65, CapturedBy: "lina"}} {
		if _, err := observations.Record(plan.ID, input); err != nil {
			t.Fatalf("record observation: %v", err)
		}
	}
	if _, err := reviews.Submit(plan.ID, SubmitInput{Reviewer: "hao", Decision: domain.DecisionAccepted, Note: "check negative deviations"}); err == nil {
		t.Fatal("accepted review succeeded for negative deviations beyond tolerance")
	}
}
