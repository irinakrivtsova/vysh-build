package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/irinakrivtsova/vysh-build/internal/fileanalysis/domain"
	"github.com/irinakrivtsova/vysh-build/internal/fileanalysis/service"
	"github.com/irinakrivtsova/vysh-build/internal/httpx"
)

type handler struct {
	service *service.Service
}

func New(analysis *service.Service) http.Handler {
	h := &handler{service: analysis}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /reports", h.analyze)
	mux.HandleFunc("GET /reports/{artifact_id}", h.getReport)
	mux.HandleFunc("GET /reports", h.listReports)
	return mux
}

func (h *handler) analyze(w http.ResponseWriter, r *http.Request) {
	var input struct {
		ArtifactID   string `json:"artifact_id"`
		AssignmentID string `json:"assignment_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "Expected a JSON report request", "")
		return
	}
	report, err := h.service.Analyze(r.Context(), input.ArtifactID, input.AssignmentID)
	if err != nil {
		writeError(w, err, "Could not create report")
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, report)
}

func (h *handler) getReport(w http.ResponseWriter, r *http.Request) {
	report, err := h.service.Get(r.PathValue("artifact_id"))
	if err != nil {
		writeError(w, err, "Could not read report")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, report)
}

func (h *handler) listReports(w http.ResponseWriter, r *http.Request) {
	reports, err := h.service.List(r.URL.Query().Get("assignment_id"))
	if err != nil {
		writeError(w, err, "Could not list reports")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, reports)
}

func writeError(w http.ResponseWriter, err error, fallback string) {
	switch {
	case errors.Is(err, service.ErrInvalidArtifactID), errors.Is(err, service.ErrMissingAssignmentID):
		httpx.WriteError(w, http.StatusBadRequest, err.Error(), "")
	case errors.Is(err, domain.ErrReportNotFound):
		httpx.WriteError(w, http.StatusNotFound, "Report not found", "")
	default:
		httpx.WriteFailure(w, err, fallback, "")
	}
}
