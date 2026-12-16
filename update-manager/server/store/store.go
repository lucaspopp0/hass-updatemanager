// Package store persists the add-on's state in a SQLite database.
package store

import (
	"context"
	"errors"
	"time"
)

var (
	ErrUpdateConfigNotFound = errors.New("update config not found")
	ErrUpdateConfigExists   = errors.New("update config already exists")
)

// UpdateConfig is the stored configuration for one updateable entity.
type UpdateConfig struct {
	EntityID       string
	RefreshCadence string

	// MinAge is how long a version must have been seen before it is installed
	// automatically. Empty means use the default.
	MinAge string

	// InstallStyle is when an eligible update is installed. Empty means use the
	// default.
	InstallStyle string
}

// VersionSighting records that a version of an entity was seen.
type VersionSighting struct {
	EntityID    string
	Version     string
	FirstSeenAt time.Time
}

// UpdateCheck is the recorded outcome of the latest check request for an entity.
type UpdateCheck struct {
	EntityID      string
	LastCheckedAt time.Time
	// LastError is empty after a successful check.
	LastError    string
	FailureCount int
}

// DefaultRefreshCadence is used when no default has been saved.
const DefaultRefreshCadence = "1d"

// DefaultMinAge is used when no default soak has been saved.
const DefaultMinAge = "1d"

// Install styles. Whatever the style, an update only becomes eligible once it
// has soaked for min_age.
const (
	// InstallManual never installs automatically.
	InstallManual = "manual"

	// InstallWindow installs an eligible update in the maintenance window.
	InstallWindow = "window"

	// InstallImmediate installs an eligible update as soon as it is seen,
	// inside or outside the maintenance window.
	InstallImmediate = "immediate"
)

// DefaultInstallStyle is used when no default install style has been saved.
const DefaultInstallStyle = InstallWindow

// MaintenanceWindow is the daily window in which eligible updates are
// installed, in the server's local time. It never crosses midnight.
type MaintenanceWindow struct {
	// Start is the offset from local midnight.
	Start    time.Duration
	Duration time.Duration
}

// Default maintenance window: 17:00 for two hours.
const (
	DefaultMaintenanceStart    = 17 * time.Hour
	DefaultMaintenanceDuration = 2 * time.Hour
)

// Store is the persistence boundary for the server. Handlers depend on this
// interface rather than on a concrete database.
type Store interface {
	// ListUpdateConfigs returns all configs ordered by entity ID.
	ListUpdateConfigs(ctx context.Context) ([]UpdateConfig, error)

	// GetUpdateConfig returns ErrUpdateConfigNotFound if none exists.
	GetUpdateConfig(ctx context.Context, entityID string) (*UpdateConfig, error)

	// CreateUpdateConfig returns ErrUpdateConfigExists if the entity already
	// has a config.
	CreateUpdateConfig(ctx context.Context, cfg UpdateConfig) error

	// UpdateUpdateConfig replaces the cadence of an existing config and returns
	// ErrUpdateConfigNotFound if none exists.
	UpdateUpdateConfig(ctx context.Context, cfg UpdateConfig) error

	// DeleteUpdateConfig returns ErrUpdateConfigNotFound if none exists.
	DeleteUpdateConfig(ctx context.Context, entityID string) error

	// GetDefaultRefreshCadence returns the cadence used by entities without an
	// update config, or DefaultRefreshCadence if none has been saved.
	GetDefaultRefreshCadence(ctx context.Context) (string, error)

	SetDefaultRefreshCadence(ctx context.Context, cadence string) error

	// GetDefaultMinAge returns the soak used by entities without their own, or
	// DefaultMinAge if none has been saved.
	GetDefaultMinAge(ctx context.Context) (string, error)

	SetDefaultMinAge(ctx context.Context, minAge string) error

	// GetDefaultInstallStyle returns the install style used by entities without
	// their own, or DefaultInstallStyle if none has been saved.
	GetDefaultInstallStyle(ctx context.Context) (string, error)

	SetDefaultInstallStyle(ctx context.Context, style string) error

	// GetMaintenanceWindow returns the saved window, or the default window if
	// none has been saved.
	GetMaintenanceWindow(ctx context.Context) (MaintenanceWindow, error)

	SetMaintenanceWindow(ctx context.Context, w MaintenanceWindow) error

	// RecordVersionSightings stores the first time each version was seen,
	// ignoring versions already recorded. The first call ever treats every
	// sighting as already aged (stamped with the Unix epoch), so that updates
	// that were pending before this feature existed are not held back.
	RecordVersionSightings(ctx context.Context, now time.Time, sightings []VersionSighting) error

	// ListVersionSightings returns every recorded sighting.
	ListVersionSightings(ctx context.Context) ([]VersionSighting, error)

	// ListUpdateChecks returns the check state of every entity, ordered by
	// entity ID.
	ListUpdateChecks(ctx context.Context) ([]UpdateCheck, error)

	// RecordUpdateChecks upserts the given check states in one transaction.
	RecordUpdateChecks(ctx context.Context, checks []UpdateCheck) error

	Close() error
}
