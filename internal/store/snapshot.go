package store

import (
	"sort"

	"calibration-hub/internal/domain"
)

type Snapshot struct {
	Plans        []domain.CalibrationPlan        `json:"plans"`
	Devices      []domain.DeviceProfile          `json:"devices"`
	Observations map[string][]domain.Observation `json:"observations"`
	Reviews      map[string]domain.Review        `json:"reviews"`
}

func (repository *MemoryRepository) Snapshot() Snapshot {
	// 快照与采样写入并发执行：加读锁，保证遍历期间 map/slice 不被写者原地修改
	repository.mu.RLock()
	defer repository.mu.RUnlock()
	snapshot := Snapshot{
		Plans:        make([]domain.CalibrationPlan, 0, len(repository.plans)),
		Devices:      make([]domain.DeviceProfile, 0, len(repository.devices)),
		Observations: make(map[string][]domain.Observation, len(repository.observations)),
		Reviews:      make(map[string]domain.Review, len(repository.reviews)),
	}
	for _, plan := range repository.plans {
		snapshot.Plans = append(snapshot.Plans, clonePlan(plan))
	}
	for _, device := range repository.devices {
		snapshot.Devices = append(snapshot.Devices, device)
	}
	for planID, observations := range repository.observations {
		snapshot.Observations[planID] = append([]domain.Observation(nil), observations...)
	}
	for planID, review := range repository.reviews {
		snapshot.Reviews[planID] = review
	}
	sort.Slice(snapshot.Plans, func(left, right int) bool { return snapshot.Plans[left].ID < snapshot.Plans[right].ID })
	sort.Slice(snapshot.Devices, func(left, right int) bool { return snapshot.Devices[left].ID < snapshot.Devices[right].ID })
	for planID, observations := range snapshot.Observations {
		sort.Slice(observations, func(left, right int) bool { return observations[left].Step < observations[right].Step })
		snapshot.Observations[planID] = observations
	}
	return snapshot
}
