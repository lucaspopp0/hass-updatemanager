package updateconfigs

import (
	"context"
	"errors"

	"github.com/danielgtaylor/huma/v2"

	"github.com/lucaspopp0/hass-update-manager/update-manager/store"
)

type createInput struct {
	Body UpdateConfig
}

func (h *handlers) create(ctx context.Context, in *createInput) (*UpdateConfigResponse, error) {
	err := h.store.CreateUpdateConfig(ctx, toStore(in.Body))
	if errors.Is(err, store.ErrUpdateConfigExists) {
		return nil, huma.Error409Conflict("update config already exists")
	}

	if err != nil {
		return nil, err
	}

	h.notify()

	return &UpdateConfigResponse{Body: in.Body}, nil
}
