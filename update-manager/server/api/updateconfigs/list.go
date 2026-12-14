package updateconfigs

import (
	"context"
	"log"
)

type ListUpdateConfigsResponseBody struct {
	UpdateConfigs []UpdateConfig `json:"update_configs"`
}

type listResponse struct {
	Body ListUpdateConfigsResponseBody
}

func list(ctx context.Context, _ *struct{}) (*listResponse, error) {
	log.Println("listUpdateConfigs")
	resp := &listResponse{}
	resp.Body.UpdateConfigs = []UpdateConfig{}
	return resp, nil
}
