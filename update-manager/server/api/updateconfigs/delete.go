package updateconfigs

import (
	"context"
	"log"
)

func del(ctx context.Context, in *EntityPath) (*struct{}, error) {
	log.Printf("deleteUpdateConfig: entity_id=%q", in.EntityID)
	return nil, nil
}
