package updatemanager

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/lucaspopp0/hass-update-manager/update-manager/homeassistant"
	hamocks "github.com/lucaspopp0/hass-update-manager/update-manager/homeassistant/mocks"
	"github.com/lucaspopp0/hass-update-manager/update-manager/store"
	storemocks "github.com/lucaspopp0/hass-update-manager/update-manager/store/mocks"
	"github.com/lucaspopp0/hass-update-manager/update-manager/updatemanager/mocks"
)

type managerHarness struct {
	*manager
	MockHA    *hamocks.MockAPI
	MockStore *storemocks.MockStore
	MockClock *mocks.MockClock
}

func newManagerHarness(t *testing.T) *managerHarness {
	mockHA := hamocks.NewMockAPI(t)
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

var testWindow = store.MaintenanceWindow{Start: 17 * time.Hour, Duration: 2 * time.Hour}

// inWindow is inside the default test maintenance window (17:00 for 2h).
var inWindow = time.Date(2026, 12, 15, 17, 30, 0, 0, time.UTC)

func newTickHarness(t *testing.T, now time.Time) *managerHarness {
	h := newManagerHarness(t)
	h.MockStore = storemocks.NewMockStore(t)
	h.MockClock = mocks.NewMockClock(t)
	h.MockClock.EXPECT().Now().Return(now).Maybe()
	h.Config.Store = h.MockStore
	h.Config.Clock = h.MockClock
	h.availableUpdates = -1

	return h
}

// stubStore returns the store reads of one pass.
func (h *managerHarness) stubStore(configs []store.UpdateConfig, sightings []store.VersionSighting) {
	h.MockStore.EXPECT().ListUpdateConfigs(mock.Anything).Return(configs, nil)
	h.MockStore.EXPECT().GetDefaultMinAge(mock.Anything).Return("1d", nil)
	h.MockStore.EXPECT().GetDefaultInstallStyle(mock.Anything).Return(store.InstallWindow, nil)
	h.MockStore.EXPECT().ListVersionSightings(mock.Anything).Return(sightings, nil)
	h.MockStore.EXPECT().GetMaintenanceWindow(mock.Anything).Return(testWindow, nil).Maybe()
}

func pendingUpdate(id string) homeassistant.UpdateEntity {
	e := homeassistant.UpdateEntity{EntityID: id, State: "on"}
	e.Attributes.InstalledVersion = "1"
	e.Attributes.LatestVersion = "2"

	return e
}

func sighted(id string, at time.Time) store.VersionSighting {
	return store.VersionSighting{EntityID: id, Version: "2", FirstSeenAt: at}
}

func TestManagerTick(t *testing.T) {
	ctx := context.Background()
	old := inWindow.Add(-48 * time.Hour)

	sensor := func(count string) interface{} {
		return mock.MatchedBy(func(s homeassistant.EntityState[map[string]any]) bool {
			return s.EntityID == "sensor.updatemanager_available_updates" && s.State == count
		})
	}

	t.Run("holds back updates that have not soaked and counts all as available", func(t *testing.T) {
		h := newTickHarness(t, inWindow)
		h.MockHA.EXPECT().ListUpdates().Return([]homeassistant.UpdateEntity{pendingUpdate("update.a")}, nil)
		h.stubStore(nil, []store.VersionSighting{sighted("update.a", inWindow.Add(-time.Hour))})
		h.MockHA.EXPECT().PostState(sensor("1")).Return(nil)

		assert.False(t, h.tick(ctx))
		assert.Equal(t, 1, h.availableUpdates)
	})

	t.Run("does not install outside the maintenance window", func(t *testing.T) {
		h := newTickHarness(t, inWindow.Add(5*time.Hour))
		h.MockHA.EXPECT().ListUpdates().Return([]homeassistant.UpdateEntity{pendingUpdate("update.a")}, nil)
		h.stubStore(nil, []store.VersionSighting{sighted("update.a", old)})
		h.MockHA.EXPECT().PostState(sensor("1")).Return(nil)

		assert.False(t, h.tick(ctx))
	})

	t.Run("installs only eligible updates in the window, then restarts", func(t *testing.T) {
		h := newTickHarness(t, inWindow)
		h.MockHA.EXPECT().ListUpdates().Return([]homeassistant.UpdateEntity{
			pendingUpdate("update.ready"),
			pendingUpdate("update.soaking"),
			pendingUpdate("update.manual"),
		}, nil)
		h.stubStore(
			[]store.UpdateConfig{{EntityID: "update.manual", InstallStyle: store.InstallManual}},
			[]store.VersionSighting{
				sighted("update.ready", old),
				sighted("update.soaking", inWindow.Add(-time.Hour)),
				sighted("update.manual", old),
			},
		)
		h.MockHA.EXPECT().PostState(sensor("3")).Return(nil)

		var started atomic.Bool
		h.MockHA.EXPECT().InstallUpdates([]string{"update.ready"}).RunAndReturn(func([]string) error {
			started.Store(true)
			return nil
		})
		h.MockHA.EXPECT().GetUpdate("update.ready").RunAndReturn(func(string) (*homeassistant.UpdateEntity, error) {
			e := pendingUpdate("update.ready")

			// In progress on the first poll after the install call, done after.
			e.Attributes.InProgress = started.Swap(false)

			return &e, nil
		}).Maybe()
		h.MockHA.EXPECT().Restart().Return(nil)

		assert.True(t, h.tick(ctx))
	})

	t.Run("immediate updates install outside the window, windowed ones wait", func(t *testing.T) {
		h := newTickHarness(t, inWindow.Add(5*time.Hour))
		h.MockHA.EXPECT().ListUpdates().Return([]homeassistant.UpdateEntity{
			pendingUpdate("update.now"),
			pendingUpdate("update.later"),
			pendingUpdate("update.soaking"),
		}, nil)
		h.stubStore(
			[]store.UpdateConfig{
				{EntityID: "update.now", InstallStyle: store.InstallImmediate},
				{EntityID: "update.soaking", InstallStyle: store.InstallImmediate},
			},
			[]store.VersionSighting{
				sighted("update.now", old),
				sighted("update.later", old),
				sighted("update.soaking", inWindow),
			},
		)
		h.MockHA.EXPECT().PostState(sensor("3")).Return(nil)

		var started atomic.Bool
		h.MockHA.EXPECT().InstallUpdates([]string{"update.now"}).RunAndReturn(func([]string) error {
			started.Store(true)
			return nil
		})
		h.MockHA.EXPECT().GetUpdate("update.now").RunAndReturn(func(string) (*homeassistant.UpdateEntity, error) {
			e := pendingUpdate("update.now")
			e.Attributes.InProgress = started.Swap(false)

			return &e, nil
		}).Maybe()
		h.MockHA.EXPECT().Restart().Return(nil)

		assert.True(t, h.tick(ctx))
	})

	t.Run("a failed install is not retried until the retry delay", func(t *testing.T) {
		h := newTickHarness(t, inWindow)
		h.MockHA.EXPECT().ListUpdates().Return([]homeassistant.UpdateEntity{pendingUpdate("update.a")}, nil).Twice()
		h.MockStore.EXPECT().ListUpdateConfigs(mock.Anything).Return(nil, nil).Twice()
		h.MockStore.EXPECT().GetDefaultMinAge(mock.Anything).Return("1d", nil).Twice()
		h.MockStore.EXPECT().GetDefaultInstallStyle(mock.Anything).Return(store.InstallWindow, nil).Twice()
		h.MockStore.EXPECT().ListVersionSightings(mock.Anything).Return([]store.VersionSighting{sighted("update.a", old)}, nil).Twice()
		h.MockStore.EXPECT().GetMaintenanceWindow(mock.Anything).Return(testWindow, nil).Maybe()
		h.MockHA.EXPECT().PostState(sensor("1")).Return(nil).Once()
		h.MockHA.EXPECT().InstallUpdates([]string{"update.a"}).Return(errors.New("boom")).Once()

		assert.False(t, h.tick(ctx))
		assert.False(t, h.tick(ctx))
	})

	t.Run("entities already installing are left alone", func(t *testing.T) {
		h := newTickHarness(t, inWindow)
		busy := pendingUpdate("update.a")
		busy.Attributes.InProgress = true
		h.MockHA.EXPECT().ListUpdates().Return([]homeassistant.UpdateEntity{busy}, nil)
		h.stubStore(nil, []store.VersionSighting{sighted("update.a", old)})
		h.MockHA.EXPECT().PostState(mock.Anything).Return(nil)

		assert.False(t, h.tick(ctx))
	})

	t.Run("a listing error is logged, not fatal", func(t *testing.T) {
		h := newTickHarness(t, inWindow)
		h.MockHA.EXPECT().ListUpdates().Return(nil, errors.New("down"))

		assert.False(t, h.tick(ctx))
	})
}

func TestManagerRun(t *testing.T) {
	t.Run("returns when the context ends and survives errors", func(t *testing.T) {
		h := newTickHarness(t, inWindow)
		ctx, cancel := context.WithCancel(context.Background())

		h.MockHA.EXPECT().ListUpdates().Return(nil, errors.New("down"))
		h.MockClock.EXPECT().After(pollInterval).RunAndReturn(func(time.Duration) <-chan time.Time {
			cancel()
			return make(chan time.Time)
		})

		assert.ErrorIs(t, h.Run(ctx), context.Canceled)
	})
}

func TestNextInstallTime(t *testing.T) {
	at := func(h, m int) time.Time { return time.Date(2026, 12, 15, h, m, 0, 0, time.UTC) }

	cases := map[string]struct{ in, want time.Time }{
		"before the window waits for today's start": {at(9, 0), at(17, 0)},
		"inside the window is immediate":            {at(18, 0), at(18, 0)},
		"after the window waits for tomorrow":       {at(21, 0), at(17, 0).AddDate(0, 0, 1)},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, c.want, NextInstallTime(c.in, testWindow))
		})
	}
}

