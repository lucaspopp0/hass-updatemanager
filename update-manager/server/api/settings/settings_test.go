package settings

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	ucmocks "github.com/lucaspopp0/hass-update-manager/update-manager/api/updateconfigs/mocks"
	"github.com/lucaspopp0/hass-update-manager/update-manager/store"
	"github.com/lucaspopp0/hass-update-manager/update-manager/store/mocks"
)

func validPut(cadence, minAge string) map[string]any {
	return map[string]any{
		"default_refresh_cadence":      cadence,
		"default_min_age":              minAge,
		"default_install_style":        "window",
		"maintenance_start":            "02:00",
		"maintenance_duration_minutes": 60,
	}
}

func TestSettings(t *testing.T) {
	t.Run("get returns the stored default", func(t *testing.T) {
		st := mocks.NewMockStore(t)
		st.EXPECT().GetDefaultRefreshCadence(mock.Anything).Return("6h", nil)
		st.EXPECT().GetDefaultMinAge(mock.Anything).Return("3d", nil)
		st.EXPECT().GetDefaultInstallStyle(mock.Anything).Return("immediate", nil)
		st.EXPECT().GetMaintenanceWindow(mock.Anything).Return(store.MaintenanceWindow{Start: 3*time.Hour + 5*time.Minute, Duration: 90 * time.Minute}, nil)

		_, api := humatest.New(t)
		Register(api, st, nil)

		resp := api.Get("/api/settings")
		require.Equal(t, http.StatusOK, resp.Code)

		var body Settings
		require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &body))
		assert.Equal(t, Settings{DefaultRefreshCadence: "6h", DefaultMinAge: "3d", DefaultInstallStyle: "immediate", MaintenanceStart: "03:05", MaintenanceDurationMinutes: 90}, body)
	})

	t.Run("put saves the default", func(t *testing.T) {
		st := mocks.NewMockStore(t)
		st.EXPECT().SetDefaultRefreshCadence(mock.Anything, "2d").Return(nil)
		st.EXPECT().SetDefaultMinAge(mock.Anything, "7d").Return(nil)
		st.EXPECT().SetDefaultInstallStyle(mock.Anything, "window").Return(nil)
		st.EXPECT().SetMaintenanceWindow(mock.Anything, store.MaintenanceWindow{Start: 2 * time.Hour, Duration: time.Hour}).Return(nil)

		notifier := ucmocks.NewMockNotifier(t)
		notifier.EXPECT().Notify().Return()

		_, api := humatest.New(t)
		Register(api, st, notifier)

		resp := api.Put("/api/settings", validPut("2d", "7d"))
		assert.Equal(t, http.StatusOK, resp.Code)
	})

	t.Run("put rejects an unknown min age", func(t *testing.T) {
		st := mocks.NewMockStore(t)

		_, api := humatest.New(t)
		Register(api, st, nil)

		resp := api.Put("/api/settings", validPut("1d", "2h"))
		assert.Equal(t, http.StatusUnprocessableEntity, resp.Code)
	})

	t.Run("put rejects an unknown install style", func(t *testing.T) {
		st := mocks.NewMockStore(t)

		_, api := humatest.New(t)
		Register(api, st, nil)

		body := validPut("1d", "1d")
		body["default_install_style"] = "sometimes"

		resp := api.Put("/api/settings", body)
		assert.Equal(t, http.StatusUnprocessableEntity, resp.Code)
	})

	t.Run("put rejects an unknown cadence", func(t *testing.T) {
		st := mocks.NewMockStore(t)

		_, api := humatest.New(t)
		Register(api, st, nil)

		resp := api.Put("/api/settings", validPut("5m", "1d"))
		assert.Equal(t, http.StatusUnprocessableEntity, resp.Code)
	})
}

func TestSettingsMaintenanceWindow(t *testing.T) {
	t.Run("put rejects a window that crosses midnight", func(t *testing.T) {
		st := mocks.NewMockStore(t)
		st.EXPECT().SetDefaultRefreshCadence(mock.Anything, mock.Anything).Return(nil).Maybe()
		st.EXPECT().SetDefaultMinAge(mock.Anything, mock.Anything).Return(nil).Maybe()
		st.EXPECT().SetDefaultInstallStyle(mock.Anything, mock.Anything).Return(nil).Maybe()

		_, api := humatest.New(t)
		Register(api, st, nil)

		body := validPut("1d", "1d")
		body["maintenance_start"] = "23:00"
		body["maintenance_duration_minutes"] = 120

		resp := api.Put("/api/settings", body)
		assert.Equal(t, http.StatusUnprocessableEntity, resp.Code)
	})
}
