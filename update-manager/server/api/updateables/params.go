package updateables

import "github.com/lucaspopp0/hass-update-manager/update-manager/homeassistant"

// Checker finds the updates that are currently available.
type Checker interface {
	CheckForUpdates() ([]homeassistant.UpdateEntity, error)
}

// Update is an available update.
type Update struct {
	EntityID         string `json:"entityId" doc:"Home Assistant update entity"`
	Name             string `json:"name"`
	InstalledVersion string `json:"installedVersion"`
	LatestVersion    string `json:"latestVersion"`
}

// ListUpdateablesResponse is the response of the list-updateables endpoint.
type ListUpdateablesResponse struct {
	Body ListUpdateablesResponseBody
}

// ListUpdateablesResponseBody is the body of the list-updateables response.
type ListUpdateablesResponseBody struct {
	Updates []Update `json:"updates" doc:"Updates that are currently available"`
}
