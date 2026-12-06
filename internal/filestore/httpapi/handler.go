package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"github.com/irinakrivtsova/vysh-build/internal/filestore/domain"
	"github.com/irinakrivtsova/vysh-build/internal/filestore/service"
)

const maxRequestSize = 10 * 1024 * 1024

type handler struct {
	store *service.Service
}

func New(store *service.Service) http.Handler {
	h := &handler{store: store}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /artifacts", h.upload)
	mux.HandleFunc("GET /artifacts/{id}", h.getArtifact)
	mux.HandleFunc("GET /submissions", h.listSubmissions)
	return mux
}

func (h *handler) upload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestSize)
	file, header, err := r.FormFile("file")
	if err != nil {
		writeUploadError(w, err)
		return
	}
	defer file.Close()

	// Multipart parsing can stop at the final boundary before the request body ends.
	if _, err := io.Copy(io.Discard, r.Body); err != nil {
		writeUploadError(w, err)
		return
	}

	id, err := h.store.Upload(r.PostFormValue("student"), r.PostFormValue("assignment_id"), header.Filename, file)
	if err != nil {
		writeServiceError(w, err, "Cannot save submission")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"artifact_id": id})
}

func (h *handler) getArtifact(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	file, err := h.store.OpenArtifact(id)
	if err != nil {
		writeServiceError(w, err, "Cannot open file")
		return
	}
	defer file.Close()

	w.Header().Set("Content-Type", "application/octet-stream")
	if _, err := io.Copy(w, file); err != nil {
		log.Printf("send artifact %q: %v", id, err)
	}
}

func (h *handler) listSubmissions(w http.ResponseWriter, r *http.Request) {
	submissions, err := h.store.ListSubmissions(r.URL.Query().Get("assignment_id"))
	if err != nil {
		writeServiceError(w, err, "Cannot read submissions")
		return
	}
	writeJSON(w, http.StatusOK, submissions)
}

func writeUploadError(w http.ResponseWriter, err error) {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		http.Error(w, "Request exceeds 10 MiB", http.StatusRequestEntityTooLarge)
		return
	}
	http.Error(w, "Cannot receive file", http.StatusBadRequest)
}

func writeServiceError(w http.ResponseWriter, err error, fallback string) {
	switch {
	case errors.Is(err, service.ErrMissingSubmissionFields):
		http.Error(w, "Student and assignment ID are required", http.StatusBadRequest)
	case errors.Is(err, service.ErrMissingAssignmentID):
		http.Error(w, "Assignment ID is required", http.StatusBadRequest)
	case errors.Is(err, service.ErrInvalidArtifactID):
		http.Error(w, "Invalid artifact ID", http.StatusBadRequest)
	case errors.Is(err, domain.ErrArtifactNotFound):
		http.Error(w, "Artifact not found", http.StatusNotFound)
	default:
		log.Printf("%s: %v", fallback, err)
		http.Error(w, fallback, http.StatusInternalServerError)
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("write JSON response: %v", err)
	}
}
