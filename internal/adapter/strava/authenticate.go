package strava

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/mile-tree-application/strava-integration-poc/internal/core/domain"
)

// AuthorizationURL builds the URL the user must visit to grant access.
// After they approve, Strava redirects to RedirectURI with a ?code=... query
// param that you exchange via ExchangeCodeForToken.
//
// Typical scopes for reading running data: "read", "activity:read_all".
func (c *Client) AuthorizationURL(scopes []string) string {
	q := url.Values{}
	q.Set("client_id", c.cfg.ClientID)
	q.Set("redirect_uri", c.cfg.RedirectURI)
	q.Set("response_type", "code")
	q.Set("approval_prompt", "auto")
	q.Set("scope", strings.Join(scopes, ","))

	return authBaseURL + "/oauth/authorize?" + q.Encode()
}

// ExchangeCodeForToken swaps the one-time authorization code for an access
// token. The returned TokenResponse also embeds the authenticated athlete.
func (c *Client) ExchangeCodeForToken(ctx context.Context, code string) (*domain.TokenResponse, error) {
	form := url.Values{}
	form.Set("client_id", c.cfg.ClientID)
	form.Set("client_secret", c.cfg.ClientSecret)
	form.Set("code", code)
	form.Set("grant_type", "authorization_code")

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		authBaseURL+"/oauth/token", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("build token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	var token domain.TokenResponse
	if err := c.do(req, &token); err != nil {
		return nil, fmt.Errorf("exchange code: %w", err)
	}
	return &token, nil
}

// GetAthlete fetches the profile of the athlete the access token belongs to.
func (c *Client) GetAthlete(ctx context.Context, accessToken string) (*domain.Athlete, error) {
	var athlete domain.Athlete
	if err := c.get(ctx, accessToken, "/athlete", &athlete); err != nil {
		return nil, fmt.Errorf("get athlete: %w", err)
	}
	return &athlete, nil
}
