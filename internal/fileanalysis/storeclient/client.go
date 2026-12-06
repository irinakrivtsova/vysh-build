package storeclient

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/irinakrivtsova/vysh-build/internal/httpx"
)

type Client struct {
	http *httpx.Client
}

func New(baseURL string, client *http.Client) *Client {
	return &Client{http: httpx.NewClient("File Store", baseURL, client)}
}

func (c *Client) ArtifactSize(ctx context.Context, artifactID string) (int64, error) {
	resp, err := c.http.Do(ctx, http.MethodGet, "/artifacts/"+url.PathEscape(artifactID), "", nil)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	size, err := io.Copy(io.Discard, resp.Body)
	if err != nil {
		return 0, c.http.ResponseError(fmt.Errorf("read artifact: %w", err))
	}
	return size, nil
}
