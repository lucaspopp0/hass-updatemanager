package updateables

import (
	"context"
	"errors"
	"math"

	"github.com/danielgtaylor/huma/v2"

	"github.com/lucaspopp0/hass-update-manager/update-manager/api/updateconfigs"
	"github.com/lucaspopp0/hass-update-manager/update-manager/homeassistant"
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
				Progress:         progress(u.Attributes),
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

// progress rounds Home Assistant's update_percentage to a whole percent. It is
// only meaningful while an install is running.
func progress(a homeassistant.UpdateAttributes) *int {
	if !a.InProgress || a.UpdatePercentage == nil {
		return nil
	}

	p := int(math.Round(*a.UpdatePercentage))
	p = max(0, min(100, p))

	return &p
}
