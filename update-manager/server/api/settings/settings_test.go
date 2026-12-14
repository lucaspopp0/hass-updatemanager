package settings

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/lucaspopp0/hass-update-manager/update-manager/store/mocks"
)

func TestSettings(t *testing.T) {
	t.Run("get returns the stored default", func(t *testing.T) {
		st := mocks.NewMockStore(t)
		st.EXPECT().GetDefaultRefreshCadence(mock.Anything).Return("6h", nil)

		_, api := humatest.New(t)
		Register(api, st)

		resp := api.Get("/api/settings")
		require.Equal(t, http.StatusOK, resp.Code)

		var body Settings
		require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &body))
		assert.Equal(t, Settings{DefaultRefreshCadence: "6h"}, body)
	})

	t.Run("put saves the default", func(t *testing.T) {
		st := mocks.NewMockStore(t)
		st.EXPECT().SetDefaultRefreshCadence(mock.Anything, "2d").Return(nil)

		_, api := humatest.New(t)
		Register(api, st)

		resp := api.Put("/api/settings", map[string]any{"default_refresh_cadence": "2d"})
		assert.Equal(t, http.StatusOK, resp.Code)
	})

	t.Run("put rejects an unknown cadence", func(t *testing.T) {
		st := mocks.NewMockStore(t)

		_, api := humatest.New(t)
		Register(api, st)

		resp := api.Put("/api/settings", map[string]any{"default_refresh_cadence": "5m"})
		assert.Equal(t, http.StatusUnprocessableEntity, resp.Code)
	})
}
