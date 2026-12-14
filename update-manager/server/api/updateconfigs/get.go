package updateconfigs

import "context"

func (h *handlers) get(ctx context.Context, in *EntityPath) (*UpdateConfigResponse, error) {
	cfg, err := h.store.GetUpdateConfig(ctx, in.EntityID)
	if err != nil {
		return nil, mapErr(err)
	}

	return &UpdateConfigResponse{Body: fromStore(*cfg)}, nil
}
