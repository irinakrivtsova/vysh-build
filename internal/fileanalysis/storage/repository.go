package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/irinakrivtsova/vysh-build/internal/fileanalysis/domain"
)

type Repository struct {
	dir string
}

func New(dir string) (*Repository, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create reports directory: %w", err)
	}
	return &Repository{dir: dir}, nil
}

func (r *Repository) Save(report domain.BuildReport) error {
	file, err := os.CreateTemp(r.dir, ".tmp-*")
	if err != nil {
		return fmt.Errorf("create temporary report: %w", err)
	}
	defer os.Remove(file.Name())

	writeErr := json.NewEncoder(file).Encode(report)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	if err := os.Rename(file.Name(), filepath.Join(r.dir, report.ArtifactID+".json")); err != nil {
		return fmt.Errorf("publish report: %w", err)
	}
	return nil
}

func (r *Repository) Get(artifactID string) (domain.BuildReport, error) {
	report, err := r.read(artifactID + ".json")
	if errors.Is(err, fs.ErrNotExist) {
		return domain.BuildReport{}, domain.ErrReportNotFound
	}
	return report, err
}

func (r *Repository) List(assignmentID string) ([]domain.BuildReport, error) {
	entries, err := os.ReadDir(r.dir)
	if err != nil {
		return nil, fmt.Errorf("read reports directory: %w", err)
	}
	reports := make([]domain.BuildReport, 0)
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		report, err := r.read(entry.Name())
		if err != nil {
			return nil, err
		}
		if report.AssignmentID == assignmentID {
			reports = append(reports, report)
		}
	}
	return reports, nil
}

func (r *Repository) read(name string) (domain.BuildReport, error) {
	data, err := os.ReadFile(filepath.Join(r.dir, name))
	if err != nil {
		return domain.BuildReport{}, fmt.Errorf("read report %q: %w", name, err)
	}
	var report domain.BuildReport
	if err := json.Unmarshal(data, &report); err != nil {
		return domain.BuildReport{}, fmt.Errorf("decode report %q: %w", name, err)
	}
	return report, nil
}
