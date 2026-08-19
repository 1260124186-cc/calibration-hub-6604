package api

import (
	"net/http"
	"strings"

	"calibration-hub/internal/analytics"
	"calibration-hub/internal/domain"
	"calibration-hub/internal/report"
	"calibration-hub/internal/review"
)

func (server *Server) handleSubmitReview(writer http.ResponseWriter, request *http.Request) {
	defer request.Body.Close()
	var input review.SubmitInput
	if err := decodeJSON(request, &input); err != nil {
		server.respondError(writer, err)
		return
	}
	outcome, err := server.reviews.Submit(strings.TrimSpace(request.PathValue("id")), input)
	if err != nil {
		server.respondError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, map[string]any{"review": outcome.Review, "plan_stage": outcome.PlanStage, "max_abs_deviation": outcome.MaxAbsDiff, "violating_steps": outcome.Violations, "decision_text": review.DescribeDecision(outcome.Review.Decision), "is_final": review.IsFinal(outcome.Review.Decision), "requires_sampling": review.RequiresSampling(outcome.Review.Decision)})
}

func (server *Server) handleSummary(writer http.ResponseWriter, request *http.Request) {
	details := []report.PlanDetail{}
	for _, plan := range server.calibrations.List() {
		device, err := server.calibrations.Device(plan.DeviceID)
		if err != nil {
			continue
		}
		observations, err := server.observations.List(plan.ID)
		if err != nil {
			continue
		}
		var planReview *domain.Review
		if value, reviewErr := server.reviews.Get(plan.ID); reviewErr == nil {
			planReview = &value
		}
		details = append(details, report.BuildPlanDetail(plan, device, observations, planReview))
	}
	trends := report.BuildDeviceTrends(details)
	active, hasActive := report.MostActiveDevice(trends)
	recommendations := make([]analytics.Recommendation, 0, len(details))
	for _, detail := range details {
		recommendations = append(recommendations, detail.Recommendation)
	}
	portfolio := analytics.CompilePortfolio(recommendations)
	writeJSON(writer, http.StatusOK, map[string]any{"summary": server.reports.BuildSummary(), "details": report.DetailIndex(details), "trends": trends, "most_active": active, "has_most_active": hasActive, "portfolio": portfolio})
}
