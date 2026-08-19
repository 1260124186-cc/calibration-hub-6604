package review

import (
	"errors"
	"testing"

	"calibration-hub/internal/calibration"
	"calibration-hub/internal/domain"
	"calibration-hub/internal/store"
)

type failUpdateRepository struct {
	*store.MemoryRepository
	fail bool
}

func (repository *failUpdateRepository) UpdatePlan(plan domain.CalibrationPlan) error {
	if repository.fail {
		repository.fail = false
		return errors.New("simulated plan update failure")
	}
	return repository.MemoryRepository.UpdatePlan(plan)
}

func TestSubmitDoesNotLeaveReviewWhenPlanTransitionFails(t *testing.T) {
	repository := &failUpdateRepository{MemoryRepository: store.NewMemoryRepository(calibration.DefaultDevices())}
	ids := domain.NewIDGenerator()
	plans := calibration.NewService(repository, ids)
	service := NewService(repository, plans, ids)
	plan, err := plans.Create(calibration.CreatePlanInput{DeviceID: "sensor-alpha", Operator: "operator", TargetMin: 10, TargetMax: 20, Steps: []float64{12, 18}})
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range []domain.Observation{{PlanID: plan.ID, Step: 1, Target: 12, Measured: 12, Deviation: 0, CapturedBy: "op"}, {PlanID: plan.ID, Step: 2, Target: 18, Measured: 18, Deviation: 0, CapturedBy: "op"}} {
		if err := repository.SaveObservation(item); err != nil {
			t.Fatal(err)
		}
	}
	plan.Stage = domain.StageReadyForReview
	if err := repository.MemoryRepository.UpdatePlan(plan); err != nil {
		t.Fatal(err)
	}
	repository.fail = true
	if _, err := service.Submit(plan.ID, SubmitInput{Reviewer: "qa", Decision: domain.DecisionAccepted, Note: "ok"}); err == nil {
		t.Fatal("expected transition failure")
	}
	if _, err := service.Get(plan.ID); err == nil {
		t.Fatal("review should not remain after failed transition")
	}
}
