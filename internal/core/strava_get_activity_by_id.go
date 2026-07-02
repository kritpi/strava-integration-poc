package core

import (
	"context"
	"fmt"

	"github.com/mile-tree-application/strava-integration-poc/internal/core/domain"
)

// GetActivityByID returns the full detail of a single activity.
func (s *Service) GetActivityByID(ctx context.Context, accessToken string, id int64) (*domain.DetailedActivity, error) {
	activity, err := s.strava.GetActivityByID(ctx, accessToken, id)
	if err != nil {
		return nil, fmt.Errorf("get activity by id: %w", err)
	}
	return activity, nil
}
