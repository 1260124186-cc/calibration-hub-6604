package api

import (
	"net/http"
	"strings"

	"calibration-hub/internal/calibration"
	"calibration-hub/internal/domain"
	"calibration-hub/internal/report"
)

func (server *Server) handleCreatePlan(writer http.ResponseWriter, request *http.Request) {
	defer request.Body.Close()
	var input calibration.CreatePlanInput
	if err := decodeJSON(request, &input); err != nil {
		server.respondError(writer, err)
		return
	}
	plan, err := server.calibrations.Create(input)
	if err != nil {
		server.respondError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, map[string]any{"plan": plan, "stage": plan.Stage})
}

func (server *Server) handleGetPlan(writer http.ResponseWriter, request *http.Request) {
	planID := strings.TrimSpace(request.PathValue("id"))
	plan, err := server.calibrations.Get(planID)
	if err != nil {
		server.respondError(writer, err)
		return
	}
	observations, err := server.observations.List(planID)
	if err != nil {
		server.respondError(writer, err)
		return
	}
	device, err := server.calibrations.Device(plan.DeviceID)
	if err != nil {
		server.respondError(writer, err)
		return
	}
	var planReview *domain.Review
	if review, reviewErr := server.reviews.Get(planID); reviewErr == nil {
		planReview = &review
	}
	detail := report.BuildPlanDetail(plan, device, observations, planReview)
	writeJSON(writer, http.StatusOK, map[string]any{"detail": detail, "needs_attention": report.NeedsAttention(detail), "attention_reason": report.AttentionReason(detail), "terminal": plan.Stage.IsTerminal(), "stage_name": plan.Stage.DisplayName(), "owned_by_operator": plan.IsOwnedBy(plan.Operator)})
}
