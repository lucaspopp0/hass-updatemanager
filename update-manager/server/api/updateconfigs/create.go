package updateconfigs

import (
	"context"
	"log"
)

type createInput struct {
	Body UpdateConfig
}

func create(ctx context.Context, in *createInput) (*UpdateConfigResponse, error) {
	log.Printf("createUpdateConfig: entity_id=%q refresh_cadence=%q", in.Body.EntityID, in.Body.RefreshCadence)
	return &UpdateConfigResponse{Body: in.Body}, nil
}
