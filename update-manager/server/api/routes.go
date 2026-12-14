package api

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/lucaspopp0/hass-update-manager/update-manager/api/listupdates"
	"github.com/lucaspopp0/hass-update-manager/update-manager/api/ping"
)

func (s *server) RegisterPing(api huma.API) {
	ping.Register(api)
}

func (s *server) RegisterListUpdates(api huma.API) {
	listupdates.Register(api, s.manager)
}
