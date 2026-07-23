package config_test

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/errors"
	_ "modernc.org/sqlite"
)

func TestDaikonConfigIsMock(t *testing.T) {
	require.True(t, config.MockDaikonConfig().IsMock())

	nonMock := config.DaikonConfig{}
	nonMock.DatabaseURL = "postgres://localhost/endeavor"
	require.False(t, nonMock.IsMock())
}

func TestDaikonConfigRadishConfig(t *testing.T) {
	t.Run("nil conn", func(t *testing.T) {
		_, err := config.MockDaikonConfig().RadishConfig(nil)
		require.ErrorIs(t, err, errors.ErrNoDatabase)
	})

	t.Run("managed", func(t *testing.T) {
		conn, err := sql.Open("sqlite", ":memory:")
		require.NoError(t, err)
		t.Cleanup(func() { _ = conn.Close() })

		cfg, err := config.MockDaikonConfig().RadishConfig(conn)
		require.NoError(t, err)
		require.True(t, cfg.ManagedDB)
		require.Equal(t, conn, cfg.Conn)
		require.Empty(t, cfg.DatabaseURL)
	})
}
