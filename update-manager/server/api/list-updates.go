package api

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

type Update struct {
	EntityID         string `json:"entityId" doc:"Home Assistant update entity"`
	Name             string `json:"name"`
	InstalledVersion string `json:"installedVersion"`
	LatestVersion    string `json:"latestVersion"`
}

type ListUpdatesResponse struct {
	Body ListUpdatesResponseBody
}

type ListUpdatesResponseBody struct {
	Updates []Update `json:"updates" doc:"Updates that are currently available"`
}

func (s *server) RegisterListUpdates(api huma.API) {
	huma.Register(api, huma.Operation{
		Method:      http.MethodGet,
		OperationID: "list-updates",
		Path:        "/api/updates",
		Summary:     "List available updates",
	}, s.listUpdates)
}

func (s *server) listUpdates(ctx context.Context, request *struct{}) (*ListUpdatesResponse, error) {
	found, err := s.manager.CheckForUpdates()
	if err != nil {
		return nil, huma.Error502BadGateway("failed to check for updates", err)
	}

	updates := make([]Update, 0, len(found))
	for _, u := range found {
		updates = append(updates, Update{
			EntityID:         u.EntityID,
			Name:             u.Attributes.FriendlyName,
			InstalledVersion: u.Attributes.InstalledVersion,
			LatestVersion:    u.Attributes.LatestVersion,
		})
	}

	return &ListUpdatesResponse{Body: ListUpdatesResponseBody{Updates: updates}}, nil
}
