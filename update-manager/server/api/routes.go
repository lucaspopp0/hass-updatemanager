package api

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/lucaspopp0/hass-update-manager/update-manager/api/ping"
	"github.com/lucaspopp0/hass-update-manager/update-manager/api/updateables"
)

func (s *server) RegisterPing(api huma.API) {
	ping.Register(api)
}

func (s *server) RegisterUpdateables(api huma.API) {
	updateables.Register(api, s.manager)
}
