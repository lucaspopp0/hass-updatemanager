package updateables

import (
	"context"
	"time"

	"github.com/lucaspopp0/hass-update-manager/update-manager/api/updateconfigs"
	"github.com/lucaspopp0/hass-update-manager/update-manager/autoinstall"
)

// Lister lists every update entity, whether or not an update is available.
type Lister interface {
	ListUpdateStatuses(ctx context.Context) ([]autoinstall.UpdateStatus, error)
}

// Installer starts an update right away.
type Installer interface {
	InstallNow(ctx context.Context, entityID string) error
}

// Service is what the updateables endpoints need.
type Service interface {
	Lister
	Installer
}

// AutoInstall is the automatic installation state of an update.
type AutoInstall string

// Update is an update entity.
type Update struct {
	EntityID         string `json:"entityId" doc:"Home Assistant update entity"`
	Name             string `json:"name"`
	InstalledVersion string `json:"installedVersion"`
	LatestVersion    string `json:"latestVersion"`
	UpdateAvailable  bool   `json:"updateAvailable"`
	InProgress       bool   `json:"inProgress" doc:"An install is running right now"`
	Progress         *int   `json:"progress,omitempty" minimum:"0" maximum:"100" doc:"Install progress in percent while installing; absent when the integration does not report it"`

	AutoInstall AutoInstall `json:"autoInstall" enum:"none,eligible,waiting,manual" doc:"none: no update; eligible: will be installed automatically (in the next maintenance window, or right away for the immediate install style); waiting: the latest version has not soaked long enough; manual: the install style is manual, so it is never installed automatically"`

	InstallStyle updateconfigs.InstallStyle `json:"installStyle" doc:"The install style in effect: the entity's own or the default"`

	EligibleAt *time.Time `json:"eligibleAt,omitempty" doc:"When a waiting update becomes eligible; absent until the version has been seen"`

	ScheduledAt *time.Time `json:"scheduledAt,omitempty" doc:"When the update is expected to install: the first maintenance window once it is eligible, or when it becomes eligible for the immediate install style. Absent when manual, not yet seen, or no update is available"`
}

// ListUpdateablesResponse is the response of the list-updateables endpoint.
type ListUpdateablesResponse struct {
	Body ListUpdateablesResponseBody
}

// ListUpdateablesResponseBody is the body of the list-updateables response.
type ListUpdateablesResponseBody struct {
	Updates []Update `json:"updates" doc:"All update entities"`
}

// InstallInput identifies the update to install.
type InstallInput struct {
	EntityID string `path:"entityId" doc:"Home Assistant update entity"`
}
