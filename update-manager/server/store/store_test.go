package store

import (
	"context"
	"path/filepath"
	"testing"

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
	require.Equal(t, []UpdateConfig{{"update.a", "1h"}, {"update.b", "1d"}}, list)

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
