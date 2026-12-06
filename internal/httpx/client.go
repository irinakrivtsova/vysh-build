package httpx

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type UpstreamError struct {
	Service string
	Status  int
	Err     error
}

func (e *UpstreamError) Error() string {
	return fmt.Sprintf("%s: %v", e.Service, e.Err)
}

func (e *UpstreamError) Unwrap() error { return e.Err }

type Client struct {
	name    string
	baseURL string
	client  *http.Client
}

func NewClient(name, baseURL string, client *http.Client) *Client {
	return &Client{name: name, baseURL: strings.TrimRight(baseURL, "/"), client: client}
}

func (c *Client) Do(ctx context.Context, method, path, contentType string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return nil, c.ResponseError(err)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, c.failure(http.StatusServiceUnavailable, err)
	}
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return resp, nil
	}
	resp.Body.Close()

	status := http.StatusBadGateway
	switch resp.StatusCode {
	case http.StatusBadRequest, http.StatusNotFound, http.StatusRequestEntityTooLarge,
		http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		status = resp.StatusCode
	}
	return nil, c.failure(status, fmt.Errorf("unexpected HTTP status %d", resp.StatusCode))
}

func (c *Client) JSON(ctx context.Context, method, path, contentType string, body io.Reader, result any) error {
	resp, err := c.Do(ctx, method, path, contentType, body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
		return c.ResponseError(fmt.Errorf("decode JSON response: %w", err))
	}
	return nil
}

func (c *Client) ResponseError(err error) error {
	return c.failure(http.StatusBadGateway, err)
}

func (c *Client) failure(status int, err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		status = http.StatusGatewayTimeout
	}
	return &UpstreamError{Service: c.name, Status: status, Err: err}
}
