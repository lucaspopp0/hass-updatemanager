package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// SQLite is a Store backed by a single SQLite database file.
type SQLite struct {
	db *sql.DB
}

var _ Store = (*SQLite)(nil)

// Open opens (creating if needed) the database at path and applies any pending
// migrations.
func Open(ctx context.Context, path string) (*SQLite, error) {
	q := url.Values{}
	q.Add("_pragma", "busy_timeout(5000)")
	q.Add("_pragma", "journal_mode(WAL)")
	q.Add("_pragma", "synchronous(NORMAL)")
	q.Add("_pragma", "foreign_keys(1)")
	// Take the write lock when a transaction starts, so concurrent writers
	// queue on busy_timeout instead of failing on a read-to-write upgrade.
	q.Set("_txlock", "immediate")

	dsn := (&url.URL{Scheme: "file", Opaque: path, RawQuery: q.Encode()}).String()

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("open database %q: %w", path, err)
	}

	if err := migrate(ctx, db); err != nil {
		db.Close()
		return nil, err
	}

	return &SQLite{db: db}, nil
}

func (s *SQLite) Close() error {
	return s.db.Close()
}

func (s *SQLite) ListUpdateConfigs(ctx context.Context) ([]UpdateConfig, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT entity_id, refresh_cadence, COALESCE(min_age, ''), COALESCE(install_style, '') FROM update_configs ORDER BY entity_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	configs := []UpdateConfig{}

	for rows.Next() {
		var c UpdateConfig
		if err := rows.Scan(&c.EntityID, &c.RefreshCadence, &c.MinAge, &c.InstallStyle); err != nil {
			return nil, err
		}

		configs = append(configs, c)
	}

	return configs, rows.Err()
}

func (s *SQLite) GetUpdateConfig(ctx context.Context, entityID string) (*UpdateConfig, error) {
	c := UpdateConfig{EntityID: entityID}

	err := s.db.QueryRowContext(ctx, `SELECT refresh_cadence, COALESCE(min_age, ''), COALESCE(install_style, '') FROM update_configs WHERE entity_id = ?`, entityID).Scan(&c.RefreshCadence, &c.MinAge, &c.InstallStyle)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrUpdateConfigNotFound
	}

	if err != nil {
		return nil, err
	}

	return &c, nil
}

func (s *SQLite) CreateUpdateConfig(ctx context.Context, cfg UpdateConfig) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO update_configs (entity_id, refresh_cadence, min_age, install_style) VALUES (?, ?, NULLIF(?, ''), NULLIF(?, ''))`, cfg.EntityID, cfg.RefreshCadence, cfg.MinAge, cfg.InstallStyle)

	var sqlErr *sqlite.Error
	if errors.As(err, &sqlErr) && sqlErr.Code() == sqlite3.SQLITE_CONSTRAINT_PRIMARYKEY {
		return ErrUpdateConfigExists
	}

	return err
}

func (s *SQLite) UpdateUpdateConfig(ctx context.Context, cfg UpdateConfig) error {
	res, err := s.db.ExecContext(ctx, `UPDATE update_configs SET refresh_cadence = ?, min_age = NULLIF(?, ''), install_style = NULLIF(?, '') WHERE entity_id = ?`, cfg.RefreshCadence, cfg.MinAge, cfg.InstallStyle, cfg.EntityID)

	return requireAffected(res, err)
}

func (s *SQLite) DeleteUpdateConfig(ctx context.Context, entityID string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM update_configs WHERE entity_id = ?`, entityID)

	return requireAffected(res, err)
}

func requireAffected(res sql.Result, err error) error {
	if err != nil {
		return err
	}

	n, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if n == 0 {
		return ErrUpdateConfigNotFound
	}

	return nil
}

const defaultRefreshCadenceKey = "default_refresh_cadence"

func (s *SQLite) GetDefaultRefreshCadence(ctx context.Context) (string, error) {
	var v string

	err := s.db.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, defaultRefreshCadenceKey).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return DefaultRefreshCadence, nil
	}

	return v, err
}

func (s *SQLite) SetDefaultRefreshCadence(ctx context.Context, cadence string) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
		defaultRefreshCadenceKey, cadence)

	return err
}

const (
	defaultMinAgeKey      = "default_min_age"
	sightingsSeededKey    = "sightings_seeded"
	sightingsSeedTimeUnix = 0
)

func (s *SQLite) GetDefaultMinAge(ctx context.Context) (string, error) {
	var v string

	err := s.db.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, defaultMinAgeKey).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return DefaultMinAge, nil
	}

	return v, err
}

