package storage

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/irinakrivtsova/vysh-build/internal/filestore/domain"
)

type Repository struct {
	artifactsDir   string
	submissionsDir string
}

func New(artifactsDir, submissionsDir string) (*Repository, error) {
	if err := os.MkdirAll(artifactsDir, 0755); err != nil {
		return nil, fmt.Errorf("create artifacts directory: %w", err)
	}
	if err := os.MkdirAll(submissionsDir, 0755); err != nil {
		return nil, fmt.Errorf("create submissions directory: %w", err)
	}
	return &Repository{artifactsDir: artifactsDir, submissionsDir: submissionsDir}, nil
}

func (r *Repository) SaveSubmission(submission domain.Submission, file io.Reader) (string, error) {
	var token [16]byte
	if _, err := rand.Read(token[:]); err != nil {
		return "", fmt.Errorf("generate artifact ID: %w", err)
	}
	submission.ArtifactID = fmt.Sprintf("artifact-%x", token)
	artifactPath := filepath.Join(r.artifactsDir, submission.ArtifactID)
	size, err := writeFile(artifactPath, file)
	if err != nil {
		return "", fmt.Errorf("save artifact: %w", err)
	}
	submission.Size = size

	if err := r.saveMetadata(submission); err != nil {
		return "", fmt.Errorf("save submission metadata: %w", errors.Join(err, os.Remove(artifactPath)))
	}
	return submission.ArtifactID, nil
}

func (r *Repository) saveMetadata(submission domain.Submission) error {
	data, err := json.MarshalIndent(submission, "", "\t")
	if err != nil {
		return err
	}
	path := filepath.Join(r.submissionsDir, submission.ArtifactID+".json")
	_, err = writeFile(path, bytes.NewReader(data))
	return err
}

func (r *Repository) OpenArtifact(artifactID string) (io.ReadCloser, error) {
	file, err := os.Open(filepath.Join(r.artifactsDir, artifactID))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, domain.ErrArtifactNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("open artifact: %w", err)
	}
	return file, nil
}

func (r *Repository) ListSubmissions(assignmentID string) ([]domain.Submission, error) {
	entries, err := os.ReadDir(r.submissionsDir)
	if err != nil {
		return nil, fmt.Errorf("read submissions directory: %w", err)
	}

	submissions := make([]domain.Submission, 0)
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(r.submissionsDir, entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("read submission %q: %w", entry.Name(), err)
		}
		var submission domain.Submission
		if err := json.Unmarshal(data, &submission); err != nil {
			return nil, fmt.Errorf("decode submission %q: %w", entry.Name(), err)
		}
		if submission.AssignmentID == assignmentID {
			submissions = append(submissions, submission)
		}
	}
	return submissions, nil
}

// writeFile publishes a file only after it has been completely written and closed.
func writeFile(path string, source io.Reader) (int64, error) {
	file, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return 0, err
	}
	defer os.Remove(file.Name())

	size, copyErr := io.Copy(file, source)
	closeErr := file.Close()
	if err := errors.Join(copyErr, closeErr); err != nil {
		return 0, err
	}
	if err := os.Rename(file.Name(), path); err != nil {
		return 0, err
	}
	return size, nil
}
