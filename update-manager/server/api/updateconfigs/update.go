package updateconfigs

import "context"

type UpdateConfigInput struct {
	RefreshCadence RefreshCadence `json:"refresh_cadence"`
}

type updateInput struct {
	EntityPath
	Body UpdateConfigInput
}

func (h *handlers) update(ctx context.Context, in *updateInput) (*UpdateConfigResponse, error) {
	cfg := UpdateConfig{EntityID: in.EntityID, RefreshCadence: in.Body.RefreshCadence}

	if err := h.store.UpdateUpdateConfig(ctx, toStore(cfg)); err != nil {
		return nil, mapErr(err)
	}

	return &UpdateConfigResponse{Body: cfg}, nil
}
