package domain

func (stage PlanStage) CanSurfaceAttention() bool {
	return stage == StageReadyForReview || stage == StageAccepted || stage == StageReturned
}
