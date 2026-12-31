package testcontainers_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fossapps/common/pkg/testcontainers"
)

func TestInitializeDatabase_returnsUsableDSN(t *testing.T) {
	t.Parallel()
	conn := connect(t, testcontainers.InitializeDatabase(t))

	_, err := conn.Exec(t.Context(), "CREATE TABLE items (name TEXT NOT NULL)")
	require.NoError(t, err)
	_, err = conn.Exec(t.Context(), "INSERT INTO items (name) VALUES ($1)", "test")
	require.NoError(t, err)

	var name string
	require.NoError(t, conn.QueryRow(t.Context(), "SELECT name FROM items").Scan(&name))
	assert.Equal(t, "test", name)
}

func TestInitializeDatabase_isolatesDatabases(t *testing.T) {
	t.Parallel()
	first := connect(t, testcontainers.InitializeDatabase(t))
	second := connect(t, testcontainers.InitializeDatabase(t))

	assert.NotEqual(t, first.Config().Database, second.Config().Database)

	_, err := first.Exec(t.Context(), "CREATE TABLE only_in_first (id INT)")
	require.NoError(t, err)

	var exists bool
	require.NoError(t, second.QueryRow(t.Context(), "SELECT to_regclass('only_in_first') IS NOT NULL").Scan(&exists))
	assert.False(t, exists)
}

func connect(t *testing.T, dsn string) *pgx.Conn {
	t.Helper()

	conn, err := pgx.Connect(t.Context(), dsn)
	require.NoError(t, err)
	t.Cleanup(func() {
		// t.Context() is already cancelled by the time cleanup runs
		assert.NoError(t, conn.Close(context.Background()))
	})

	return conn
}
