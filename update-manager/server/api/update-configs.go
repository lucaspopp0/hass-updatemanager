package api

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/lucaspopp0/hass-update-manager/update-manager/api/updateconfigs"
)

func (s *server) RegisterUpdateConfigs(api huma.API) {
	updateconfigs.Register(api, s.store, s.notifier)
}
