// Package core orchestrates the Strava use-cases on top of an adapter.
package core

import (
	"context"

	"github.com/mile-tree-application/strava-integration-poc/internal/core/domain"
)

// StravaPort is the outbound port the service depends on. The strava adapter
// implements it; tests can supply a fake.
type StravaPort interface {
	AuthorizationURL(scopes []string) string
	ExchangeCodeForToken(ctx context.Context, code string) (*domain.TokenResponse, error)
	GetAthlete(ctx context.Context, accessToken string) (*domain.Athlete, error)
	GetActivities(ctx context.Context, accessToken string, page, perPage int) ([]domain.Activity, error)
	GetActivityByID(ctx context.Context, accessToken string, id int64) (*domain.DetailedActivity, error)
}

// Service holds the use-cases for the Strava integration.
type Service struct {
	strava StravaPort
}

// NewService wires the service to a Strava adapter.
func NewService(strava StravaPort) *Service {
	return &Service{strava: strava}
}

// AuthorizationURL returns the consent URL the user must visit to grant access.
func (s *Service) AuthorizationURL(scopes []string) string {
	return s.strava.AuthorizationURL(scopes)
}