func (s *SQLite) SetDefaultMinAge(ctx context.Context, minAge string) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
		defaultMinAgeKey, minAge)

	return err
}

const defaultInstallStyleKey = "default_install_style"

func (s *SQLite) GetDefaultInstallStyle(ctx context.Context) (string, error) {
	var v string

	err := s.db.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, defaultInstallStyleKey).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return DefaultInstallStyle, nil
	}

	return v, err
}

func (s *SQLite) SetDefaultInstallStyle(ctx context.Context, style string) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
		defaultInstallStyleKey, style)

	return err
}

const (
	maintenanceStartKey    = "maintenance_start_minutes"
	maintenanceDurationKey = "maintenance_duration_minutes"
)

func (s *SQLite) GetMaintenanceWindow(ctx context.Context) (MaintenanceWindow, error) {
	w := MaintenanceWindow{Start: DefaultMaintenanceStart, Duration: DefaultMaintenanceDuration}

	for key, dst := range map[string]*time.Duration{maintenanceStartKey: &w.Start, maintenanceDurationKey: &w.Duration} {
		var minutes int

		err := s.db.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, key).Scan(&minutes)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}

		if err != nil {
			return MaintenanceWindow{}, err
		}

		*dst = time.Duration(minutes) * time.Minute
	}

	return w, nil
}

func (s *SQLite) SetMaintenanceWindow(ctx context.Context, w MaintenanceWindow) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for key, d := range map[string]time.Duration{maintenanceStartKey: w.Start, maintenanceDurationKey: w.Duration} {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
			key, int(d/time.Minute))
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (s *SQLite) RecordVersionSightings(ctx context.Context, now time.Time, sightings []VersionSighting) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var seeded string

	err = tx.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, sightingsSeededKey).Scan(&seeded)
	first := errors.Is(err, sql.ErrNoRows)

	if err != nil && !first {
		return err
	}

	stamp := now
	if first {
		stamp = time.Unix(sightingsSeedTimeUnix, 0)
	}

	for _, v := range sightings {
		_, err := tx.ExecContext(ctx,
			`INSERT OR IGNORE INTO updateable_versions (entity_id, version, first_seen_at) VALUES (?, ?, ?)`,
			v.EntityID, v.Version, stamp.UTC().Format(time.RFC3339))
		if err != nil {
			return err
		}
	}

	if first {
		if _, err := tx.ExecContext(ctx, `INSERT INTO settings (key, value) VALUES (?, '1')`, sightingsSeededKey); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (s *SQLite) ListVersionSightings(ctx context.Context) ([]VersionSighting, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT entity_id, version, first_seen_at FROM updateable_versions ORDER BY entity_id, version`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []VersionSighting{}

	for rows.Next() {
		var (
			v  VersionSighting
			at string
		)

		if err := rows.Scan(&v.EntityID, &v.Version, &at); err != nil {
			return nil, err
		}

		v.FirstSeenAt, err = time.Parse(time.RFC3339, at)
		if err != nil {
			return nil, fmt.Errorf("parse first_seen_at for %q: %w", v.EntityID, err)
		}

		out = append(out, v)
	}

	return out, rows.Err()
}

func (s *SQLite) ListUpdateChecks(ctx context.Context) ([]UpdateCheck, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT entity_id, last_checked_at, COALESCE(last_error, ''), failure_count FROM update_checks ORDER BY entity_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	checks := []UpdateCheck{}

	for rows.Next() {
		var (
			c  UpdateCheck
			at string
		)

		if err := rows.Scan(&c.EntityID, &at, &c.LastError, &c.FailureCount); err != nil {
			return nil, err
		}

		c.LastCheckedAt, err = time.Parse(time.RFC3339, at)
		if err != nil {
			return nil, fmt.Errorf("parse last_checked_at for %q: %w", c.EntityID, err)
		}

		checks = append(checks, c)
	}

	return checks, rows.Err()
}

func (s *SQLite) RecordUpdateChecks(ctx context.Context, checks []UpdateCheck) error {
	if len(checks) == 0 {
		return nil
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, c := range checks {
		_, err := tx.ExecContext(ctx, `
INSERT INTO update_checks (entity_id, last_checked_at, last_error, failure_count)
VALUES (?, ?, NULLIF(?, ''), ?)
ON CONFLICT(entity_id) DO UPDATE SET
    last_checked_at = excluded.last_checked_at,
    last_error      = excluded.last_error,
    failure_count   = excluded.failure_count`,
			c.EntityID, c.LastCheckedAt.UTC().Format(time.RFC3339), c.LastError, c.FailureCount)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}
