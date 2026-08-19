package calibration

import (
	"calibration-hub/internal/domain"
	"testing"
	"time"
)

func TestTimelineKeepsSamplingCompletionForAcceptedPlan(t *testing.T) {
	now := time.Now().UTC()
	plan := domain.CalibrationPlan{ID: "p", Stage: domain.StageAccepted, CreatedAt: now, UpdatedAt: now}
	events := BuildTimeline(plan, nil, nil)
	for _, event := range events {
		if event.Kind == "sampling_completed" {
			return
		}
	}
	t.Fatal("accepted plan timeline should include sampling_completed")
}
