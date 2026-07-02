// Package strava is the outbound adapter that talks to the Strava HTTP API.
package strava

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	// authBaseURL hosts the OAuth authorize + token endpoints.
	authBaseURL = "https://www.strava.com"
	// apiBaseURL hosts the v3 REST API.
	apiBaseURL = "https://www.strava.com/api/v3"
)

// Config holds the credentials for a Strava API application.
// ClientID is what the Strava dashboard calls the app's "Client ID"
// (the "project id" you register at https://www.strava.com/settings/api).
type Config struct {
	ClientID     string
	ClientSecret string
	RedirectURI  string
}

// Client is a thin HTTP client for the Strava API.
type Client struct {
	cfg  Config
	http *http.Client
}

// NewClient builds a Strava adapter from the given config.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: 15 * time.Second},
	}
}

// get performs an authenticated GET against the v3 API and decodes the JSON
// response body into out.
func (c *Client) get(ctx context.Context, accessToken, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiBaseURL+path, nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	return c.do(req, out)
}

// do executes req, checks for a Strava error, and decodes a successful body
// into out (out may be nil to discard the body).
func (c *Client) do(req *http.Request, out any) error {
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("call strava: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("strava returned %s: %s", resp.Status, string(body))
	}

	if out == nil {
		return nil
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}
