// Package settings exposes the add-on's global settings.
package settings

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/lucaspopp0/hass-update-manager/update-manager/api/updateconfigs"
	"github.com/lucaspopp0/hass-update-manager/update-manager/store"
)

// Settings are the global settings.
type Settings struct {
	DefaultRefreshCadence updateconfigs.RefreshCadence `json:"default_refresh_cadence" doc:"Cadence for entities without an update config"`
	DefaultMinAge         updateconfigs.MinAge         `json:"default_min_age" doc:"Soak for entities without their own"`
	DefaultInstallStyle   updateconfigs.InstallStyle   `json:"default_install_style" doc:"Install style for entities without their own"`

	MaintenanceStart           string `json:"maintenance_start" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$" doc:"When the daily maintenance window opens (HH:MM, local time of the server)"`
	MaintenanceDurationMinutes int    `json:"maintenance_duration_minutes" minimum:"15" maximum:"1440" doc:"How long the maintenance window stays open. The window cannot cross midnight"`
}

// Response wraps Settings.
type Response struct {
	Body Settings
}

type updateInput struct {
	Body Settings
}

type handlers struct {
	store    store.Store
	notifier updateconfigs.Notifier
}

// Register adds the settings endpoints to the API.
// notifier may be nil.
func Register(api huma.API, s store.Store, notifier updateconfigs.Notifier) {
	h := &handlers{store: s, notifier: notifier}

	huma.Register(api, huma.Operation{
		Method:      http.MethodGet,
		OperationID: "get-settings",
		Path:        "/api/settings",
		Summary:     "Get settings",
	}, h.get)

	huma.Register(api, huma.Operation{
		Method:      http.MethodPut,
		OperationID: "update-settings",
		Path:        "/api/settings",
		Summary:     "Update settings",
	}, h.update)
}

func (h *handlers) get(ctx context.Context, _ *struct{}) (*Response, error) {
	c, err := h.store.GetDefaultRefreshCadence(ctx)
	if err != nil {
		return nil, err
	}

	minAge, err := h.store.GetDefaultMinAge(ctx)
	if err != nil {
		return nil, err
	}

	style, err := h.store.GetDefaultInstallStyle(ctx)
	if err != nil {
		return nil, err
	}

	w, err := h.store.GetMaintenanceWindow(ctx)
	if err != nil {
		return nil, err
	}

	return &Response{Body: Settings{
		DefaultRefreshCadence: updateconfigs.RefreshCadence(c),
		DefaultMinAge:         updateconfigs.MinAge(minAge),
		DefaultInstallStyle:   updateconfigs.InstallStyle(style),

		MaintenanceStart:           fmt.Sprintf("%02d:%02d", int(w.Start.Hours()), int(w.Start.Minutes())%60),
		MaintenanceDurationMinutes: int(w.Duration.Minutes()),
	}}, nil
}

func (h *handlers) update(ctx context.Context, in *updateInput) (*Response, error) {
	var hh, mm int
	// The pattern in the schema has already validated the format
	fmt.Sscanf(in.Body.MaintenanceStart, "%d:%d", &hh, &mm)

	window := store.MaintenanceWindow{
		Start:    time.Duration(hh)*time.Hour + time.Duration(mm)*time.Minute,
		Duration: time.Duration(in.Body.MaintenanceDurationMinutes) * time.Minute,
	}

	if window.Start+window.Duration > 24*time.Hour {
		return nil, huma.Error422UnprocessableEntity("the maintenance window cannot cross midnight")
	}

	if err := h.store.SetDefaultRefreshCadence(ctx, string(in.Body.DefaultRefreshCadence)); err != nil {
		return nil, err
	}

	if err := h.store.SetDefaultMinAge(ctx, string(in.Body.DefaultMinAge)); err != nil {
		return nil, err
	}

	if err := h.store.SetDefaultInstallStyle(ctx, string(in.Body.DefaultInstallStyle)); err != nil {
		return nil, err
	}

	if err := h.store.SetMaintenanceWindow(ctx, window); err != nil {
		return nil, err
	}

	if h.notifier != nil {
		h.notifier.Notify()
	}

	return &Response{Body: in.Body}, nil
}
