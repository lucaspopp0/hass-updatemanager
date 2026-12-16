package updatemanager

import (
	"context"
	"errors"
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

var t0 = time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)

type schedulerHarness struct {
	*scheduler
	MockHA    *hamocks.MockAPI
	MockStore *storemocks.MockStore
	MockClock *mocks.MockClock

	now time.Time
}

func newSchedulerHarness(t *testing.T) *schedulerHarness {
	h := &schedulerHarness{
		MockHA:    hamocks.NewMockAPI(t),
		MockStore: storemocks.NewMockStore(t),
		MockClock: mocks.NewMockClock(t),
		now:       t0,
	}

	h.MockStore.EXPECT().RecordVersionSightings(mock.Anything, mock.Anything, mock.Anything).Return(nil).Maybe()
	h.MockClock.EXPECT().Now().RunAndReturn(func() time.Time { return h.now }).Maybe()

	h.scheduler = NewScheduler(SchedulerConfig{
		HomeAssistant: h.MockHA,
		Store:         h.MockStore,
		Clock:         h.MockClock,
	}).(*scheduler)
	h.jitter = func() float64 { return 0.5 }

	return h
}

// setup stubs the store reads of a tick.
func (h *schedulerHarness) setup(configs []store.UpdateConfig, def string, checks []store.UpdateCheck) {
	h.MockStore.EXPECT().ListUpdateConfigs(mock.Anything).Return(configs, nil)
	h.MockStore.EXPECT().GetDefaultRefreshCadence(mock.Anything).Return(def, nil)
	h.MockStore.EXPECT().ListUpdateChecks(mock.Anything).Return(checks, nil)
}

func entities(ids ...string) []homeassistant.UpdateEntity {
	out := make([]homeassistant.UpdateEntity, len(ids))
	for i, id := range ids {
		out[i] = homeassistant.UpdateEntity{EntityID: id}
	}

	return out
}

