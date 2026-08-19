package api

import (
	"errors"
	"net/http"

	"calibration-hub/internal/calibration"
	"calibration-hub/internal/domain"
	"calibration-hub/internal/observation"
	"calibration-hub/internal/report"
	"calibration-hub/internal/review"
	"calibration-hub/internal/store"
)

type Server struct {
	repository   store.Repository
	calibrations *calibration.Service
	observations *observation.Service
	reviews      *review.Service
	reports      *report.Service
	mux          *http.ServeMux
}

func NewServer(repository store.Repository, calibrations *calibration.Service, observations *observation.Service, reviews *review.Service, reports *report.Service) *Server {
	server := &Server{repository: repository, calibrations: calibrations, observations: observations, reviews: reviews, reports: reports, mux: http.NewServeMux()}
	server.routes()
	return server
}

func (server *Server) Handler() http.Handler {
	return server.withRecovery(server.withRequestID(server.mux))
}

func (server *Server) routes() {
	server.mux.HandleFunc("GET /healthz", server.handleHealth)
	server.mux.HandleFunc("GET /api/devices", server.handleDevices)
	server.mux.HandleFunc("GET /api/plans", server.handleListPlans)
	server.mux.HandleFunc("POST /api/plans", server.handleCreatePlan)
	server.mux.HandleFunc("GET /api/plans/{id}", server.handleGetPlan)
	server.mux.HandleFunc("POST /api/plans/{id}/observations", server.handleRecordObservation)
	server.mux.HandleFunc("POST /api/plans/{id}/reviews", server.handleSubmitReview)
	server.mux.HandleFunc("GET /api/summary", server.handleSummary)
}

func (server *Server) handleHealth(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, report.BuildHealth(server.repository))
}

func (server *Server) handleDevices(writer http.ResponseWriter, request *http.Request) {
	devices := server.calibrations.Devices()
	zone := request.URL.Query().Get("zone")
	writeJSON(writer, http.StatusOK, map[string]any{"devices": domain.DevicesInZone(devices, zone), "enabled": domain.EnabledDevices(devices), "names": domain.DeviceNames(devices)})
}

func (server *Server) handleListPlans(writer http.ResponseWriter, request *http.Request) {
	plans := server.calibrations.List()
	plans = report.FilterByStage(plans, request.URL.Query().Get("stage"))
	plans = report.FilterByDevice(plans, request.URL.Query().Get("device_id"))
	writeJSON(writer, http.StatusOK, map[string]any{"plans": plans, "count": len(plans)})
}

func (server *Server) respondError(writer http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	var validation domain.ValidationError
	var notFound domain.NotFoundError
	var conflict domain.ConflictError
	var rule domain.RuleError
	if errors.As(err, &validation) || errors.As(err, &notFound) || errors.As(err, &conflict) || errors.As(err, &rule) {
		status = http.StatusBadRequest
	}
	if errors.As(err, &notFound) {
		status = http.StatusNotFound
	}
	if errors.As(err, &conflict) {
		status = http.StatusConflict
	}
	writeJSON(writer, status, map[string]string{"error": err.Error()})
}
