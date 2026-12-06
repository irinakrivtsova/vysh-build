package domain

import (
	"errors"
	"time"
)

const (
	Passed = "passed"
	Failed = "failed"
)

var ErrReportNotFound = errors.New("report not found")

type BuildReport struct {
	ArtifactID   string    `json:"artifact_id"`
	AssignmentID string    `json:"assignment_id"`
	Status       string    `json:"status"`
	Success      bool      `json:"success"`
	Reason       string    `json:"reason"`
	CheckedAt    time.Time `json:"checked_at"`
}
