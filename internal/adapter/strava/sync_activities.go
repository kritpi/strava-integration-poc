package strava

import (
	"context"
	"fmt"
	"net/url"
	"strconv"

	"github.com/mile-tree-application/strava-integration-poc/internal/core/domain"
)

// GetActivities fetches one page of the athlete's activities, most recent first.
//
// Strava paginates with page (1-based) and perPage (max 200) — this is the
// "limit/offset" equivalent: offset = (page-1) * perPage. An empty slice means
// there are no more pages.
func (c *Client) GetActivities(ctx context.Context, accessToken string, page, perPage int) ([]domain.Activity, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 200 {
		perPage = 30
	}

	q := url.Values{}
	q.Set("page", strconv.Itoa(page))
	q.Set("per_page", strconv.Itoa(perPage))

	var activities []domain.Activity
	if err := c.get(ctx, accessToken, "/athlete/activities?"+q.Encode(), &activities); err != nil {
		return nil, fmt.Errorf("get activities (page %d): %w", page, err)
	}
	return activities, nil
}
