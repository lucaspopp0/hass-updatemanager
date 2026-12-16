package autoinstall

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lucaspopp0/hass-update-manager/update-manager/homeassistant"
	"github.com/lucaspopp0/hass-update-manager/update-manager/store"
)

var now = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

func entity(id, state, latest string) homeassistant.UpdateEntity {
	e := homeassistant.UpdateEntity{EntityID: id, State: state}
	e.Attributes.InstalledVersion = "1"
	e.Attributes.LatestVersion = latest

	return e
}

func TestEvaluate(t *testing.T) {
	seen := func(ago time.Duration) []store.VersionSighting {
		return []store.VersionSighting{{EntityID: "update.a", Version: "2", FirstSeenAt: now.Add(-ago)}}
	}

	tests := map[string]struct {
		state        string
		configs      []store.UpdateConfig
		defaultAge   string
		defaultStyle string
		sightings    []store.VersionSighting
		want         GateState
		eligibleAt   *time.Time
	}{
		"no update available": {
			state: "off", defaultAge: "1d", want: GateNone,
		},
		"soaked past the default": {
			state: "on", defaultAge: "1d", sightings: seen(25 * time.Hour), want: GateEligible,
			eligibleAt: ptr(now.Add(-time.Hour)),
		},
		"exactly at the soak": {
			state: "on", defaultAge: "1d", sightings: seen(24 * time.Hour), want: GateEligible,
			eligibleAt: ptr(now),
		},
		"still soaking": {
			state: "on", defaultAge: "1d", sightings: seen(23 * time.Hour), want: GateWaiting,
			eligibleAt: ptr(now.Add(time.Hour)),
		},
		"never seen waits": {
			state: "on", defaultAge: "1d", want: GateWaiting,
		},
		"only an older version was seen": {
			state: "on", defaultAge: "1d",
			sightings: []store.VersionSighting{{EntityID: "update.a", Version: "1.5", FirstSeenAt: now.Add(-72 * time.Hour)}},
			want:      GateWaiting,
		},
		"default none installs at once": {
			state: "on", defaultAge: "none", want: GateEligible,
		},
		"override beats the default": {
			state: "on", defaultAge: "none", sightings: seen(time.Hour),
			configs: []store.UpdateConfig{{EntityID: "update.a", MinAge: "3d"}},
			want:    GateWaiting, eligibleAt: ptr(now.Add(71 * time.Hour)),
		},
		"override none beats the default": {
			state: "on", defaultAge: "7d",
			configs: []store.UpdateConfig{{EntityID: "update.a", MinAge: "none"}},
			want:    GateEligible,
		},
		"manual wins over everything": {
			state: "on", defaultAge: "none", sightings: seen(30 * 24 * time.Hour),
			configs: []store.UpdateConfig{{EntityID: "update.a", InstallStyle: store.InstallManual}},
			want:    GateManual,
		},
		"a manual default applies to entities without their own style": {
			state: "on", defaultAge: "none", defaultStyle: store.InstallManual,
			want: GateManual,
		},
		"an entity style overrides a manual default": {
			state: "on", defaultAge: "none", defaultStyle: store.InstallManual,
			configs: []store.UpdateConfig{{EntityID: "update.a", InstallStyle: store.InstallWindow}},
			want:    GateEligible,
		},
		"immediate still waits for the soak": {
			state: "on", defaultAge: "1d", sightings: seen(time.Hour),
			configs: []store.UpdateConfig{{EntityID: "update.a", InstallStyle: store.InstallImmediate}},
			want:    GateWaiting, eligibleAt: ptr(now.Add(23 * time.Hour)),
		},
		"immediate is eligible once soaked": {
			state: "on", defaultAge: "1d", sightings: seen(48 * time.Hour),
			configs: []store.UpdateConfig{{EntityID: "update.a", InstallStyle: store.InstallImmediate}},
			want:    GateEligible, eligibleAt: ptr(now.Add(-24 * time.Hour)),
		},
		"a malformed soak falls back to the default length": {
			state: "on", defaultAge: "bogus", sightings: seen(time.Hour), want: GateWaiting,
			eligibleAt: ptr(now.Add(23 * time.Hour)),
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got := Evaluate(now, []homeassistant.UpdateEntity{entity("update.a", tc.state, "2")}, tc.configs, tc.defaultAge, cmpStyle(tc.defaultStyle), tc.sightings)

			require.Len(t, got, 1)
			assert.Equal(t, tc.want, got[0].Gate)
			assert.Equal(t, tc.eligibleAt, got[0].EligibleAt)
		})
	}

	t.Run("a new release restarts the wait", func(t *testing.T) {
		sightings := []store.VersionSighting{
			{EntityID: "update.a", Version: "2", FirstSeenAt: now.Add(-48 * time.Hour)},
			{EntityID: "update.a", Version: "3", FirstSeenAt: now.Add(-time.Hour)},
		}

		got := Evaluate(now, []homeassistant.UpdateEntity{entity("update.a", "on", "3")}, nil, "1d", store.InstallWindow, sightings)
		assert.Equal(t, GateWaiting, got[0].Gate)
	})
}

func TestParseDuration(t *testing.T) {
	d, err := ParseDuration("14d")
	require.NoError(t, err)
	assert.Equal(t, 14*24*time.Hour, d)

	_, err = ParseDuration("x")
	assert.Error(t, err)
}

func ptr(t time.Time) *time.Time { return &t }

func cmpStyle(s string) string {
	if s == "" {
		return store.InstallWindow
	}

	return s
}
