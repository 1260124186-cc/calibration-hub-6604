package store

import (
	"sort"
	"sync"

	"calibration-hub/internal/domain"
)

type MemoryRepository struct {
	mu           sync.RWMutex
	plans        map[string]domain.CalibrationPlan
	devices      map[string]domain.DeviceProfile
	observations map[string][]domain.Observation
	reviews      map[string][]domain.Review
}

func NewMemoryRepository(devices []domain.DeviceProfile) *MemoryRepository {
	repository := &MemoryRepository{
		plans:        map[string]domain.CalibrationPlan{},
		devices:      map[string]domain.DeviceProfile{},
		observations: map[string][]domain.Observation{},
		reviews:      map[string][]domain.Review{},
	}
	for _, device := range devices {
		if err := device.Validate(); err != nil {
			panic(err)
		}
		repository.devices[device.ID] = device
	}
	return repository
}

func (repository *MemoryRepository) CreatePlan(plan domain.CalibrationPlan) error {
	repository.mu.Lock()
	defer repository.mu.Unlock()
	if _, exists := repository.plans[plan.ID]; exists {
		return domain.ConflictError{Message: "plan id already exists"}
	}
	repository.plans[plan.ID] = clonePlan(plan)
	return nil
}

func (repository *MemoryRepository) GetPlan(id string) (domain.CalibrationPlan, error) {
	repository.mu.RLock()
	defer repository.mu.RUnlock()
	plan, exists := repository.plans[id]
	if !exists {
		return domain.CalibrationPlan{}, domain.NotFoundError{Resource: "plan", ID: id}
	}
	return clonePlan(plan), nil
}

func (repository *MemoryRepository) UpdatePlan(plan domain.CalibrationPlan) error {
	repository.mu.Lock()
	defer repository.mu.Unlock()
	if _, exists := repository.plans[plan.ID]; !exists {
		return domain.NotFoundError{Resource: "plan", ID: plan.ID}
	}
	repository.plans[plan.ID] = clonePlan(plan)
	return nil
}

func (repository *MemoryRepository) ListPlans() []domain.CalibrationPlan {
	repository.mu.RLock()
	defer repository.mu.RUnlock()
	plans := make([]domain.CalibrationPlan, 0, len(repository.plans))
	for _, plan := range repository.plans {
		plans = append(plans, clonePlan(plan))
	}
	sort.Slice(plans, func(left, right int) bool { return plans[left].CreatedAt.Before(plans[right].CreatedAt) })
	return plans
}

func (repository *MemoryRepository) GetDevice(id string) (domain.DeviceProfile, error) {
	repository.mu.RLock()
	defer repository.mu.RUnlock()
	device, exists := repository.devices[id]
	if !exists {
		return domain.DeviceProfile{}, domain.NotFoundError{Resource: "device", ID: id}
	}
	return device, nil
}

func (repository *MemoryRepository) ListDevices() []domain.DeviceProfile {
	repository.mu.RLock()
	defer repository.mu.RUnlock()
	devices := make([]domain.DeviceProfile, 0, len(repository.devices))
	for _, device := range repository.devices {
		devices = append(devices, device)
	}
	sort.Slice(devices, func(left, right int) bool { return devices[left].ID < devices[right].ID })
	return devices
}
