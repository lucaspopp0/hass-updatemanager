package updateables

import (
	"context"
	"errors"

	"github.com/danielgtaylor/huma/v2"

	"github.com/lucaspopp0/hass-update-manager/update-manager/api/updateconfigs"
	"github.com/lucaspopp0/hass-update-manager/update-manager/updatemanager"
)

func list(lister Lister) func(context.Context, *struct{}) (*ListUpdateablesResponse, error) {
	return func(ctx context.Context, request *struct{}) (*ListUpdateablesResponse, error) {
		found, err := lister.ListUpdateStatuses(ctx)
		if err != nil {
			return nil, huma.Error502BadGateway("failed to list updates", err)
		}

		updates := make([]Update, 0, len(found))
		for _, u := range found {
			updates = append(updates, Update{
				EntityID:         u.EntityID,
				Name:             u.Attributes.FriendlyName,
				InstalledVersion: u.Attributes.InstalledVersion,
				LatestVersion:    u.Attributes.LatestVersion,
				UpdateAvailable:  u.UpdateAvailable(),
				InProgress:       u.Attributes.InProgress,
				AutoInstall:      AutoInstall(u.Gate),
				InstallStyle:     updateconfigs.InstallStyle(u.InstallStyle),
				EligibleAt:       u.EligibleAt,
				ScheduledAt:      u.ScheduledAt,
			})
		}

		return &ListUpdateablesResponse{Body: ListUpdateablesResponseBody{Updates: updates}}, nil
	}
}

func install(installer Installer) func(context.Context, *InstallInput) (*struct{}, error) {
	return func(ctx context.Context, in *InstallInput) (*struct{}, error) {
		err := installer.InstallNow(ctx, in.EntityID)

		switch {
		case err == nil:
			return &struct{}{}, nil
		case errors.Is(err, updatemanager.ErrUpdateNotFound):
			return nil, huma.Error404NotFound("update entity not found")
		case errors.Is(err, updatemanager.ErrNoUpdateAvailable):
			return nil, huma.Error409Conflict("no update available")
		case errors.Is(err, updatemanager.ErrInstallInProgress):
			return nil, huma.Error409Conflict("update already in progress")
		default:
			return nil, huma.Error502BadGateway("failed to start update", err)
		}
	}
}
