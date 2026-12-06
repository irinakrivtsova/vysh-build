package service

import (
	"context"
	"errors"
	"io"
	"strings"
)

var ErrMissingAssignmentID = errors.New("assignment ID is required")

type Store interface {
	Upload(ctx context.Context, contentType string, body io.Reader) (string, error)
	ListSubmissions(ctx context.Context, assignmentID string) ([]Submission, error)
}

type Analysis interface {
	Analyze(ctx context.Context, artifactID, assignmentID string) (Report, error)
	GetReport(ctx context.Context, artifactID string) (Report, error)
	ListReports(ctx context.Context, assignmentID string) ([]Report, error)
}

type Service struct {
	store    Store
	analysis Analysis
}

func New(store Store, analysis Analysis) *Service {
	return &Service{store: store, analysis: analysis}
}

func (s *Service) Submit(ctx context.Context, assignmentID, contentType string, body io.Reader) (SubmissionResult, error) {
	artifactID, err := s.store.Upload(ctx, contentType, body)
	if err != nil {
		return SubmissionResult{}, err
	}
	report, err := s.analysis.Analyze(ctx, artifactID, assignmentID)
	return SubmissionResult{ArtifactID: artifactID, Report: report}, err
}

func (s *Service) GetReport(ctx context.Context, artifactID string) (Report, error) {
	return s.analysis.GetReport(ctx, artifactID)
}

func (s *Service) Summarize(ctx context.Context, assignmentID string) (AssignmentSummary, error) {
	assignmentID = strings.TrimSpace(assignmentID)
	if assignmentID == "" {
		return AssignmentSummary{}, ErrMissingAssignmentID
	}
	submissions, err := s.store.ListSubmissions(ctx, assignmentID)
	if err != nil {
		return AssignmentSummary{}, err
	}
	reports, err := s.analysis.ListReports(ctx, assignmentID)
	if err != nil {
		return AssignmentSummary{}, err
	}

	reportsByID := make(map[string]Report, len(reports))
	for _, report := range reports {
		reportsByID[report.ArtifactID] = report
	}
	summary := AssignmentSummary{
		AssignmentID: assignmentID,
		Total:        len(submissions),
		Submissions:  make([]SubmissionSummary, 0, len(submissions)),
	}
	for _, submission := range submissions {
		row := SubmissionSummary{Submission: submission, Status: "not_analyzed"}
		if report, ok := reportsByID[submission.ArtifactID]; ok {
			row.Status = report.Status
			row.Success = &report.Success
			row.Reason = report.Reason
			row.CheckedAt = &report.CheckedAt
			if report.Success {
				summary.Passed++
			} else {
				summary.Failed++
			}
		} else {
			summary.NotAnalyzed++
		}
		summary.Submissions = append(summary.Submissions, row)
	}
	return summary, nil
}
