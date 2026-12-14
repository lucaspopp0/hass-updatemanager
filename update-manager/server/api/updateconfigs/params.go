package updateconfigs

import "github.com/danielgtaylor/huma/v2"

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

// UpdateConfig is the resource managed by these endpoints.
type UpdateConfig struct {
	EntityID       string         `json:"entity_id" doc:"ID of the updateable entity" example:"update.home_assistant_core_update"`
	RefreshCadence RefreshCadence `json:"refresh_cadence"`
}

// UpdateConfigResponse wraps a single UpdateConfig.
type UpdateConfigResponse struct {
	Body UpdateConfig
}

// EntityPath is the shared path parameter for single-config routes.
type EntityPath struct {
	EntityID string `path:"entity_id" doc:"ID of the updateable entity"`
}
