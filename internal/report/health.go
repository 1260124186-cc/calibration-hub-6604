package report

import "calibration-hub/internal/store"

const storageName = "memory"

type Health struct {
	Status      string `json:"status"`
	DeviceCount int    `json:"device_count"`
	PlanCount   int    `json:"plan_count"`
	Storage     string `json:"storage"`
}

func BuildHealth(repository store.Repository) Health {
	return Health{
		Status: "ok", DeviceCount: len(repository.ListDevices()), PlanCount: len(repository.ListPlans()), Storage: storageName,
	}
}
