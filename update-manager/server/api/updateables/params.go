package updateables

import "github.com/lucaspopp0/hass-update-manager/update-manager/homeassistant"

// Lister lists every update entity, whether or not an update is available.
type Lister interface {
	ListUpdates() ([]homeassistant.UpdateEntity, error)
}

// Update is an update entity.
type Update struct {
	EntityID         string `json:"entityId" doc:"Home Assistant update entity"`
	Name             string `json:"name"`
	InstalledVersion string `json:"installedVersion"`
	LatestVersion    string `json:"latestVersion"`
	UpdateAvailable  bool   `json:"updateAvailable"`
}

// ListUpdateablesResponse is the response of the list-updateables endpoint.
type ListUpdateablesResponse struct {
	Body ListUpdateablesResponseBody
}

// ListUpdateablesResponseBody is the body of the list-updateables response.
type ListUpdateablesResponseBody struct {
	Updates []Update `json:"updates" doc:"All update entities"`
}
