package api

import (
	"net/http"
	"strings"

	"calibration-hub/internal/observation"
)

func (server *Server) handleRecordObservation(writer http.ResponseWriter, request *http.Request) {
	defer request.Body.Close()
	var input observation.RecordInput
	if err := decodeJSON(request, &input); err != nil {
		server.respondError(writer, err)
		return
	}
	result, err := server.observations.Record(strings.TrimSpace(request.PathValue("id")), input)
	if err != nil {
		server.respondError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, map[string]any{"observation": result, "ready_for_review": result.ReadyForReview})
}
