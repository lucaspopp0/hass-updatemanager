package updateconfigs

import (
	"errors"

	"github.com/danielgtaylor/huma/v2"

	"github.com/lucaspopp0/hass-update-manager/update-manager/store"
)

// RefreshCadence is how often to check an entity for updates.
type RefreshCadence string

// RefreshCadences lists the allowed values, used for OpenAPI enum validation.
var RefreshCadences = []string{"1m", "15m", "30m", "1h", "3h", "6h", "1d", "2d", "7d"}

// Schema registers the enum values in the OpenAPI spec.
func (RefreshCadence) Schema(r huma.Registry) *huma.Schema {
	enum := make([]any, len(RefreshCadences))
	for i, c := range RefreshCadences {
		enum[i] = c
	}
	return &huma.Schema{Type: huma.TypeString, Enum: enum, Description: "How often to check for updates"}
}

// MinAge is how long a version must have been seen before it is installed
// automatically.
type MinAge string

// MinAges lists the allowed values, used for OpenAPI enum validation.
var MinAges = []string{"none", "6h", "1d", "3d", "7d", "14d"}

// Schema registers the enum values in the OpenAPI spec.
func (MinAge) Schema(r huma.Registry) *huma.Schema {
	enum := make([]any, len(MinAges))
	for i, c := range MinAges {
		enum[i] = c
	}
	return &huma.Schema{Type: huma.TypeString, Enum: enum, Description: "How long a version must have been available before it is installed automatically"}
}

// InstallStyle is when an eligible update is installed.
type InstallStyle string

// InstallStyles lists the allowed values, used for OpenAPI enum validation.
var InstallStyles = []string{store.InstallManual, store.InstallWindow, store.InstallImmediate}

// Schema registers the enum values in the OpenAPI spec.
func (InstallStyle) Schema(r huma.Registry) *huma.Schema {
	enum := make([]any, len(InstallStyles))
	for i, c := range InstallStyles {
		enum[i] = c
	}
	return &huma.Schema{Type: huma.TypeString, Enum: enum, Description: "When an eligible update is installed: manual never installs automatically, window installs in the maintenance window, immediate installs as soon as the update is eligible, even outside the maintenance window. Every automatic style waits for min_age first"}
}

// Notifier is told when configuration changes so the scheduler can react.
type Notifier interface {
	Notify()
}

// UpdateConfig is the resource managed by these endpoints.
type UpdateConfig struct {
	EntityID       string         `json:"entity_id" doc:"ID of the updateable entity" example:"update.home_assistant_core_update"`
	RefreshCadence RefreshCadence `json:"refresh_cadence,omitempty" doc:"Overrides the default; omit to use the default"`
	MinAge         MinAge         `json:"min_age,omitempty" doc:"Overrides the default; omit to use the default"`
	InstallStyle   InstallStyle   `json:"install_style,omitempty" doc:"Overrides the default; omit to use the default"`
}

// UpdateConfigResponse wraps a single UpdateConfig.
type UpdateConfigResponse struct {
	Body UpdateConfig
}

// EntityPath is the shared path parameter for single-config routes.
type EntityPath struct {
	EntityID string `path:"entity_id" doc:"ID of the updateable entity"`
}

func toStore(c UpdateConfig) store.UpdateConfig {
	return store.UpdateConfig{EntityID: c.EntityID, RefreshCadence: string(c.RefreshCadence), MinAge: string(c.MinAge), InstallStyle: string(c.InstallStyle)}
}

func fromStore(c store.UpdateConfig) UpdateConfig {
	return UpdateConfig{EntityID: c.EntityID, RefreshCadence: RefreshCadence(c.RefreshCadence), MinAge: MinAge(c.MinAge), InstallStyle: InstallStyle(c.InstallStyle)}
}

// mapErr converts store errors to HTTP errors.
func mapErr(err error) error {
	if errors.Is(err, store.ErrUpdateConfigNotFound) {
		return huma.Error404NotFound("update config not found")
	}

	return err
}
