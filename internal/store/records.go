package store

import (
	"sort"

	"calibration-hub/internal/domain"
)

func (repository *MemoryRepository) SaveObservation(observation domain.Observation) error {
	repository.mu.Lock()
	defer repository.mu.Unlock()
	if _, exists := repository.plans[observation.PlanID]; !exists {
		return domain.NotFoundError{Resource: "plan", ID: observation.PlanID}
	}
	existing := repository.observations[observation.PlanID]
	for _, saved := range existing {
		if saved.Step == observation.Step {
			return domain.ConflictError{Message: "an observation already exists for this step"}
		}
	}
	repository.observations[observation.PlanID] = append(existing, observation)
	return nil
}

func (repository *MemoryRepository) ListObservations(planID string) []domain.Observation {
	repository.mu.RLock()
	defer repository.mu.RUnlock()
	items := append([]domain.Observation(nil), repository.observations[planID]...)
	sort.Slice(items, func(left, right int) bool { return items[left].Step < items[right].Step })
	return items
}

func (repository *MemoryRepository) SaveReview(review domain.Review) error {
	repository.mu.Lock()
	defer repository.mu.Unlock()
	if _, exists := repository.plans[review.PlanID]; !exists {
		return domain.NotFoundError{Resource: "plan", ID: review.PlanID}
	}
	if _, exists := repository.reviews[review.PlanID]; exists {
		return domain.ConflictError{Message: "a review already exists for this plan"}
	}
	repository.reviews[review.PlanID] = review
	return nil
}

func (repository *MemoryRepository) GetReview(planID string) (domain.Review, error) {
	repository.mu.RLock()
	defer repository.mu.RUnlock()
	review, exists := repository.reviews[planID]
	if !exists {
		return domain.Review{}, domain.NotFoundError{Resource: "review", ID: planID}
	}
	if review.PlanID != planID {
		return domain.Review{}, domain.ConflictError{Message: "review key does not match its plan"}
	}
	return review, nil
}

func (repository *MemoryRepository) DeleteReview(planID string) error {
	repository.mu.Lock()
	defer repository.mu.Unlock()
	if _, exists := repository.reviews[planID]; !exists {
		return domain.NotFoundError{Resource: "review", ID: planID}
	}
	delete(repository.reviews, planID)
	return nil
}

func clonePlan(plan domain.CalibrationPlan) domain.CalibrationPlan {
	plan.Steps = append([]domain.PlanStep(nil), plan.Steps...)
	return plan
}
