package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func openTest(t *testing.T) *SQLite {
	t.Helper()

	s, err := Open(context.Background(), filepath.Join(t.TempDir(), "test.db"))
	require.NoError(t, err)
	t.Cleanup(func() { s.Close() })

	return s
}

func TestUpdateConfigCRUD(t *testing.T) {
	ctx := context.Background()
	s := openTest(t)

	list, err := s.ListUpdateConfigs(ctx)
	require.NoError(t, err)
	require.Empty(t, list)

	_, err = s.GetUpdateConfig(ctx, "update.a")
	require.ErrorIs(t, err, ErrUpdateConfigNotFound)

	require.NoError(t, s.CreateUpdateConfig(ctx, UpdateConfig{EntityID: "update.b", RefreshCadence: "1d"}))
	require.NoError(t, s.CreateUpdateConfig(ctx, UpdateConfig{EntityID: "update.a", RefreshCadence: "1h"}))
	require.ErrorIs(t, s.CreateUpdateConfig(ctx, UpdateConfig{EntityID: "update.a", RefreshCadence: "2d"}), ErrUpdateConfigExists)

	got, err := s.GetUpdateConfig(ctx, "update.a")
	require.NoError(t, err)
	require.Equal(t, UpdateConfig{EntityID: "update.a", RefreshCadence: "1h"}, *got)

	list, err = s.ListUpdateConfigs(ctx)
	require.NoError(t, err)
	require.Equal(t, []UpdateConfig{{EntityID: "update.a", RefreshCadence: "1h"}, {EntityID: "update.b", RefreshCadence: "1d"}}, list)

	require.NoError(t, s.UpdateUpdateConfig(ctx, UpdateConfig{EntityID: "update.a", RefreshCadence: "7d"}))
	got, err = s.GetUpdateConfig(ctx, "update.a")
	require.NoError(t, err)
	require.Equal(t, "7d", got.RefreshCadence)
	require.ErrorIs(t, s.UpdateUpdateConfig(ctx, UpdateConfig{EntityID: "update.zzz", RefreshCadence: "7d"}), ErrUpdateConfigNotFound)

	require.NoError(t, s.DeleteUpdateConfig(ctx, "update.a"))
	require.ErrorIs(t, s.DeleteUpdateConfig(ctx, "update.a"), ErrUpdateConfigNotFound)
}

func TestMigrateIsIdempotentAndPersistent(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "test.db")

	s, err := Open(ctx, path)
	require.NoError(t, err)
	require.NoError(t, s.CreateUpdateConfig(ctx, UpdateConfig{EntityID: "update.a", RefreshCadence: "1d"}))
	require.NoError(t, s.Close())

	s, err = Open(ctx, path)
	require.NoError(t, err)
	defer s.Close()

	got, err := s.GetUpdateConfig(ctx, "update.a")
	require.NoError(t, err)
	require.Equal(t, "1d", got.RefreshCadence)
}

func TestDefaultRefreshCadence(t *testing.T) {
	ctx := context.Background()
	s := openTest(t)

	got, err := s.GetDefaultRefreshCadence(ctx)
	require.NoError(t, err)
	require.Equal(t, DefaultRefreshCadence, got)

	require.NoError(t, s.SetDefaultRefreshCadence(ctx, "6h"))
	require.NoError(t, s.SetDefaultRefreshCadence(ctx, "2d"))

	got, err = s.GetDefaultRefreshCadence(ctx)
	require.NoError(t, err)
	require.Equal(t, "2d", got)
}

func TestUpdateChecks(t *testing.T) {
	ctx := context.Background()

	t.Run("empty", func(t *testing.T) {
		s := openTest(t)

		got, err := s.ListUpdateChecks(ctx)
		require.NoError(t, err)
		require.Empty(t, got)
	})

	t.Run("upsert and list", func(t *testing.T) {
		s := openTest(t)
		at := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)

		require.NoError(t, s.RecordUpdateChecks(ctx, []UpdateCheck{
			{EntityID: "update.b", LastCheckedAt: at},
			{EntityID: "update.a", LastCheckedAt: at, LastError: "boom", FailureCount: 2},
		}))

		got, err := s.ListUpdateChecks(ctx)
		require.NoError(t, err)
		require.Equal(t, []UpdateCheck{
			{EntityID: "update.a", LastCheckedAt: at, LastError: "boom", FailureCount: 2},
			{EntityID: "update.b", LastCheckedAt: at},
		}, got)

		later := at.Add(time.Hour)
		require.NoError(t, s.RecordUpdateChecks(ctx, []UpdateCheck{{EntityID: "update.a", LastCheckedAt: later}}))

		got, err = s.ListUpdateChecks(ctx)
		require.NoError(t, err)
		require.Equal(t, UpdateCheck{EntityID: "update.a", LastCheckedAt: later}, got[0])
	})
}

func TestUpdateConfigSoakFields(t *testing.T) {
	ctx := context.Background()
	s := openTest(t)

	require.NoError(t, s.CreateUpdateConfig(ctx, UpdateConfig{EntityID: "update.a", RefreshCadence: "1h", MinAge: "3d", InstallStyle: "manual"}))

	got, err := s.GetUpdateConfig(ctx, "update.a")
	require.NoError(t, err)
	require.Equal(t, UpdateConfig{EntityID: "update.a", RefreshCadence: "1h", MinAge: "3d", InstallStyle: "manual"}, *got)

	require.NoError(t, s.UpdateUpdateConfig(ctx, UpdateConfig{EntityID: "update.a", RefreshCadence: "1h"}))
	got, err = s.GetUpdateConfig(ctx, "update.a")
	require.NoError(t, err)
	require.Equal(t, UpdateConfig{EntityID: "update.a", RefreshCadence: "1h"}, *got)
}