func TestTick(t *testing.T) {
	ctx := context.Background()

	t.Run("checks a never-checked entity", func(t *testing.T) {
		h := newSchedulerHarness(t)
		h.setup(nil, "1d", nil)
		h.MockHA.EXPECT().ListUpdates().Return(entities("update.a"), nil)
		h.MockHA.EXPECT().CheckForUpdates([]string{"update.a"}).Return(nil)
		h.MockStore.EXPECT().RecordUpdateChecks(mock.Anything, []store.UpdateCheck{
			{EntityID: "update.a", LastCheckedAt: t0},
		}).Return(nil)

		require.NoError(t, h.Tick(ctx))
	})

	t.Run("due time", func(t *testing.T) {
		tests := map[string]struct {
			sinceCheck time.Duration
			due        bool
		}{
			"before cadence": {sinceCheck: 23*time.Hour + 59*time.Minute, due: false},
			"exactly at":     {sinceCheck: 24 * time.Hour, due: true},
			"after":          {sinceCheck: 25 * time.Hour, due: true},
		}

		for name, tc := range tests {
			t.Run(name, func(t *testing.T) {
				h := newSchedulerHarness(t)
				h.setup(nil, "1d", []store.UpdateCheck{
					{EntityID: "update.a", LastCheckedAt: t0.Add(-tc.sinceCheck)},
				})
				h.MockHA.EXPECT().ListUpdates().Return(entities("update.a"), nil)

				if tc.due {
					h.MockHA.EXPECT().CheckForUpdates([]string{"update.a"}).Return(nil)
					h.MockStore.EXPECT().RecordUpdateChecks(mock.Anything, mock.Anything).Return(nil)
				}

				require.NoError(t, h.Tick(ctx))
			})
		}
	})

	t.Run("override beats the default", func(t *testing.T) {
		h := newSchedulerHarness(t)
		h.setup(
			[]store.UpdateConfig{{EntityID: "update.a", RefreshCadence: "1m"}},
			"1d",
			[]store.UpdateCheck{
				{EntityID: "update.a", LastCheckedAt: t0.Add(-time.Minute)},
				{EntityID: "update.b", LastCheckedAt: t0.Add(-time.Minute)},
			},
		)
		h.MockHA.EXPECT().ListUpdates().Return(entities("update.a", "update.b"), nil)
		h.MockHA.EXPECT().CheckForUpdates([]string{"update.a"}).Return(nil)
		h.MockStore.EXPECT().RecordUpdateChecks(mock.Anything, mock.Anything).Return(nil)

		require.NoError(t, h.Tick(ctx))
	})

	t.Run("a config without a cadence uses the default", func(t *testing.T) {
		h := newSchedulerHarness(t)
		h.setup(
			[]store.UpdateConfig{{EntityID: "update.a", InstallStyle: store.InstallManual}},
			"1d",
			[]store.UpdateCheck{{EntityID: "update.a", LastCheckedAt: t0.Add(-time.Hour)}},
		)
		h.MockHA.EXPECT().ListUpdates().Return(entities("update.a"), nil)

		require.NoError(t, h.Tick(ctx))
	})

	t.Run("skips in-progress entities", func(t *testing.T) {
		h := newSchedulerHarness(t)
		h.setup(nil, "1d", nil)

		busy := entities("update.a")
		busy[0].Attributes.InProgress = true
		h.MockHA.EXPECT().ListUpdates().Return(busy, nil)

		require.NoError(t, h.Tick(ctx))
	})

	t.Run("sends one chunk per tick, most overdue first", func(t *testing.T) {
		h := newSchedulerHarness(t)
		h.setup(nil, "1d", nil)

		ids := make([]string, 45)
		for i := range ids {
			ids[i] = "update." + string(rune('a'+i/26)) + string(rune('a'+i%26))
		}

		h.MockHA.EXPECT().ListUpdates().Return(entities(ids...), nil)
		h.MockHA.EXPECT().CheckForUpdates(ids[:maxChunk]).Return(nil)
		h.MockStore.EXPECT().RecordUpdateChecks(mock.Anything, mock.MatchedBy(func(c []store.UpdateCheck) bool {
			return len(c) == maxChunk
		})).Return(nil)

		require.NoError(t, h.Tick(ctx))
	})

	t.Run("failed batch is retried per entity and errors recorded", func(t *testing.T) {
		h := newSchedulerHarness(t)
		h.setup(nil, "1d", []store.UpdateCheck{
			{EntityID: "update.b", LastCheckedAt: t0.Add(-48 * time.Hour), FailureCount: 1},
		})
		h.MockHA.EXPECT().ListUpdates().Return(entities("update.a", "update.b"), nil)

		bad := &homeassistant.HTTPError{StatusCode: 400, Body: "nope"}
		h.MockHA.EXPECT().CheckForUpdates([]string{"update.a", "update.b"}).Return(bad)
		h.MockHA.EXPECT().CheckForUpdates([]string{"update.a"}).Return(nil)
		h.MockHA.EXPECT().CheckForUpdates([]string{"update.b"}).Return(bad)
		h.MockStore.EXPECT().RecordUpdateChecks(mock.Anything, []store.UpdateCheck{
			{EntityID: "update.a", LastCheckedAt: t0},
			{EntityID: "update.b", LastCheckedAt: t0, LastError: bad.Error(), FailureCount: 2},
		}).Return(nil)

		require.NoError(t, h.Tick(ctx))
	})

	t.Run("failed entity retries before its cadence", func(t *testing.T) {
		h := newSchedulerHarness(t)
		h.setup(nil, "1d", []store.UpdateCheck{
			{EntityID: "update.a", LastCheckedAt: t0.Add(-time.Minute), FailureCount: 1},
		})
		h.MockHA.EXPECT().ListUpdates().Return(entities("update.a"), nil)
		h.MockHA.EXPECT().CheckForUpdates([]string{"update.a"}).Return(nil)
		h.MockStore.EXPECT().RecordUpdateChecks(mock.Anything, []store.UpdateCheck{
			{EntityID: "update.a", LastCheckedAt: t0},
		}).Return(nil)

		require.NoError(t, h.Tick(ctx))
	})

	t.Run("unavailable Home Assistant records nothing and backs off", func(t *testing.T) {
		h := newSchedulerHarness(t)
		h.setup(nil, "1d", nil)
		h.MockHA.EXPECT().ListUpdates().Return(entities("update.a"), nil)
		h.MockHA.EXPECT().CheckForUpdates([]string{"update.a"}).Return(errors.New("connection refused")).Once()

		require.Error(t, h.Tick(ctx))
		assert.True(t, h.backoffUntil.After(t0))

		// During the backoff a tick does nothing at all.
		require.NoError(t, h.Tick(ctx))

		// After it, a successful listing resets the backoff.
		h.now = h.backoffUntil
		h.setup(nil, "1d", nil)
		h.MockHA.EXPECT().CheckForUpdates([]string{"update.a"}).Return(nil)
		h.MockStore.EXPECT().RecordUpdateChecks(mock.Anything, mock.Anything).Return(nil)
		require.NoError(t, h.Tick(ctx))
		assert.True(t, h.backoffUntil.IsZero())
	})

	t.Run("listing failure backs off", func(t *testing.T) {
		h := newSchedulerHarness(t)
		h.setup(nil, "1d", nil)
		h.MockHA.EXPECT().ListUpdates().Return(nil, errors.New("503"))

		require.Error(t, h.Tick(ctx))
		assert.True(t, h.backoffUntil.After(t0))
	})

	t.Run("cadence change applies on the next tick", func(t *testing.T) {
		h := newSchedulerHarness(t)
		checks := []store.UpdateCheck{{EntityID: "update.a", LastCheckedAt: t0.Add(-time.Hour)}}
		h.MockHA.EXPECT().ListUpdates().Return(entities("update.a"), nil)

		h.MockStore.EXPECT().ListUpdateChecks(mock.Anything).Return(checks, nil)
		h.MockStore.EXPECT().GetDefaultRefreshCadence(mock.Anything).Return("1d", nil).Once()
		h.MockStore.EXPECT().ListUpdateConfigs(mock.Anything).Return(nil, nil).Once()
		require.NoError(t, h.Tick(ctx))

		h.MockStore.EXPECT().GetDefaultRefreshCadence(mock.Anything).Return("30m", nil).Once()
		h.MockStore.EXPECT().ListUpdateConfigs(mock.Anything).Return(nil, nil).Once()
		h.MockHA.EXPECT().CheckForUpdates([]string{"update.a"}).Return(nil)
		h.MockStore.EXPECT().RecordUpdateChecks(mock.Anything, mock.Anything).Return(nil)
		require.NoError(t, h.Tick(ctx))
	})
}

