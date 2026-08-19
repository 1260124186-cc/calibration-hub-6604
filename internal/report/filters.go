package report

import (
	"strings"

	"calibration-hub/internal/domain"
)

func FilterByStage(plans []domain.CalibrationPlan, stage string) []domain.CalibrationPlan {
	trimmed := strings.TrimSpace(stage)
	if trimmed == "" {
		return plans
	}
	filtered := make([]domain.CalibrationPlan, 0, len(plans))
	for _, plan := range plans {
		// 阶段常量以小写存储，调用方传入的大小写不一致需宽容匹配，但不改变阶段语义
		if strings.EqualFold(string(plan.Stage), trimmed) {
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
