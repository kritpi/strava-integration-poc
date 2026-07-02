package strava

import (
	"context"
	"fmt"

	"github.com/mile-tree-application/strava-integration-poc/internal/core/domain"
)

// GetActivityByID fetches the full detail of a single activity.
func (c *Client) GetActivityByID(ctx context.Context, accessToken string, id int64) (*domain.DetailedActivity, error) {
	path := fmt.Sprintf("/activities/%d", id)

	var activity domain.DetailedActivity
	if err := c.get(ctx, accessToken, path, &activity); err != nil {
		return nil, fmt.Errorf("get activity %d: %w", id, err)
	}
	return &activity, nil
}
