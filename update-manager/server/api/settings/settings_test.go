package settings

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	ucmocks "github.com/lucaspopp0/hass-update-manager/update-manager/api/updateconfigs/mocks"
	"github.com/lucaspopp0/hass-update-manager/update-manager/store/mocks"
)

func TestSettings(t *testing.T) {
	t.Run("get returns the stored default", func(t *testing.T) {
		st := mocks.NewMockStore(t)
		st.EXPECT().GetDefaultRefreshCadence(mock.Anything).Return("6h", nil)
		st.EXPECT().GetDefaultMinAge(mock.Anything).Return("3d", nil)

		_, api := humatest.New(t)
		Register(api, st, nil)

		resp := api.Get("/api/settings")
		require.Equal(t, http.StatusOK, resp.Code)

		var body Settings
		require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &body))
		assert.Equal(t, Settings{DefaultRefreshCadence: "6h", DefaultMinAge: "3d"}, body)
	})

	t.Run("put saves the default", func(t *testing.T) {
		st := mocks.NewMockStore(t)
		st.EXPECT().SetDefaultRefreshCadence(mock.Anything, "2d").Return(nil)
		st.EXPECT().SetDefaultMinAge(mock.Anything, "7d").Return(nil)

		notifier := ucmocks.NewMockNotifier(t)
		notifier.EXPECT().Notify().Return()

		_, api := humatest.New(t)
		Register(api, st, notifier)

		resp := api.Put("/api/settings", map[string]any{"default_refresh_cadence": "2d", "default_min_age": "7d"})
		assert.Equal(t, http.StatusOK, resp.Code)
	})

	t.Run("put rejects an unknown min age", func(t *testing.T) {
		st := mocks.NewMockStore(t)

		_, api := humatest.New(t)
		Register(api, st, nil)

		resp := api.Put("/api/settings", map[string]any{"default_refresh_cadence": "1d", "default_min_age": "2h"})
		assert.Equal(t, http.StatusUnprocessableEntity, resp.Code)
	})

	t.Run("put rejects an unknown cadence", func(t *testing.T) {
		st := mocks.NewMockStore(t)

		_, api := humatest.New(t)
		Register(api, st, nil)

		resp := api.Put("/api/settings", map[string]any{"default_refresh_cadence": "5m", "default_min_age": "1d"})
		assert.Equal(t, http.StatusUnprocessableEntity, resp.Code)
	})
}