func TestInstallNow(t *testing.T) {
	entity := func(id, state string, inProgress bool) homeassistant.UpdateEntity {
		return homeassistant.UpdateEntity{
			EntityID:   id,
			State:      state,
			Attributes: homeassistant.UpdateAttributes{InProgress: inProgress},
		}
	}

	t.Run("installs an available update", func(t *testing.T) {
		h := newManagerHarness(t)
		h.MockHA.EXPECT().ListUpdates().Return([]homeassistant.UpdateEntity{entity("update.a", "on", false)}, nil)
		h.MockHA.EXPECT().InstallUpdates([]string{"update.a"}).Return(nil)

		assert.NoError(t, h.InstallNow(context.Background(), "update.a"))
	})

	t.Run("rejects an unknown entity", func(t *testing.T) {
		h := newManagerHarness(t)
		h.MockHA.EXPECT().ListUpdates().Return(nil, nil)

		assert.ErrorIs(t, h.InstallNow(context.Background(), "update.a"), ErrUpdateNotFound)
	})

	t.Run("rejects an entity with nothing to install", func(t *testing.T) {
		h := newManagerHarness(t)
		h.MockHA.EXPECT().ListUpdates().Return([]homeassistant.UpdateEntity{entity("update.a", "off", false)}, nil)

		assert.ErrorIs(t, h.InstallNow(context.Background(), "update.a"), ErrNoUpdateAvailable)
	})

	t.Run("rejects an install that is already running", func(t *testing.T) {
		h := newManagerHarness(t)
		h.MockHA.EXPECT().ListUpdates().Return([]homeassistant.UpdateEntity{entity("update.a", "on", true)}, nil)

		assert.ErrorIs(t, h.InstallNow(context.Background(), "update.a"), ErrInstallInProgress)
	})
}