func TestDefaultMinAge(t *testing.T) {
	ctx := context.Background()
	s := openTest(t)

	got, err := s.GetDefaultMinAge(ctx)
	require.NoError(t, err)
	require.Equal(t, DefaultMinAge, got)

	require.NoError(t, s.SetDefaultMinAge(ctx, "7d"))
	got, err = s.GetDefaultMinAge(ctx)
	require.NoError(t, err)
	require.Equal(t, "7d", got)
}

func TestVersionSightings(t *testing.T) {
	ctx := context.Background()
	t0 := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)

	t.Run("the first call seeds sightings as already aged", func(t *testing.T) {
		s := openTest(t)

		require.NoError(t, s.RecordVersionSightings(ctx, t0, []VersionSighting{{EntityID: "update.a", Version: "1"}}))
		require.NoError(t, s.RecordVersionSightings(ctx, t0.Add(time.Hour), []VersionSighting{{EntityID: "update.a", Version: "2"}}))

		got, err := s.ListVersionSightings(ctx)
		require.NoError(t, err)
		require.Equal(t, []VersionSighting{
			{EntityID: "update.a", Version: "1", FirstSeenAt: time.Unix(0, 0).UTC()},
			{EntityID: "update.a", Version: "2", FirstSeenAt: t0.Add(time.Hour)},
		}, got)
	})

	t.Run("an empty first call still seeds", func(t *testing.T) {
		s := openTest(t)

		require.NoError(t, s.RecordVersionSightings(ctx, t0, nil))
		require.NoError(t, s.RecordVersionSightings(ctx, t0, []VersionSighting{{EntityID: "update.a", Version: "1"}}))

		got, err := s.ListVersionSightings(ctx)
		require.NoError(t, err)
		require.Equal(t, []VersionSighting{{EntityID: "update.a", Version: "1", FirstSeenAt: t0}}, got)
	})

	t.Run("a repeated sighting keeps the first time", func(t *testing.T) {
		s := openTest(t)
		require.NoError(t, s.RecordVersionSightings(ctx, t0, nil))

		v := []VersionSighting{{EntityID: "update.a", Version: "1"}}
		require.NoError(t, s.RecordVersionSightings(ctx, t0, v))
		require.NoError(t, s.RecordVersionSightings(ctx, t0.Add(time.Hour), v))

		got, err := s.ListVersionSightings(ctx)
		require.NoError(t, err)
		require.Equal(t, []VersionSighting{{EntityID: "update.a", Version: "1", FirstSeenAt: t0}}, got)
	})
}

func TestMaintenanceWindow(t *testing.T) {
	ctx := context.Background()
	s := openTest(t)

	got, err := s.GetMaintenanceWindow(ctx)
	require.NoError(t, err)
	require.Equal(t, MaintenanceWindow{Start: DefaultMaintenanceStart, Duration: DefaultMaintenanceDuration}, got)

	want := MaintenanceWindow{Start: 3*time.Hour + 30*time.Minute, Duration: 45 * time.Minute}
	require.NoError(t, s.SetMaintenanceWindow(ctx, want))

	got, err = s.GetMaintenanceWindow(ctx)
	require.NoError(t, err)
	require.Equal(t, want, got)
}

func TestDefaultInstallStyle(t *testing.T) {
	ctx := context.Background()
	s := openTest(t)

	got, err := s.GetDefaultInstallStyle(ctx)
	require.NoError(t, err)
	require.Equal(t, DefaultInstallStyle, got)

	require.NoError(t, s.SetDefaultInstallStyle(ctx, InstallImmediate))
	got, err = s.GetDefaultInstallStyle(ctx)
	require.NoError(t, err)
	require.Equal(t, InstallImmediate, got)
}

func TestInstallStyleMigrationConvertsHold(t *testing.T) {
	ctx := context.Background()

	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "old.db"))
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() })

	_, err = db.ExecContext(ctx, `CREATE TABLE schema_migrations (
		version INTEGER NOT NULL PRIMARY KEY, name TEXT NOT NULL, applied_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP)`)
	require.NoError(t, err)

	all, err := loadMigrations()
	require.NoError(t, err)

	for _, m := range all {
		if m.version <= 4 {
			require.NoError(t, applyMigration(ctx, db, m))
		}
	}

	_, err = db.ExecContext(ctx, `INSERT INTO update_configs (entity_id, refresh_cadence, hold) VALUES ('update.held', '1d', 1), ('update.free', '1d', 0)`)
	require.NoError(t, err)

	require.NoError(t, migrate(ctx, db))

	s := &SQLite{db: db}

	held, err := s.GetUpdateConfig(ctx, "update.held")
	require.NoError(t, err)
	require.Equal(t, InstallManual, held.InstallStyle)

	free, err := s.GetUpdateConfig(ctx, "update.free")
	require.NoError(t, err)
	require.Equal(t, "", free.InstallStyle)
}
