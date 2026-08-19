package report

import (
	"time"

	"calibration-hub/internal/analytics"
	"calibration-hub/internal/calibration"
	"calibration-hub/internal/domain"
	"calibration-hub/internal/observation"
)

type PlanDetail struct {
	Plan               domain.CalibrationPlan       `json:"plan"`
	Device             domain.DeviceProfile         `json:"device"`
	Progress           calibration.Progress         `json:"progress"`
	Quality            observation.QualitySummary   `json:"quality"`
	Series             []observation.StepSeries     `json:"series"`
	Review             *domain.Review               `json:"review,omitempty"`
	StepLabels         []string                     `json:"step_labels"`
	AgeSeconds         int64                        `json:"age_seconds"`
	ProgressText       string                       `json:"progress_text"`
	LargestStep        int                          `json:"largest_deviation_step"`
	MeasurementsStable bool                         `json:"measurements_stable"`
	CapturedCount      int                          `json:"captured_count"`
	Timeline           []calibration.TimelineEvent  `json:"timeline"`
	TimelineKinds      []string                     `json:"timeline_kinds"`
	Insight            analytics.ObservationInsight `json:"insight"`
	Recommendation     analytics.Recommendation     `json:"recommendation"`
	Advice             string                       `json:"advice"`
	Risk               analytics.RiskAssessment     `json:"risk"`
	RiskSummary        string                       `json:"risk_summary"`
}

func BuildPlanDetail(plan domain.CalibrationPlan, device domain.DeviceProfile, observations []domain.Observation, review *domain.Review) PlanDetail {
	detail := PlanDetail{
		Plan:       plan,
		Device:     device,
		Progress:   calibration.BuildProgress(plan, observations),
		Quality:    observation.Summarize(observations, device.Tolerance),
		Series:     observation.BuildSeries(plan, observations),
		Review:     review,
		StepLabels: plan.StepLabels(),
		AgeSeconds: int64(plan.AgeAt(time.Now().UTC()).Seconds()),
	}
	detail.ProgressText = calibration.HumanProgress(detail.Progress)
	if largest, found := observation.LargestDeviation(observations); found {
		detail.LargestStep = largest.Step
	}
	detail.MeasurementsStable = observation.StableMeasurements(observations, device.Tolerance*8)
	detail.CapturedCount = observation.CapturedStepCount(detail.Series)
	detail.Timeline = calibration.BuildTimeline(plan, observations, review)
	detail.TimelineKinds = calibration.TimelineKinds(detail.Timeline)
	detail.Insight = analytics.Analyze(plan, device, observations)
	detail.Recommendation = analytics.Recommend(plan, detail.Insight)
	detail.Advice = analytics.Explain(detail.Recommendation)
	detail.Risk = analytics.AssessRisk(detail.Insight, detail.Recommendation)
	detail.RiskSummary = detail.Risk.Summary()
	return detail
}

func NeedsAttention(detail PlanDetail) bool {
	if detail.Plan.Stage == domain.StageReturned {
		return true
	}
	if detail.Plan.Stage == domain.StageReadyForReview && detail.Quality.MaxDeviation > detail.Device.Tolerance {
		return true
	}
	return detail.Progress.Percent < 100
}

func AttentionReason(detail PlanDetail) string {
	if detail.Plan.Stage == domain.StageReturned {
		return "quality review returned this calibration plan"
	}
	if detail.Plan.Stage == domain.StageReadyForReview && detail.Quality.MaxDeviation > detail.Device.Tolerance {
		return "at least one captured value exceeds the device tolerance"
	}
	if detail.Progress.Percent < 100 {
		return "required sampling steps are still missing"
	}
	return "plan is progressing normally"
}

func DetailIndex(details []PlanDetail) map[string]PlanDetail {
	index := make(map[string]PlanDetail, len(details))
	for _, detail := range details {
		index[detail.Plan.ID] = detail
	}
	return index
}
