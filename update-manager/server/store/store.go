// Package store persists the add-on's state in a SQLite database.
package store

import (
	"context"
	"errors"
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

	Close() error
}
