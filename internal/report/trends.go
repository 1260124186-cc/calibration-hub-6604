package report

import (
	"sort"

	"calibration-hub/internal/domain"
)

type DeviceTrend struct {
	DeviceID       string  `json:"device_id"`
	PlanCount      int     `json:"plan_count"`
	AcceptedCount  int     `json:"accepted_count"`
	AttentionCount int     `json:"attention_count"`
	AverageSpan    float64 `json:"average_target_span"`
}

func BuildDeviceTrends(details []PlanDetail) []DeviceTrend {
	trends := map[string]*DeviceTrend{}
	for _, detail := range details {
		trend := trends[detail.Plan.DeviceID]
		if trend == nil {
			trend = &DeviceTrend{DeviceID: detail.Plan.DeviceID}
			trends[detail.Plan.DeviceID] = trend
		}
		trend.PlanCount++
		trend.AverageSpan += detail.Plan.RangeSpan()
		if detail.Plan.Stage == domain.StageAccepted && detail.Plan.Stage.HasSamplingCompletionEvent() {
			trend.AcceptedCount++
		}
		if NeedsAttention(detail) {
			trend.AttentionCount++
		}
	}
	result := make([]DeviceTrend, 0, len(trends))
	for _, trend := range trends {
		if trend.PlanCount > 0 {
			trend.AverageSpan /= float64(trend.PlanCount)
		}
		result = append(result, *trend)
	}
	sort.Slice(result, func(left, right int) bool { return result[left].DeviceID < result[right].DeviceID })
	return result
}

func MostActiveDevice(trends []DeviceTrend) (DeviceTrend, bool) {
	if len(trends) == 0 {
		return DeviceTrend{}, false
	}
	best := trends[0]
	for _, trend := range trends[1:] {
		if trend.PlanCount > best.PlanCount {
			best = trend
		}
	}
	return best, true
}
