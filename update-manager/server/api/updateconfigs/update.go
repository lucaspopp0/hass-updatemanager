package updateconfigs

import (
	"context"
	"log"
)

type UpdateConfigInput struct {
	RefreshCadence RefreshCadence `json:"refresh_cadence"`
}

type updateInput struct {
	EntityPath
	Body UpdateConfigInput
}

func update(ctx context.Context, in *updateInput) (*UpdateConfigResponse, error) {
	log.Printf("updateUpdateConfig: entity_id=%q refresh_cadence=%q", in.EntityID, in.Body.RefreshCadence)
	return &UpdateConfigResponse{Body: UpdateConfig{EntityID: in.EntityID, RefreshCadence: in.Body.RefreshCadence}}, nil
}