func TestRecordSightings(t *testing.T) {
	ctx := context.Background()

	pending := func(id, installed, latest string) homeassistant.UpdateEntity {
		e := homeassistant.UpdateEntity{EntityID: id}
		e.Attributes.InstalledVersion = installed
		e.Attributes.LatestVersion = latest

		return e
	}

	t.Run("records only pending versions", func(t *testing.T) {
		h := newSchedulerHarness(t)
		h.MockStore.ExpectedCalls = nil
		h.MockStore.EXPECT().RecordVersionSightings(mock.Anything, t0, []store.VersionSighting{
			{EntityID: "update.a", Version: "2"},
		}).Return(nil).Once()

		h.recordSightings(ctx, []homeassistant.UpdateEntity{
			pending("update.a", "1", "2"),
			pending("update.b", "5", "5"),
			pending("update.c", "5", ""),
		})
	})

	t.Run("a store failure is not fatal", func(t *testing.T) {
		h := newSchedulerHarness(t)
		h.MockStore.ExpectedCalls = nil
		h.MockStore.EXPECT().RecordVersionSightings(mock.Anything, t0, mock.Anything).Return(errors.New("db down")).Once()

		h.recordSightings(ctx, nil)
	})

	t.Run("a listing records sightings", func(t *testing.T) {
		h := newSchedulerHarness(t)
		h.MockStore.ExpectedCalls = nil
		h.MockHA.EXPECT().ListUpdates().Return([]homeassistant.UpdateEntity{pending("update.a", "1", "2")}, nil)
		h.MockStore.EXPECT().RecordVersionSightings(mock.Anything, t0, []store.VersionSighting{
			{EntityID: "update.a", Version: "2"},
		}).Return(nil).Once()

		require.NoError(t, h.refreshEntities(ctx))
	})
}

func TestParseCadence(t *testing.T) {
	tests := map[string]struct {
		in   string
		want time.Duration
		err  bool
	}{
		"minutes": {in: "15m", want: 15 * time.Minute},
		"hours":   {in: "3h", want: 3 * time.Hour},
		"days":    {in: "7d", want: 7 * 24 * time.Hour},
		"bad":     {in: "x", err: true},
		"unit":    {in: "5w", err: true},
		"zero":    {in: "0m", err: true},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := ParseCadence(tc.in)
			if tc.err {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestRun(t *testing.T) {
	t.Run("returns when the context is cancelled", func(t *testing.T) {
		h := newSchedulerHarness(t)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		h.MockClock.EXPECT().After(mock.Anything).Return(make(chan time.Time)).Maybe()

		assert.ErrorIs(t, h.Run(ctx), context.Canceled)
	})

	t.Run("keeps running after a failed tick", func(t *testing.T) {
		h := newSchedulerHarness(t)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		fire := make(chan time.Time, 1)
		fire <- t0
		h.MockClock.EXPECT().After(mock.Anything).Return((<-chan time.Time)(fire))

		h.MockStore.EXPECT().ListUpdateConfigs(mock.Anything).RunAndReturn(
			func(context.Context) ([]store.UpdateConfig, error) {
				cancel()
				return nil, errors.New("db down")
			})

		assert.ErrorIs(t, h.Run(ctx), context.Canceled)
	})
}
