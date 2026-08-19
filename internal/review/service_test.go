package review

import (
	"testing"

	"calibration-hub/internal/calibration"
	"calibration-hub/internal/domain"
	"calibration-hub/internal/observation"
	"calibration-hub/internal/store"
)

func TestSubmitRejectsAcceptedDecisionWhenAnyStepExceedsDeviceTolerance(t *testing.T) {
	repository := store.NewMemoryRepository([]domain.DeviceProfile{{ID: "sensor", Name: "sensor", Zone: "lab", Tolerance: 0.25, Maintenance: "daily", Enabled: true}})
	ids := domain.NewIDGenerator()
	plans := calibration.NewService(repository, ids)
	recorder := observation.NewService(repository, plans, ids)
	reviewer := NewService(repository, plans, ids)
	plan, err := plans.Create(calibration.CreatePlanInput{DeviceID: "sensor", Operator: "maya", TargetMin: 10, TargetMax: 20, Steps: []float64{12, 18}})
	if err != nil {
		t.Fatalf("create plan: %v", err)
	}
	if _, err := recorder.Record(plan.ID, observation.RecordInput{Step: 1, Measured: 12.30, CapturedBy: "maya"}); err != nil {
		t.Fatalf("record first: %v", err)
	}
	if _, err := recorder.Record(plan.ID, observation.RecordInput{Step: 2, Measured: 18.00, CapturedBy: "maya"}); err != nil {
		t.Fatalf("record second: %v", err)
	}
	if _, err := reviewer.Submit(plan.ID, SubmitInput{Reviewer: "li", Decision: domain.DecisionAccepted, Note: "within range"}); err == nil {
		t.Fatal("accepted decision must be rejected when one step is outside device tolerance")
	}
}
