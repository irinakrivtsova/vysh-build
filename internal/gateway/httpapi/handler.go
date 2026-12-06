package httpapi

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/irinakrivtsova/vysh-build/internal/gateway/service"
	"github.com/irinakrivtsova/vysh-build/internal/httpx"
)

// The limit includes the file and all multipart fields, as in File Store.
const maxUploadSize = 10 * 1024 * 1024

type handler struct {
	service *service.Service
}

func New(gateway *service.Service) http.Handler {
	h := &handler{service: gateway}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /submissions", h.submit)
	mux.HandleFunc("GET /submissions/{artifact_id}/report", h.getReport)
	mux.HandleFunc("GET /assignments/{assignment_id}/reports", h.summarize)
	registerDocs(mux)
	registerReportUI(mux)
	return mux
}

func (h *handler) submit(w http.ResponseWriter, r *http.Request) {
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxUploadSize))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			httpx.WriteError(w, http.StatusRequestEntityTooLarge, "Request exceeds 10 MiB", "")
		} else {
			httpx.WriteError(w, http.StatusBadRequest, "Could not read the upload", "")
		}
		return
	}

	// Forward the original multipart body so the boundary, filename and size stay intact.
	r.Body = io.NopCloser(bytes.NewReader(data))
	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "Expected a multipart form with a file", "")
		return
	}
	defer r.MultipartForm.RemoveAll()
	assignmentID := strings.TrimSpace(r.PostFormValue("assignment_id"))
	if assignmentID == "" || strings.TrimSpace(r.PostFormValue("student")) == "" {
		httpx.WriteError(w, http.StatusBadRequest, "Student and assignment ID are required", "")
		return
	}
	if len(r.MultipartForm.File["file"]) == 0 {
		httpx.WriteError(w, http.StatusBadRequest, "File is required", "")
		return
	}

	result, err := h.service.Submit(r.Context(), assignmentID, r.Header.Get("Content-Type"), bytes.NewReader(data))
	if err != nil {
		httpx.WriteFailure(w, err, "Could not complete the submission", result.ArtifactID)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, result)
}

func (h *handler) getReport(w http.ResponseWriter, r *http.Request) {
	report, err := h.service.GetReport(r.Context(), r.PathValue("artifact_id"))
	if err != nil {
		httpx.WriteFailure(w, err, "Could not read report", "")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, report)
}

func (h *handler) summarize(w http.ResponseWriter, r *http.Request) {
	summary, err := h.service.Summarize(r.Context(), r.PathValue("assignment_id"))
	if errors.Is(err, service.ErrMissingAssignmentID) {
		httpx.WriteError(w, http.StatusBadRequest, err.Error(), "")
		return
	}
	if err != nil {
		httpx.WriteFailure(w, err, "Could not read assignment summary", "")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, summary)
}
