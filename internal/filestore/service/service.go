package service

import (
	"errors"
	"io"
	"strings"
	"time"

	"github.com/irinakrivtsova/vysh-build/internal/filestore/domain"
)

var (
	ErrMissingSubmissionFields = errors.New("student and assignment ID are required")
	ErrMissingAssignmentID     = errors.New("assignment ID is required")
	ErrInvalidArtifactID       = errors.New("invalid artifact ID")
)

type Repository interface {
	SaveSubmission(submission domain.Submission, file io.Reader) (string, error)
	OpenArtifact(artifactID string) (io.ReadCloser, error)
	ListSubmissions(assignmentID string) ([]domain.Submission, error)
}

type Service struct {
	repository Repository
}

func New(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) Upload(student, assignmentID, originalName string, file io.Reader) (string, error) {
	student = strings.TrimSpace(student)
	assignmentID = strings.TrimSpace(assignmentID)
	if student == "" || assignmentID == "" {
		return "", ErrMissingSubmissionFields
	}

	submission := domain.Submission{
		Student:      student,
		AssignmentID: assignmentID,
		SubmittedAt:  time.Now().UTC(),
		OriginalName: originalName,
	}
	return s.repository.SaveSubmission(submission, file)
}

func (s *Service) OpenArtifact(artifactID string) (io.ReadCloser, error) {
	if !strings.HasPrefix(artifactID, "artifact-") || strings.ContainsAny(artifactID, "/\\\x00") {
		return nil, ErrInvalidArtifactID
	}
	return s.repository.OpenArtifact(artifactID)
}

func (s *Service) ListSubmissions(assignmentID string) ([]domain.Submission, error) {
	if assignmentID == "" {
		return nil, ErrMissingAssignmentID
	}
	return s.repository.ListSubmissions(assignmentID)
}
