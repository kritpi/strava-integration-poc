package core

import (
	"context"
	"fmt"

	"github.com/mile-tree-application/strava-integration-poc/internal/core/domain"
)

// AuthenticateWithStrava exchanges an OAuth authorization code for a token and
// returns the token together with the authenticated athlete's data.
//
// The initial token exchange already embeds the athlete; if for some reason it
// doesn't, we fall back to the /athlete endpoint.
func (s *Service) AuthenticateWithStrava(ctx context.Context, code string) (*domain.TokenResponse, error) {
	token, err := s.strava.ExchangeCodeForToken(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("authenticate with strava: %w", err)
	}

	if token.Athlete == nil {
		athlete, err := s.strava.GetAthlete(ctx, token.AccessToken)
		if err != nil {
			return nil, fmt.Errorf("fetch athlete: %w", err)
		}
		token.Athlete = athlete
	}

	return token, nil
}
