package updateconfigs

import "context"

type UpdateConfigInput struct {
	RefreshCadence RefreshCadence `json:"refresh_cadence,omitempty" doc:"Overrides the default; omit to use the default"`
	MinAge         MinAge         `json:"min_age,omitempty" doc:"Overrides the default; omit to use the default"`
	Hold           bool           `json:"hold" doc:"Never install automatically"`
}

type updateInput struct {
	EntityPath
	Body UpdateConfigInput
}

func (h *handlers) update(ctx context.Context, in *updateInput) (*UpdateConfigResponse, error) {
	cfg := UpdateConfig{EntityID: in.EntityID, RefreshCadence: in.Body.RefreshCadence, MinAge: in.Body.MinAge, Hold: in.Body.Hold}

	if err := h.store.UpdateUpdateConfig(ctx, toStore(cfg)); err != nil {
		return nil, mapErr(err)
	}

	h.notify()

	return &UpdateConfigResponse{Body: cfg}, nil
}
