package clients

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"

	"github.com/irinakrivtsova/vysh-build/internal/gateway/service"
	"github.com/irinakrivtsova/vysh-build/internal/httpx"
)

type Analysis struct {
	http *httpx.Client
}

func NewAnalysis(baseURL string, client *http.Client) *Analysis {
	return &Analysis{http: httpx.NewClient("File Analysis", baseURL, client)}
}

func (c *Analysis) Analyze(ctx context.Context, artifactID, assignmentID string) (service.Report, error) {
	input := struct {
		ArtifactID   string `json:"artifact_id"`
		AssignmentID string `json:"assignment_id"`
	}{ArtifactID: artifactID, AssignmentID: assignmentID}
	data, err := json.Marshal(input)
	if err != nil {
		return service.Report{}, err
	}
	var report service.Report
	err = c.http.JSON(ctx, http.MethodPost, "/reports", "application/json", bytes.NewReader(data), &report)
	return report, err
}

func (c *Analysis) GetReport(ctx context.Context, artifactID string) (service.Report, error) {
	var report service.Report
	path := "/reports/" + url.PathEscape(artifactID)
	err := c.http.JSON(ctx, http.MethodGet, path, "", nil, &report)
	return report, err
}

func (c *Analysis) ListReports(ctx context.Context, assignmentID string) ([]service.Report, error) {
	var reports []service.Report
	path := "/reports?assignment_id=" + url.QueryEscape(assignmentID)
	err := c.http.JSON(ctx, http.MethodGet, path, "", nil, &reports)
	return reports, err
}
