// Package autoinstall decides which pending updates may be installed
// automatically.
package autoinstall

import (
	"fmt"
	"strconv"
	"time"

	"github.com/lucaspopp0/hass-update-manager/update-manager/homeassistant"
	"github.com/lucaspopp0/hass-update-manager/update-manager/store"
)

// GateState says whether an update may be installed automatically.
type GateState string

const (
	// GateNone means there is no update to install.
	GateNone GateState = "none"

	// GateEligible means the update may be installed automatically: in the next
	// maintenance window, or right away for the immediate install style.
	GateEligible GateState = "eligible"

	// GateWaiting means the latest version has not soaked for long enough yet.
	GateWaiting GateState = "waiting"

	// GateManual means the entity's install style is manual: it is never
	// installed automatically.
	GateManual GateState = "manual"
)

// MinAgeNone disables the soak.
const MinAgeNone = "none"

// UpdateStatus is an update entity with its automatic installation state.
type UpdateStatus struct {
	homeassistant.UpdateEntity

	Gate GateState

	// InstallStyle is the entity's effective install style (its own or the
	// default).
	InstallStyle string

	// EligibleAt is when a waiting update becomes eligible. Nil when the
	// latest version has not been seen by the scheduler yet.
	EligibleAt *time.Time

	// ScheduledAt is when the update is expected to be installed: the first
	// maintenance window at or after it becomes eligible. Nil for updates that
	// will not be installed automatically (none, manual, not yet seen). Set by
	// the manager, which knows the maintenance window.
	ScheduledAt *time.Time
}

// Evaluate computes the gate state of every update. The soak is keyed on the
// entity's current latest version, so a newer release restarts the wait. See
// docs/update-delay-options.md.
func Evaluate(now time.Time, updates []homeassistant.UpdateEntity, configs []store.UpdateConfig, defaultMinAge, defaultInstallStyle string, sightings []store.VersionSighting) []UpdateStatus {
	cfgs := map[string]store.UpdateConfig{}
	for _, c := range configs {
		cfgs[c.EntityID] = c
	}

	type key struct{ entity, version string }

	seen := map[key]time.Time{}
	for _, s := range sightings {
		seen[key{s.EntityID, s.Version}] = s.FirstSeenAt
	}

	out := make([]UpdateStatus, 0, len(updates))

	for _, u := range updates {
		cfg := cfgs[u.EntityID]

		style := cfg.InstallStyle
		if style == "" {
			style = defaultInstallStyle
		}

		st := UpdateStatus{UpdateEntity: u, Gate: GateNone, InstallStyle: style}
		out = append(out, st)

		if !u.UpdateAvailable() {
			continue
		}

		last := &out[len(out)-1]

		if style == store.InstallManual {
			last.Gate = GateManual
			continue
		}

		minAge := cfg.MinAge
		if minAge == "" {
			minAge = defaultMinAge
		}

		if minAge == MinAgeNone {
			last.Gate = GateEligible
			continue
		}

		d, err := ParseDuration(minAge)
		if err != nil {
			// A malformed value must never cause an early install.
			d, _ = ParseDuration(store.DefaultMinAge)
		}

		first, ok := seen[key{u.EntityID, u.Attributes.LatestVersion}]
		if !ok {
			last.Gate = GateWaiting
			continue
		}

		at := first.Add(d)
		last.EligibleAt = &at

		if now.Before(at) {
			last.Gate = GateWaiting
		} else {
			last.Gate = GateEligible
		}
	}

	return out
}

// ParseDuration parses values like "15m", "6h" and "2d".
func ParseDuration(c string) (time.Duration, error) {
	if len(c) < 2 {
		return 0, fmt.Errorf("invalid duration %q", c)
	}

	n, err := strconv.Atoi(c[:len(c)-1])
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("invalid duration %q", c)
	}

	switch c[len(c)-1] {
	case 'm':
		return time.Duration(n) * time.Minute, nil
	case 'h':
		return time.Duration(n) * time.Hour, nil
	case 'd':
		return time.Duration(n) * 24 * time.Hour, nil
	}

	return 0, fmt.Errorf("invalid duration %q", c)
}
