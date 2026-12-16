package api

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/lucaspopp0/hass-update-manager/update-manager/api/settings"
)

func (s *server) RegisterSettings(api huma.API) {
	settings.Register(api, s.store, s.notifier)
}
