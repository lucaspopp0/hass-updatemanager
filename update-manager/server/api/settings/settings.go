// Package settings exposes the add-on's global settings.
package settings

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/lucaspopp0/hass-update-manager/update-manager/api/updateconfigs"
	"github.com/lucaspopp0/hass-update-manager/update-manager/store"
)

// Settings are the global settings.
type Settings struct {
	DefaultRefreshCadence updateconfigs.RefreshCadence `json:"default_refresh_cadence" doc:"Cadence for entities without an update config"`
	DefaultMinAge         updateconfigs.MinAge         `json:"default_min_age" doc:"Soak for entities without their own"`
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

	return &Response{Body: Settings{
		DefaultRefreshCadence: updateconfigs.RefreshCadence(c),
		DefaultMinAge:         updateconfigs.MinAge(minAge),
	}}, nil
}

func (h *handlers) update(ctx context.Context, in *updateInput) (*Response, error) {
	if err := h.store.SetDefaultRefreshCadence(ctx, string(in.Body.DefaultRefreshCadence)); err != nil {
		return nil, err
	}

	if err := h.store.SetDefaultMinAge(ctx, string(in.Body.DefaultMinAge)); err != nil {
		return nil, err
	}

	if h.notifier != nil {
		h.notifier.Notify()
	}

	return &Response{Body: in.Body}, nil
}