func TestListUpdateStatusesSchedule(t *testing.T) {
	ctx := context.Background()
	now := inWindow.Add(5 * time.Hour)

	h := newTickHarness(t, now)
	h.MockHA.EXPECT().ListUpdates().Return([]homeassistant.UpdateEntity{
		pendingUpdate("update.now"),
		pendingUpdate("update.windowed"),
		pendingUpdate("update.manual"),
	}, nil)
	h.stubStore(
		[]store.UpdateConfig{
			{EntityID: "update.now", InstallStyle: store.InstallImmediate},
			{EntityID: "update.manual", InstallStyle: store.InstallManual},
		},
		[]store.VersionSighting{
			sighted("update.now", now.Add(-48*time.Hour)),
			sighted("update.windowed", now.Add(-48*time.Hour)),
			sighted("update.manual", now.Add(-48*time.Hour)),
		},
	)

	got, err := h.ListUpdateStatuses(ctx)
	require.NoError(t, err)
	require.Len(t, got, 3)

	assert.Equal(t, now, *got[0].ScheduledAt, "immediate is scheduled for now, outside the window")
	assert.Equal(t, NextInstallTime(now, testWindow), *got[1].ScheduledAt, "windowed waits for the window")
	assert.Nil(t, got[2].ScheduledAt, "manual is never scheduled")
}
