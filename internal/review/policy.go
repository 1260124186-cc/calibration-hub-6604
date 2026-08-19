package review

import "calibration-hub/internal/domain"

func DescribeDecision(decision domain.ReviewDecision) string {
	switch decision {
	case domain.DecisionAccepted:
		return "所有必需观测均在设备容差内，计划被接受"
	case domain.DecisionReturned:
		return "质量负责人退回该计划，需重新创建校准范围"
	case domain.DecisionNeedsResample:
		return "至少一项观测超出容差，需要再次采样"
	default:
		return "未知复核结论"
	}
}

func IsFinal(decision domain.ReviewDecision) bool {
	return decision == domain.DecisionAccepted || decision == domain.DecisionReturned
}

func RequiresSampling(decision domain.ReviewDecision) bool {
	return decision == domain.DecisionNeedsResample
}
