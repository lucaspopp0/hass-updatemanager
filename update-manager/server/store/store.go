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

	// ListUpdateChecks returns the check state of every entity, ordered by
	// entity ID.
	ListUpdateChecks(ctx context.Context) ([]UpdateCheck, error)

	// RecordUpdateChecks upserts the given check states in one transaction.
	RecordUpdateChecks(ctx context.Context, checks []UpdateCheck) error

	Close() error
}
