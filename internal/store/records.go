package store

import (
	"sort"

	"calibration-hub/internal/domain"
)

// currentCycle 读取计划当前采样周期，未持久化的计划默认周期为 1
func (repository *MemoryRepository) currentCycle(planID string) int {
	if plan, exists := repository.plans[planID]; exists && plan.Cycle > 0 {
		return plan.Cycle
	}
	return 1
}

func (repository *MemoryRepository) SaveObservation(observation domain.Observation) error {
	repository.mu.Lock()
	defer repository.mu.Unlock()
	if _, exists := repository.plans[observation.PlanID]; !exists {
		return domain.NotFoundError{Resource: "plan", ID: observation.PlanID}
	}
	existing := repository.observations[observation.PlanID]
	for _, saved := range existing {
		// 同一采样周期内同一步骤视为重复记录；跨周期允许重新录入
		if saved.Cycle == observation.Cycle && saved.Step == observation.Step {
			return domain.ConflictError{Message: "an observation already exists for this step"}
		}
	}
	repository.observations[observation.PlanID] = append(existing, observation)
	return nil
}

func (repository *MemoryRepository) ListObservations(planID string) []domain.Observation {
	repository.mu.RLock()
	defer repository.mu.RUnlock()
	cycle := repository.currentCycle(planID)
	current := make([]domain.Observation, 0)
	for _, observation := range repository.observations[planID] {
		if observation.Cycle == cycle {
			current = append(current, observation)
		}
	}
	sort.Slice(current, func(left, right int) bool { return current[left].Step < current[right].Step })
	return current
}

func (repository *MemoryRepository) SaveReview(review domain.Review) error {
	repository.mu.Lock()
	defer repository.mu.Unlock()
	if _, exists := repository.plans[review.PlanID]; !exists {
		return domain.NotFoundError{Resource: "plan", ID: review.PlanID}
	}
	for _, saved := range repository.reviews[review.PlanID] {
		// 同一采样周期内已存在复核则拒绝；复采样开启新周期后允许再次提交
		if saved.Cycle == review.Cycle {
			return domain.ConflictError{Message: "a review already exists for this sampling cycle"}
		}
	}
	repository.reviews[review.PlanID] = append(repository.reviews[review.PlanID], review)
	return nil
}

func (repository *MemoryRepository) GetReview(planID string) (domain.Review, error) {
	repository.mu.RLock()
	defer repository.mu.RUnlock()
	records, exists := repository.reviews[planID]
	if !exists || len(records) == 0 {
		return domain.Review{}, domain.NotFoundError{Resource: "review", ID: planID}
	}
	// 返回当前采样周期的复核；若当前周期尚未复核则回退到最近一次历史复核
	cycle := repository.currentCycle(planID)
	for index := len(records) - 1; index >= 0; index-- {
		if records[index].Cycle == cycle {
			return records[index], nil
		}
	}
	return records[len(records)-1], nil
}

func clonePlan(plan domain.CalibrationPlan) domain.CalibrationPlan {
	plan.Steps = append([]domain.PlanStep(nil), plan.Steps...)
	return plan
}
