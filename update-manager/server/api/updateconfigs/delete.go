package updateconfigs

import "context"

func (h *handlers) del(ctx context.Context, in *EntityPath) (*struct{}, error) {
	if err := h.store.DeleteUpdateConfig(ctx, in.EntityID); err != nil {
		return nil, mapErr(err)
	}

	h.notify()

	return nil, nil
}
