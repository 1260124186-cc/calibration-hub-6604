package report

import (
	"sort"

	"calibration-hub/internal/domain"
	"calibration-hub/internal/store"
)

type StageCount struct {
	Stage domain.PlanStage `json:"stage"`
	Count int              `json:"count"`
}

type ZoneSummary struct {
	Zone        string       `json:"zone"`
	PlanCount   int          `json:"plan_count"`
	StageCounts []StageCount `json:"stage_counts"`
}

type Summary struct {
	Zones      []ZoneSummary `json:"zones"`
	TotalPlans int           `json:"total_plans"`
}

type Service struct {
	repository store.Repository
}

func NewService(repository store.Repository) *Service {
	return &Service{repository: repository}
}

func (service *Service) BuildSummary() Summary {
	byZone := map[string]map[domain.PlanStage]int{}
	counts := map[string]int{}
	for _, plan := range service.repository.ListPlans() {
		device, err := service.repository.GetDevice(plan.DeviceID)
		if err != nil {
			continue
		}
		if byZone[device.Zone] == nil {
			byZone[device.Zone] = map[domain.PlanStage]int{}
		}
		byZone[device.Zone][plan.Stage]++
		counts[device.Zone]++
	}
	zones := make([]ZoneSummary, 0, len(byZone))
	for zone, stageMap := range byZone {
		stages := make([]StageCount, 0, len(stageMap))
		for stage, count := range stageMap {
			stages = append(stages, StageCount{Stage: stage, Count: count})
		}
		sort.Slice(stages, func(left, right int) bool { return stages[left].Stage < stages[right].Stage })
		zones = append(zones, ZoneSummary{Zone: zone, PlanCount: counts[zone], StageCounts: stages})
	}
	sort.Slice(zones, func(left, right int) bool { return zones[left].Zone < zones[right].Zone })
	total := 0
	for _, zone := range zones {
		total += zone.PlanCount
	}
	return Summary{Zones: zones, TotalPlans: total}
}

func normalizeStage(stage domain.PlanStage) domain.PlanStage { return domain.ParseStage(string(stage)) }
