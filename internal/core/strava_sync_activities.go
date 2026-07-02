package core

import (
	"context"
	"fmt"

	"github.com/mile-tree-application/strava-integration-poc/internal/core/domain"
)

// maxSyncPages caps how many pages we walk in one sync, so a large history
// can't loop forever during the POC.
const maxSyncPages = 20

// GetUsersRunningActivities pages through the athlete's activities and returns
// only the running ones (road, indoor/treadmill, track, trail, virtual).
//
// perPage is the Strava page size (1-200); it walks pages until Strava returns
// a short/empty page or maxSyncPages is reached.
func (s *Service) GetUsersRunningActivities(ctx context.Context, accessToken string, perPage int) ([]domain.Activity, error) {
	if perPage < 1 || perPage > 200 {
		perPage = 30
	}

	var runs []domain.Activity
	for page := 1; page <= maxSyncPages; page++ {
		batch, err := s.strava.GetActivities(ctx, accessToken, page, perPage)
		if err != nil {
			return nil, fmt.Errorf("sync activities: %w", err)
		}

		for _, a := range batch {
			if a.IsRunning() {
				runs = append(runs, a)
			}
		}

		// A short page means we've reached the end of the history.
		if len(batch) < perPage {
			break
		}
	}

	return runs, nil
}
