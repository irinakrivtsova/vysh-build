package clients

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"

	"github.com/irinakrivtsova/vysh-build/internal/gateway/service"
	"github.com/irinakrivtsova/vysh-build/internal/httpx"
)

type Store struct {
	http *httpx.Client
}

func NewStore(baseURL string, client *http.Client) *Store {
	return &Store{http: httpx.NewClient("File Store", baseURL, client)}
}

func (c *Store) Upload(ctx context.Context, contentType string, body io.Reader) (string, error) {
	var response struct {
		ArtifactID string `json:"artifact_id"`
	}
	if err := c.http.JSON(ctx, http.MethodPost, "/artifacts", contentType, body, &response); err != nil {
		return "", err
	}
	if response.ArtifactID == "" {
		return "", c.http.ResponseError(errors.New("response is missing artifact ID"))
	}
	return response.ArtifactID, nil
}

func (c *Store) ListSubmissions(ctx context.Context, assignmentID string) ([]service.Submission, error) {
	var submissions []service.Submission
	path := "/submissions?assignment_id=" + url.QueryEscape(assignmentID)
	err := c.http.JSON(ctx, http.MethodGet, path, "", nil, &submissions)
	return submissions, err
}
