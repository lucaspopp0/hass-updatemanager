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

// AutoInstall is the automatic installation state of an update.
type AutoInstall string

// Update is an update entity.
type Update struct {
	EntityID         string `json:"entityId" doc:"Home Assistant update entity"`
	Name             string `json:"name"`
	InstalledVersion string `json:"installedVersion"`
	LatestVersion    string `json:"latestVersion"`
	UpdateAvailable  bool   `json:"updateAvailable"`

	AutoInstall AutoInstall `json:"autoInstall" enum:"none,eligible,waiting,held" doc:"none: no update; eligible: installs in the next maintenance window; waiting: the latest version has not soaked long enough; held: automatic installation is switched off"`

	EligibleAt *time.Time `json:"eligibleAt,omitempty" doc:"When a waiting update becomes eligible; absent until the version has been seen"`
}

// ListUpdateablesResponse is the response of the list-updateables endpoint.
type ListUpdateablesResponse struct {
	Body ListUpdateablesResponseBody
}

// ListUpdateablesResponseBody is the body of the list-updateables response.
type ListUpdateablesResponseBody struct {
	Updates []Update `json:"updates" doc:"All update entities"`
}
