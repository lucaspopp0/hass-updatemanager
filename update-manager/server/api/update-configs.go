package api

import (
	"context"
	"log"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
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

type UpdateConfig struct {
	EntityID       string         `json:"entity_id" doc:"ID of the updateable entity" example:"update.home_assistant_core_update"`
	RefreshCadence RefreshCadence `json:"refresh_cadence"`
}

type UpdateConfigInput struct {
	RefreshCadence RefreshCadence `json:"refresh_cadence"`
}

type UpdateConfigResponse struct {
	Body UpdateConfig
}

type ListUpdateConfigsResponse struct {
	Body struct {
		UpdateConfigs []UpdateConfig `json:"update_configs"`
	}
}

type entityPath struct {
	EntityID string `path:"entity_id" doc:"ID of the updateable entity"`
}

func (s *server) RegisterUpdateConfigs(api huma.API) {
	huma.Register(api, huma.Operation{
		Method: http.MethodGet, OperationID: "listUpdateConfigs",
		Path: "/api/update-configs", Summary: "List update configs",
	}, s.listUpdateConfigs)

	huma.Register(api, huma.Operation{
		Method: http.MethodPost, OperationID: "createUpdateConfig",
		Path: "/api/update-configs", Summary: "Create an update config",
		DefaultStatus: http.StatusCreated,
	}, s.createUpdateConfig)

	huma.Register(api, huma.Operation{
		Method: http.MethodGet, OperationID: "getUpdateConfig",
		Path: "/api/update-configs/{entity_id}", Summary: "Get an update config",
	}, s.getUpdateConfig)

	huma.Register(api, huma.Operation{
		Method: http.MethodPut, OperationID: "updateUpdateConfig",
		Path: "/api/update-configs/{entity_id}", Summary: "Update an update config",
	}, s.updateUpdateConfig)

	huma.Register(api, huma.Operation{
		Method: http.MethodDelete, OperationID: "deleteUpdateConfig",
		Path: "/api/update-configs/{entity_id}", Summary: "Delete an update config",
		DefaultStatus: http.StatusNoContent,
	}, s.deleteUpdateConfig)
}

func (s *server) listUpdateConfigs(ctx context.Context, _ *struct{}) (*ListUpdateConfigsResponse, error) {
	log.Println("listUpdateConfigs")
	resp := &ListUpdateConfigsResponse{}
	resp.Body.UpdateConfigs = []UpdateConfig{}
	return resp, nil
}

func (s *server) createUpdateConfig(ctx context.Context, in *struct{ Body UpdateConfig }) (*UpdateConfigResponse, error) {
	log.Printf("createUpdateConfig: entity_id=%q refresh_cadence=%q", in.Body.EntityID, in.Body.RefreshCadence)
	return &UpdateConfigResponse{Body: in.Body}, nil
}

func (s *server) getUpdateConfig(ctx context.Context, in *entityPath) (*UpdateConfigResponse, error) {
	log.Printf("getUpdateConfig: entity_id=%q", in.EntityID)
	return &UpdateConfigResponse{Body: UpdateConfig{EntityID: in.EntityID}}, nil
}

func (s *server) updateUpdateConfig(ctx context.Context, in *struct {
	entityPath
	Body UpdateConfigInput
}) (*UpdateConfigResponse, error) {
	log.Printf("updateUpdateConfig: entity_id=%q refresh_cadence=%q", in.EntityID, in.Body.RefreshCadence)
	return &UpdateConfigResponse{Body: UpdateConfig{EntityID: in.EntityID, RefreshCadence: in.Body.RefreshCadence}}, nil
}

func (s *server) deleteUpdateConfig(ctx context.Context, in *entityPath) (*struct{}, error) {
	log.Printf("deleteUpdateConfig: entity_id=%q", in.EntityID)
	return nil, nil
}
