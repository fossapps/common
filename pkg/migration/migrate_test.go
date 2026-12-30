package migration_test

import (
	"database/sql"
	"embed"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fossapps/common/pkg/migration"
	"github.com/fossapps/common/pkg/testcontainers"
)

//go:embed scripts/*.sql
var scripts embed.FS

func TestMigrator_Up_runsMigrations(t *testing.T) {
	t.Parallel()
	database := openDatabase(t)

	migrator, err := migration.New(database, scripts)
	require.NoError(t, err)
	require.NoError(t, migrator.Up())

	assert.True(t, tableExists(t, database, "items"))
	assert.True(t, tableExists(t, database, "schema_migrations"))

	require.NoError(t, migrator.Up(), "running again without new migrations shouldn't fail")
}

func TestNew_withMigrationsTable(t *testing.T) {
	t.Parallel()
	database := openDatabase(t)

	migrator, err := migration.New(database, scripts, migration.WithMigrationsTable("custom_migrations"))
	require.NoError(t, err)
	require.NoError(t, migrator.Up())

	assert.True(t, tableExists(t, database, "custom_migrations"))
	assert.False(t, tableExists(t, database, "schema_migrations"))
}

func openDatabase(t *testing.T) *sql.DB {
	t.Helper()

	// the "postgres" driver is registered by golang-migrate, which the migration package imports
	database, err := sql.Open("postgres", testcontainers.InitializeDatabase(t))
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, database.Close()) })

	return database
}

func tableExists(t *testing.T, database *sql.DB, name string) bool {
	t.Helper()

	var exists bool
	err := database.QueryRowContext(t.Context(), "SELECT to_regclass($1) IS NOT NULL", name).Scan(&exists)
	require.NoError(t, err)

	return exists
}
