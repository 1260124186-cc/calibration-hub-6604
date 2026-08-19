package calibration

import (
	"sort"
	"time"

	"calibration-hub/internal/domain"
)

type TimelineEvent struct {
	At      time.Time `json:"at"`
	Kind    string    `json:"kind"`
	Message string    `json:"message"`
}

func BuildTimeline(plan domain.CalibrationPlan, observations []domain.Observation, review *domain.Review) []TimelineEvent {
	events := []TimelineEvent{{At: plan.CreatedAt, Kind: "plan_created", Message: "calibration plan entered sampling"}}
	for _, observation := range domain.SortObservations(observations) {
		events = append(events, TimelineEvent{At: observation.CapturedAt, Kind: "observation_recorded", Message: observationMessage(observation)})
	}
	if plan.Stage == domain.StageReadyForReview || plan.Stage.IsTerminal() {
		events = append(events, TimelineEvent{At: plan.UpdatedAt, Kind: "sampling_completed", Message: "all required observation steps were captured"})
	}
	if review != nil {
		events = append(events, TimelineEvent{At: review.CreatedAt, Kind: "review_submitted", Message: reviewMessage(*review)})
	}
	sort.SliceStable(events, func(left, right int) bool { return events[left].At.Before(events[right].At) })
	return events
}

func observationMessage(observation domain.Observation) string {
	if observation.Deviation == 0 {
		return "step recorded exactly at the reference value at " + observation.CapturedLabel()
	}
	if observation.Deviation > 0 {
		return "step recorded above the reference value at " + observation.CapturedLabel()
	}
	return "step recorded below the reference value at " + observation.CapturedLabel()
}

func reviewMessage(review domain.Review) string {
	switch review.Decision {
	case domain.DecisionAccepted:
		return "quality review accepted the calibration"
	case domain.DecisionReturned:
		return "quality review returned the calibration"
	case domain.DecisionNeedsResample:
		return "quality review requested additional sampling"
	default:
		return "quality review stored an unrecognized decision"
	}
}

func TimelineKinds(events []TimelineEvent) []string {
	unique := map[string]bool{}
	for _, event := range events {
		unique[event.Kind] = true
	}
	kinds := make([]string, 0, len(unique))
	for kind := range unique {
		kinds = append(kinds, kind)
	}
	sort.Strings(kinds)
	return kinds
}
