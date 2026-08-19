package calibration

import (
	"fmt"
	"strings"
	"time"

	"calibration-hub/internal/domain"
	"calibration-hub/internal/store"
)

type Service struct {
	repository store.Repository
	ids        *domain.IDGenerator
	now        func() time.Time
}

func NewService(repository store.Repository, ids *domain.IDGenerator) *Service {
	return &Service{repository: repository, ids: ids, now: time.Now}
}

func (service *Service) Create(input CreatePlanInput) (domain.CalibrationPlan, error) {
	input.DeviceID = strings.TrimSpace(input.DeviceID)
	input.Operator = strings.TrimSpace(input.Operator)
	if err := domain.RequireText("device_id", input.DeviceID, 80); err != nil {
		return domain.CalibrationPlan{}, err
	}
	if err := domain.RequireText("operator", input.Operator, 80); err != nil {
		return domain.CalibrationPlan{}, err
	}
	if err := domain.ValidatePlanBounds(input.TargetMin, input.TargetMax); err != nil {
		return domain.CalibrationPlan{}, err
	}
	if err := domain.ValidateStepTargets(input.Steps, input.TargetMin, input.TargetMax); err != nil {
		return domain.CalibrationPlan{}, err
	}
	device, err := service.repository.GetDevice(input.DeviceID)
	if err != nil {
		return domain.CalibrationPlan{}, err
	}
	if !device.Enabled {
		return domain.CalibrationPlan{}, domain.RuleError{Message: "device is not available for calibration"}
	}
	steps := make([]domain.PlanStep, 0, len(input.Steps))
	for index, target := range input.Steps {
		step := domain.NewPlanStep(index+1, target)
		step.Label = fmt.Sprintf("point-%d", index+1)
		steps = append(steps, step)
	}
	now := service.now().UTC()
	plan := domain.CalibrationPlan{
		ID: service.ids.Next("plan"), DeviceID: device.ID, Operator: input.Operator,
		TargetMin: input.TargetMin, TargetMax: input.TargetMax, Stage: domain.StageSampling,
		Steps: steps, CreatedAt: now, UpdatedAt: now, Revision: 1,
	}
	if err := domain.ValidatePlanShape(plan); err != nil {
		return domain.CalibrationPlan{}, err
	}
	if err := service.repository.CreatePlan(plan); err != nil {
		return domain.CalibrationPlan{}, err
	}
	return plan, nil
}

func (service *Service) Get(id string) (domain.CalibrationPlan, error) {
	return service.repository.GetPlan(strings.TrimSpace(id))
}

func (service *Service) List() []domain.CalibrationPlan {
	return service.repository.ListPlans()
}

func (service *Service) Device(id string) (domain.DeviceProfile, error) {
	return service.repository.GetDevice(strings.TrimSpace(id))
}

func (service *Service) Devices() []domain.DeviceProfile {
	return service.repository.ListDevices()
}

func (service *Service) MarkReadyForReview(plan domain.CalibrationPlan) (domain.CalibrationPlan, error) {
	if plan.Stage != domain.StageSampling {
		return domain.CalibrationPlan{}, domain.RuleError{Message: "only sampling plans can become ready for review"}
	}
	plan.Stage = domain.StageReadyForReview
	plan.UpdatedAt = service.now().UTC()
	plan.Revision++
	if err := service.repository.UpdatePlan(plan); err != nil {
		return domain.CalibrationPlan{}, err
	}
	return plan, nil
}

func (service *Service) MoveAfterReview(plan domain.CalibrationPlan, decision domain.ReviewDecision) (domain.CalibrationPlan, error) {
	if !plan.Stage.CanReview() {
		return domain.CalibrationPlan{}, domain.RuleError{Message: "plan is not ready for review"}
	}
	plan.Stage = decision.NextStage()
	plan.UpdatedAt = service.now().UTC()
	plan.Revision++
	if err := service.repository.UpdatePlan(plan); err != nil {
		return domain.CalibrationPlan{}, err
	}
	return plan, nil
}

func (service *Service) RestartSampling(plan domain.CalibrationPlan) (domain.CalibrationPlan, error) {
	if !plan.Stage.CanReview() {
		return domain.CalibrationPlan{}, domain.RuleError{Message: "plan is not ready for review"}
	}
	if err := service.repository.ClearObservations(plan.ID); err != nil {
		return domain.CalibrationPlan{}, err
	}
	plan.Stage = domain.StageSampling
	plan.UpdatedAt = service.now().UTC()
	plan.Revision++
	if err := service.repository.UpdatePlan(plan); err != nil {
		return domain.CalibrationPlan{}, err
	}
	return plan, nil
}
