package observation

import (
	"math"
	"strings"
	"time"

	"calibration-hub/internal/calibration"
	"calibration-hub/internal/domain"
	"calibration-hub/internal/store"
)

type Service struct {
	repository  store.Repository
	calibration *calibration.Service
	ids         *domain.IDGenerator
	now         func() time.Time
}

func NewService(repository store.Repository, calibrationService *calibration.Service, ids *domain.IDGenerator) *Service {
	return &Service{repository: repository, calibration: calibrationService, ids: ids, now: time.Now}
}

func (service *Service) Record(planID string, input RecordInput) (Result, error) {
	plan, err := service.calibration.Get(planID)
	if err != nil {
		return Result{}, err
	}
	if !plan.Stage.CanRecord() {
		return Result{}, domain.RuleError{Message: "observations are only accepted while sampling"}
	}
	if err := domain.RequireText("captured_by", strings.TrimSpace(input.CapturedBy), 80); err != nil {
		return Result{}, err
	}
	if !plan.HasStep(input.Step) {
		return Result{}, domain.ValidationError{Field: "step", Message: "does not belong to this plan"}
	}
	step, err := calibration.FindStep(plan, input.Step)
	if err != nil {
		return Result{}, err
	}
	if target, found := plan.StepTarget(input.Step); !found || target != step.Target {
		return Result{}, domain.ConflictError{Message: "plan step target is inconsistent"}
	}
	if err := domain.RequireRange("measured", input.Measured, plan.TargetMin-50, plan.TargetMax+50); err != nil {
		return Result{}, err
	}
	observation := domain.Observation{
		ID: service.ids.Next("observation"), PlanID: plan.ID, Step: step.Number, Cycle: plan.Cycle,
		Measured: input.Measured, Target: step.Target, Deviation: round(input.Measured-step.Target, 4),
		CapturedBy: strings.TrimSpace(input.CapturedBy), CapturedAt: service.now().UTC(),
	}
	if err := observation.ValidateForPlan(plan); err != nil {
		return Result{}, err
	}
	if err := service.repository.SaveObservation(observation); err != nil {
		return Result{}, err
	}
	observations := service.repository.ListObservations(plan.ID)
	ready := calibration.HasAllRequiredObservations(plan, observations)
	if ready {
		if _, err := service.calibration.MarkReadyForReview(plan); err != nil {
			return Result{}, err
		}
	}
	return Result{ObservationID: observation.ID, PlanID: plan.ID, Deviation: observation.Deviation, ReadyForReview: ready}, nil
}

func (service *Service) List(planID string) ([]domain.Observation, error) {
	if _, err := service.calibration.Get(planID); err != nil {
		return nil, err
	}
	return service.repository.ListObservations(planID), nil
}

func round(value float64, digits int) float64 {
	factor := math.Pow10(digits)
	return math.Round(value*factor) / factor
}
