package updatemanager

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lucaspopp0/hass-update-manager/update-manager/homeassistant"
	"github.com/lucaspopp0/hass-update-manager/update-manager/homeassistant/mocks"
)

type managerHarness struct {
	*manager
	MockHA *mocks.MockAPI
}

func newManagerHarness(t *testing.T) *managerHarness {
	mockHA := mocks.NewMockAPI(t)
	return &managerHarness{
		manager: &manager{Config: Config{HomeAssistant: mockHA}},
		MockHA:  mockHA,
	}
}

func TestCheckForUpdates(t *testing.T) {
	t.Run("returns only entities with an update available", func(t *testing.T) {
		h := newManagerHarness(t)
		h.MockHA.EXPECT().ListUpdates().Return([]homeassistant.UpdateEntity{
			{EntityID: "update.a", State: "on"},
			{EntityID: "update.b", State: "off"},
		}, nil)

		got, err := h.CheckForUpdates()
		require.NoError(t, err)
		require.Len(t, got, 1)
		assert.Equal(t, "update.a", got[0].EntityID)
	})

	t.Run("propagates list errors", func(t *testing.T) {
		h := newManagerHarness(t)
		h.MockHA.EXPECT().ListUpdates().Return(nil, errors.New("boom"))

		_, err := h.CheckForUpdates()
		assert.Error(t, err)
	})
}
