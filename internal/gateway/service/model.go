package service

import "time"

type Submission struct {
	ArtifactID   string    `json:"artifact_id"`
	Student      string    `json:"student"`
	AssignmentID string    `json:"assignment_id"`
	SubmittedAt  time.Time `json:"submitted_at"`
	OriginalName string    `json:"original_name"`
	Size         int64     `json:"size"`
}

type Report struct {
	ArtifactID   string    `json:"artifact_id"`
	AssignmentID string    `json:"assignment_id"`
	Status       string    `json:"status"`
	Success      bool      `json:"success"`
	Reason       string    `json:"reason"`
	CheckedAt    time.Time `json:"checked_at"`
}

type SubmissionResult struct {
	ArtifactID string `json:"artifact_id"`
	Report     Report `json:"report"`
}

type SubmissionSummary struct {
	Submission
	Status    string     `json:"status"`
	Success   *bool      `json:"success"`
	Reason    string     `json:"reason,omitempty"`
	CheckedAt *time.Time `json:"checked_at,omitempty"`
}

type AssignmentSummary struct {
	AssignmentID string              `json:"assignment_id"`
	Total        int                 `json:"total"`
	Passed       int                 `json:"passed"`
	Failed       int                 `json:"failed"`
	NotAnalyzed  int                 `json:"not_analyzed"`
	Submissions  []SubmissionSummary `json:"submissions"`
}
