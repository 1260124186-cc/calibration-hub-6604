package report

import (
	"strings"

	"calibration-hub/internal/domain"
)

func FilterByStage(plans []domain.CalibrationPlan, stage string) []domain.CalibrationPlan {
	trimmed := strings.ToLower(strings.TrimSpace(stage))
	if trimmed == "" {
		return plans
	}
	filtered := make([]domain.CalibrationPlan, 0, len(plans))
	for _, plan := range plans {
		if strings.ToLower(string(plan.Stage)) == trimmed {
			filtered = append(filtered, plan)
		}
	}
	return filtered
}

func FilterByDevice(plans []domain.CalibrationPlan, deviceID string) []domain.CalibrationPlan {
	trimmed := strings.TrimSpace(deviceID)
	if trimmed == "" {
		return plans
	}
	filtered := make([]domain.CalibrationPlan, 0, len(plans))
	for _, plan := range plans {
		if plan.DeviceID == trimmed {
			filtered = append(filtered, plan)
		}
	}
	return filtered
}
