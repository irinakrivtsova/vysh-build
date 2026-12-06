package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/irinakrivtsova/vysh-build/internal/fileanalysis/domain"
)

var (
	ErrInvalidArtifactID   = errors.New("invalid artifact ID")
	ErrMissingAssignmentID = errors.New("assignment ID is required")
)

type Repository interface {
	Save(report domain.BuildReport) error
	Get(artifactID string) (domain.BuildReport, error)
	List(assignmentID string) ([]domain.BuildReport, error)
}

type Store interface {
	ArtifactSize(ctx context.Context, artifactID string) (int64, error)
}

type Service struct {
	repository Repository
	store      Store
}

func New(repository Repository, store Store) *Service {
	return &Service{repository: repository, store: store}
}

func (s *Service) Analyze(ctx context.Context, artifactID, assignmentID string) (domain.BuildReport, error) {
	if !validArtifactID(artifactID) {
		return domain.BuildReport{}, ErrInvalidArtifactID
	}
	assignmentID = strings.TrimSpace(assignmentID)
	if assignmentID == "" {
		return domain.BuildReport{}, ErrMissingAssignmentID
	}
	size, err := s.store.ArtifactSize(ctx, artifactID)
	if err != nil {
		return domain.BuildReport{}, err
	}

	report := domain.BuildReport{
		ArtifactID:   artifactID,
		AssignmentID: assignmentID,
		Status:       domain.Passed,
		Success:      true,
		Reason:       "Artifact is not empty",
		CheckedAt:    time.Now().UTC(),
	}
	if size == 0 {
		report.Status = domain.Failed
		report.Success = false
		report.Reason = "Artifact is empty"
	}
	if err := s.repository.Save(report); err != nil {
		return domain.BuildReport{}, err
	}
	return report, nil
}

func (s *Service) Get(artifactID string) (domain.BuildReport, error) {
	if !validArtifactID(artifactID) {
		return domain.BuildReport{}, ErrInvalidArtifactID
	}
	return s.repository.Get(artifactID)
}

func (s *Service) List(assignmentID string) ([]domain.BuildReport, error) {
	assignmentID = strings.TrimSpace(assignmentID)
	if assignmentID == "" {
		return nil, ErrMissingAssignmentID
	}
	return s.repository.List(assignmentID)
}

func validArtifactID(id string) bool {
	return strings.HasPrefix(id, "artifact-") && !strings.ContainsAny(id, "/\\\x00")
}
