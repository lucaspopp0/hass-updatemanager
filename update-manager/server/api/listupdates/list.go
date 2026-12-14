package listupdates

import (
	"context"

	"github.com/danielgtaylor/huma/v2"
)

func list(checker Checker) func(context.Context, *struct{}) (*ListUpdatesResponse, error) {
	return func(ctx context.Context, request *struct{}) (*ListUpdatesResponse, error) {
		found, err := checker.CheckForUpdates()
		if err != nil {
			return nil, huma.Error502BadGateway("failed to check for updates", err)
		}

		updates := make([]Update, 0, len(found))
		for _, u := range found {
			updates = append(updates, Update{
				EntityID:         u.EntityID,
				Name:             u.Attributes.FriendlyName,
				InstalledVersion: u.Attributes.InstalledVersion,
				LatestVersion:    u.Attributes.LatestVersion,
			})
		}

		return &ListUpdatesResponse{Body: ListUpdatesResponseBody{Updates: updates}}, nil
	}
}
