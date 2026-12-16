package updateconfigs

import (
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/lucaspopp0/hass-update-manager/update-manager/api/updateconfigs/mocks"
	"github.com/lucaspopp0/hass-update-manager/update-manager/store"
	storemocks "github.com/lucaspopp0/hass-update-manager/update-manager/store/mocks"
)

type harness struct {
	MockStore    *storemocks.MockStore
	MockNotifier *mocks.MockNotifier
	API          humatest.TestAPI
}

func newHarness(t *testing.T) *harness {
	h := &harness{
		MockStore:    storemocks.NewMockStore(t),
		MockNotifier: mocks.NewMockNotifier(t),
	}

	_, h.API = humatest.New(t)
	Register(h.API, h.MockStore, h.MockNotifier)

	return h
}

func TestSoakFields(t *testing.T) {
	t.Run("create stores min age and install style, then notifies", func(t *testing.T) {
		h := newHarness(t)
		h.MockStore.EXPECT().CreateUpdateConfig(mock.Anything, store.UpdateConfig{
			EntityID: "update.a", RefreshCadence: "1h", MinAge: "3d", InstallStyle: "immediate",
		}).Return(nil)
		h.MockNotifier.EXPECT().Notify().Return()

		resp := h.API.Post("/api/update-configs", map[string]any{
			"entity_id": "update.a", "refresh_cadence": "1h", "min_age": "3d", "install_style": "immediate",
		})
		assert.Equal(t, http.StatusCreated, resp.Code)
	})

	t.Run("min age is optional", func(t *testing.T) {
		h := newHarness(t)
		h.MockStore.EXPECT().CreateUpdateConfig(mock.Anything, store.UpdateConfig{
			EntityID: "update.a", RefreshCadence: "1h",
		}).Return(nil)
		h.MockNotifier.EXPECT().Notify().Return()

		resp := h.API.Post("/api/update-configs", map[string]any{
			"entity_id": "update.a", "refresh_cadence": "1h",
		})
		assert.Equal(t, http.StatusCreated, resp.Code)
	})

	t.Run("cadence is optional", func(t *testing.T) {
		h := newHarness(t)
		h.MockStore.EXPECT().CreateUpdateConfig(mock.Anything, store.UpdateConfig{
			EntityID: "update.a", InstallStyle: "manual",
		}).Return(nil)
		h.MockNotifier.EXPECT().Notify().Return()

		resp := h.API.Post("/api/update-configs", map[string]any{"entity_id": "update.a", "install_style": "manual"})
		assert.Equal(t, http.StatusCreated, resp.Code)
	})

	t.Run("rejects an unknown min age", func(t *testing.T) {
		h := newHarness(t)

		resp := h.API.Post("/api/update-configs", map[string]any{
			"entity_id": "update.a", "refresh_cadence": "1h", "min_age": "2h",
		})
		assert.Equal(t, http.StatusUnprocessableEntity, resp.Code)
	})

	t.Run("update and delete notify", func(t *testing.T) {
		h := newHarness(t)
		h.MockStore.EXPECT().UpdateUpdateConfig(mock.Anything, store.UpdateConfig{
			EntityID: "update.a", RefreshCadence: "1d", MinAge: "none",
		}).Return(nil)
		h.MockStore.EXPECT().DeleteUpdateConfig(mock.Anything, "update.a").Return(nil)
		h.MockNotifier.EXPECT().Notify().Return().Twice()

		resp := h.API.Put("/api/update-configs/update.a", map[string]any{
			"refresh_cadence": "1d", "min_age": "none",
		})
		assert.Equal(t, http.StatusOK, resp.Code)

		resp = h.API.Delete("/api/update-configs/update.a")
		assert.Equal(t, http.StatusNoContent, resp.Code)
	})
}
