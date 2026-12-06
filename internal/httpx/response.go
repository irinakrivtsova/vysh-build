package httpx

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

func WriteJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("write JSON response: %v", err)
	}
}

func WriteError(w http.ResponseWriter, status int, message, artifactID string) {
	WriteJSON(w, status, struct {
		Error      string `json:"error"`
		ArtifactID string `json:"artifact_id,omitempty"`
	}{Error: message, ArtifactID: artifactID})
}

func WriteFailure(w http.ResponseWriter, err error, fallback, artifactID string) {
	var upstream *UpstreamError
	if !errors.As(err, &upstream) {
		log.Printf("%s: %v", fallback, err)
		WriteError(w, http.StatusInternalServerError, fallback, artifactID)
		return
	}

	message := upstream.Service
	switch upstream.Status {
	case http.StatusBadRequest:
		message += " rejected the request"
	case http.StatusNotFound:
		message += " could not find the requested resource"
	case http.StatusRequestEntityTooLarge:
		message += " rejected the request because it was too large"
	case http.StatusServiceUnavailable:
		message += " is unavailable"
	case http.StatusGatewayTimeout:
		message += " did not respond in time"
	default:
		message += " returned an unexpected response"
	}
	if upstream.Status >= 500 {
		log.Printf("%s: %v", fallback, err)
	}
	WriteError(w, upstream.Status, message, artifactID)
}
