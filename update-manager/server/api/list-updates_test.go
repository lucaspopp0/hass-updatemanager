package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lucaspopp0/hass-update-manager/update-manager/homeassistant"
	"github.com/lucaspopp0/hass-update-manager/update-manager/updatemanager/mocks"
)

type serverHarness struct {
	*server
	MockManager *mocks.MockManager
}

func newServerHarness(t *testing.T) *serverHarness {
	mockManager := mocks.NewMockManager(t)
	return &serverHarness{
		server:      &server{manager: mockManager},
		MockManager: mockManager,
	}
}

func TestListUpdates(t *testing.T) {
	t.Run("maps available updates", func(t *testing.T) {
		h := newServerHarness(t)
		h.MockManager.EXPECT().CheckForUpdates().Return([]homeassistant.UpdateEntity{{
			EntityID: "update.core",
			State:    "on",
			Attributes: homeassistant.UpdateAttributes{
				FriendlyName:     "Core",
				InstalledVersion: "1.0",
				LatestVersion:    "1.1",
			},
		}}, nil)

		_, api := humatest.New(t)
		h.RegisterListUpdates(api)

		resp := api.Get("/api/updates")
		require.Equal(t, http.StatusOK, resp.Code)

		var body ListUpdatesResponseBody
		require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &body))
		assert.Equal(t, []Update{{
			EntityID:         "update.core",
			Name:             "Core",
			InstalledVersion: "1.0",
			LatestVersion:    "1.1",
		}}, body.Updates)
	})

	t.Run("returns bad gateway when the check fails", func(t *testing.T) {
		h := newServerHarness(t)
		h.MockManager.EXPECT().CheckForUpdates().Return(nil, errors.New("boom"))

		_, api := humatest.New(t)
		h.RegisterListUpdates(api)

		resp := api.Get("/api/updates")
		assert.Equal(t, http.StatusBadGateway, resp.Code)
	})
}
