package updateconfigs

import "context"

type ListUpdateConfigsResponseBody struct {
	UpdateConfigs []UpdateConfig `json:"update_configs"`
}

type listResponse struct {
	Body ListUpdateConfigsResponseBody
}

func (h *handlers) list(ctx context.Context, _ *struct{}) (*listResponse, error) {
	configs, err := h.store.ListUpdateConfigs(ctx)
	if err != nil {
		return nil, err
	}

	resp := &listResponse{}
	resp.Body.UpdateConfigs = make([]UpdateConfig, 0, len(configs))

	for _, c := range configs {
		resp.Body.UpdateConfigs = append(resp.Body.UpdateConfigs, fromStore(c))
	}

	return resp, nil
}
