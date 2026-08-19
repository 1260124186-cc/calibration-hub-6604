package domain

import "strings"

func (stage PlanStage) CanRecord() bool {
	return stage == StageSampling
}

func ParseStage(value string) PlanStage { return PlanStage(strings.ToLower(strings.TrimSpace(value))) }

func (stage PlanStage) CanReview() bool {
	return stage == StageReadyForReview
}

func (stage PlanStage) IsTerminal() bool {
	return stage == StageAccepted || stage == StageReturned
}

func (stage PlanStage) DisplayName() string {
	switch stage {
	case StageDraft:
		return "草稿"
	case StageSampling:
		return "采样中"
	case StageReadyForReview:
		return "待复核"
	case StageAccepted:
		return "已接受"
	case StageReturned:
		return "已退回"
	default:
		return "未知"
	}
}

func (decision ReviewDecision) IsKnown() bool {
	return decision == DecisionAccepted || decision == DecisionReturned || decision == DecisionNeedsResample
}

func (decision ReviewDecision) NextStage() PlanStage {
	switch decision {
	case DecisionAccepted:
		return StageAccepted
	case DecisionReturned:
		return StageReturned
	case DecisionNeedsResample:
		return StageSampling
	default:
		return StageReadyForReview
	}
}
