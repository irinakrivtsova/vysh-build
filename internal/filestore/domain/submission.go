package domain

import (
	"errors"
	"time"
)

var ErrArtifactNotFound = errors.New("artifact not found")

type Submission struct {
	ArtifactID   string    `json:"artifact_id"`
	Student      string    `json:"student"`
	AssignmentID string    `json:"assignment_id"`
	SubmittedAt  time.Time `json:"submitted_at"`
	OriginalName string    `json:"original_name"`
	Size         int64     `json:"size"`
}
