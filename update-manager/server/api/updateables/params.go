package updateables

import (
	"context"
	"time"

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

	AutoInstall AutoInstall `json:"autoInstall" enum:"none,eligible,waiting,held" doc:"none: no update; eligible: installs in the next maintenance window; waiting: the latest version has not soaked long enough; held: automatic installation is switched off"`

	EligibleAt *time.Time `json:"eligibleAt,omitempty" doc:"When a waiting update becomes eligible; absent until the version has been seen"`

	ScheduledAt *time.Time `json:"scheduledAt,omitempty" doc:"When the update is expected to install: the first maintenance window once it is eligible. Absent when held, not yet seen, or no update is available"`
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
