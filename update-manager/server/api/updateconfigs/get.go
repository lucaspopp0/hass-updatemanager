package updateconfigs

import (
	"context"
	"log"
)

func get(ctx context.Context, in *EntityPath) (*UpdateConfigResponse, error) {
	log.Printf("getUpdateConfig: entity_id=%q", in.EntityID)
	return &UpdateConfigResponse{Body: UpdateConfig{EntityID: in.EntityID}}, nil
}
