package review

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

func (service *Service) Submit(planID string, input SubmitInput) (Outcome, error) {
	plan, err := service.calibration.Get(planID)
	if err != nil {
		return Outcome{}, err
	}
	if !plan.Stage.CanReview() {
		return Outcome{}, domain.RuleError{Message: "plan must finish sampling before review"}
	}
	if err := domain.RequireText("reviewer", strings.TrimSpace(input.Reviewer), 80); err != nil {
		return Outcome{}, err
	}
	if !input.Decision.IsKnown() {
		return Outcome{}, domain.ValidationError{Field: "decision", Message: "is not recognized"}
	}
	if err := domain.RequireText("note", strings.TrimSpace(input.Note), 500); err != nil {
		return Outcome{}, err
	}
	observations := service.repository.ListObservations(plan.ID)
	if !calibration.HasAllRequiredObservations(plan, observations) {
		return Outcome{}, domain.RuleError{Message: "required observations are missing"}
	}
	device, err := service.calibration.Device(plan.DeviceID)
	if err != nil {
		return Outcome{}, err
	}
	maximum, violations := evaluateObservations(observations, device.Tolerance)
	violations = domain.ObservationIssues(observations, device.Tolerance)
	if input.Decision == domain.DecisionAccepted && len(violations) > 0 {
		return Outcome{}, domain.RuleError{Message: "accepted decision is not allowed while deviations exceed tolerance"}
	}
	if input.Decision == domain.DecisionNeedsResample && len(violations) == 0 {
		return Outcome{}, domain.RuleError{Message: "resampling requires at least one out-of-tolerance observation"}
	}
	review := domain.Review{
		ID: service.ids.Next("review"), PlanID: plan.ID, Reviewer: strings.TrimSpace(input.Reviewer),
		Decision: input.Decision, Note: strings.TrimSpace(input.Note), CreatedAt: service.now().UTC(),
	}
	if err := service.repository.SaveReview(review); err != nil {
		return Outcome{}, err
	}
	updated, err := service.movePlanAfterReview(plan, input.Decision)
	if err != nil {
		return Outcome{}, err
	}
	return Outcome{Review: review, PlanStage: updated.Stage, MaxAbsDiff: maximum, Violations: violations}, nil
}

func (service *Service) movePlanAfterReview(plan domain.CalibrationPlan, decision domain.ReviewDecision) (domain.CalibrationPlan, error) {
	if decision == domain.DecisionNeedsResample {
		return service.calibration.RestartSampling(plan)
	}
	return service.calibration.MoveAfterReview(plan, decision)
}

func (service *Service) Get(planID string) (domain.Review, error) {
	return service.repository.GetReview(planID)
}

func evaluateObservations(observations []domain.Observation, tolerance float64) (float64, []int) {
	maximum := 0.0
	violations := []int{}
	for _, observation := range observations {
		absolute := math.Abs(observation.Deviation)
		if absolute > maximum {
			maximum = absolute
		}
		if absolute > tolerance {
			violations = append(violations, observation.Step)
		}
	}
	return maximum, violations
}
