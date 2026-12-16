package updateables

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/lucaspopp0/hass-update-manager/update-manager/api/updateables/mocks"
	"github.com/lucaspopp0/hass-update-manager/update-manager/autoinstall"
	"github.com/lucaspopp0/hass-update-manager/update-manager/homeassistant"
)

type harness struct {
	MockLister *mocks.MockLister
}

func newHarness(t *testing.T) *harness {
	return &harness{MockLister: mocks.NewMockLister(t)}
}

func TestList(t *testing.T) {
	t.Run("maps available updates", func(t *testing.T) {
		h := newHarness(t)
		eligibleAt := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
		h.MockLister.EXPECT().ListUpdateStatuses(mock.Anything).Return([]autoinstall.UpdateStatus{{
			UpdateEntity: homeassistant.UpdateEntity{
				EntityID: "update.core",
				State:    "on",
				Attributes: homeassistant.UpdateAttributes{
					FriendlyName:     "Core",
					InstalledVersion: "1.0",
					LatestVersion:    "1.1",
				},
			},
			Gate:       autoinstall.GateWaiting,
			EligibleAt: &eligibleAt,
		}}, nil)

		_, api := humatest.New(t)
		Register(api, h.MockLister)

		resp := api.Get("/api/updateables")
		require.Equal(t, http.StatusOK, resp.Code)

		var body ListUpdateablesResponseBody
		require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &body))
		assert.Equal(t, []Update{{
			EntityID:         "update.core",
			Name:             "Core",
			InstalledVersion: "1.0",
			LatestVersion:    "1.1",
			UpdateAvailable:  true,
			AutoInstall:      AutoInstall(autoinstall.GateWaiting),
			EligibleAt:       &eligibleAt,
		}}, body.Updates)
	})

	t.Run("returns bad gateway when the check fails", func(t *testing.T) {
		h := newHarness(t)
		h.MockLister.EXPECT().ListUpdateStatuses(mock.Anything).Return(nil, errors.New("boom"))

		_, api := humatest.New(t)
		Register(api, h.MockLister)

		resp := api.Get("/api/updateables")
		assert.Equal(t, http.StatusBadGateway, resp.Code)
	})
}
