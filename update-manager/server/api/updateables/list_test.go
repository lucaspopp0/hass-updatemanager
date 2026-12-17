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
	"github.com/lucaspopp0/hass-update-manager/update-manager/updatemanager"
)

type harness struct {
	MockLister *mocks.MockService
}

func newHarness(t *testing.T) *harness {
	return &harness{MockLister: mocks.NewMockService(t)}
}

func TestList(t *testing.T) {
	t.Run("maps available updates", func(t *testing.T) {
		h := newHarness(t)
		eligibleAt := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
		scheduledAt := time.Date(2026, 12, 15, 17, 0, 0, 0, time.UTC)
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
			Gate:        autoinstall.GateWaiting,
			EligibleAt:  &eligibleAt,
			ScheduledAt: &scheduledAt,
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
			ScheduledAt:      &scheduledAt,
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

func TestInstall(t *testing.T) {
	cases := map[string]struct {
		err  error
		want int
	}{
		"accepted":        {nil, http.StatusAccepted},
		"unknown entity":  {updatemanager.ErrUpdateNotFound, http.StatusNotFound},
		"nothing to do":   {updatemanager.ErrNoUpdateAvailable, http.StatusConflict},
		"already running": {updatemanager.ErrInstallInProgress, http.StatusConflict},
		"home assistant":  {errors.New("boom"), http.StatusBadGateway},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			h.MockLister.EXPECT().InstallNow(mock.Anything, "update.core").Return(c.err)

			_, api := humatest.New(t)
			Register(api, h.MockLister)

			resp := api.Post("/api/updateables/update.core/install")
			assert.Equal(t, c.want, resp.Code)
		})
	}
}

func TestProgress(t *testing.T) {
	pct := func(f float64) *float64 { return &f }
	intp := func(i int) *int { return &i }

	for name, tc := range map[string]struct {
		attrs homeassistant.UpdateAttributes
		want  *int
	}{
		"installing with percentage": {homeassistant.UpdateAttributes{InProgress: true, UpdatePercentage: pct(42.6)}, intp(43)},
		"installing, unknown":        {homeassistant.UpdateAttributes{InProgress: true}, nil},
		"stale percentage ignored":   {homeassistant.UpdateAttributes{UpdatePercentage: pct(50)}, nil},
		"clamped":                    {homeassistant.UpdateAttributes{InProgress: true, UpdatePercentage: pct(120)}, intp(100)},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, progress(tc.attrs))
		})
	}
}
