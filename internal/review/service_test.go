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

// TestSubmitRejectsAcceptedDecisionWhenDeviationExceedsToleranceButStaysWithinDouble
// 锁定历史缺陷：偏差落在设备容差与两倍容差之间时，旧逻辑误用容差倍数导致 accepted 被放行。
func TestSubmitRejectsAcceptedDecisionWhenDeviationExceedsToleranceButStaysWithinDouble(t *testing.T) {
	device := domain.DeviceProfile{ID: "sensor", Name: "sensor", Zone: "lab", Tolerance: 0.25, Maintenance: "daily", Enabled: true}
	repository := store.NewMemoryRepository([]domain.DeviceProfile{device})
	ids := domain.NewIDGenerator()
	plans := calibration.NewService(repository, ids)
	recorder := observation.NewService(repository, plans, ids)
	reviewer := NewService(repository, plans, ids)
	plan, err := plans.Create(calibration.CreatePlanInput{DeviceID: "sensor", Operator: "maya", TargetMin: 10, TargetMax: 20, Steps: []float64{12, 18}})
	if err != nil {
		t.Fatalf("create plan: %v", err)
	}
	// 偏差 0.40：超出容差 0.25，但小于旧错误逻辑的两倍容差 0.50。
	if _, err := recorder.Record(plan.ID, observation.RecordInput{Step: 1, Measured: 12.40, CapturedBy: "maya"}); err != nil {
		t.Fatalf("record first: %v", err)
	}
	if _, err := recorder.Record(plan.ID, observation.RecordInput{Step: 2, Measured: 18.00, CapturedBy: "maya"}); err != nil {
		t.Fatalf("record second: %v", err)
	}
	outcome, err := reviewer.Submit(plan.ID, SubmitInput{Reviewer: "li", Decision: domain.DecisionAccepted, Note: "within range"})
	if err == nil {
		t.Fatalf("accepted decision must be rejected when deviation exceeds device tolerance, got outcome %+v", outcome)
	}
	// 同一观测应允许退回补采，且汇总出超差步骤与最大偏差。
	resample, err := reviewer.Submit(plan.ID, SubmitInput{Reviewer: "li", Decision: domain.DecisionNeedsResample, Note: "out of tolerance"})
	if err != nil {
		t.Fatalf("needs_resample must be allowed when a step is out of tolerance: %v", err)
	}
	if len(resample.Violations) != 1 || resample.Violations[0] != 1 {
		t.Fatalf("violating steps must report step 1, got %v", resample.Violations)
	}
	if resample.MaxAbsDiff != 0.40 {
		t.Fatalf("max absolute deviation must be 0.40, got %v", resample.MaxAbsDiff)
	}
}
