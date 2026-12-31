// Package migration runs PostgreSQL migrations embedded in the binary, using golang-migrate.
package migration

import (
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"net/http"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/httpfs"
)

// Option customizes how New sets up the PostgreSQL migration driver.
type Option func(*postgres.Config)

// WithMigrationsTable sets a custom table name for tracking migration state
// instead of the default "schema_migrations".
func WithMigrationsTable(table string) Option {
	return func(cfg *postgres.Config) {
		cfg.MigrationsTable = table
	}
}

// Migrator runs migrations. It embeds migrate.Migrate, so methods such as Down, Steps, Version and Force are available
// too. Those still return migrate.ErrNoChange when there's nothing to do.
//
// Close also closes the *sql.DB that was given to New.
type Migrator struct {
	*migrate.Migrate
}

// Up applies all pending migrations. Unlike migrate.Migrate.Up, it returns nil when there are none.
func (o *Migrator) Up() error {
	err := o.Migrate.Up()
	if errors.Is(err, migrate.ErrNoChange) {
		fmt.Println("No migrations to run")

		return nil
	}
	if err != nil {
		return fmt.Errorf("failed to run up: %w", err)
	}

	return nil
}

// New creates a Migrator for a PostgreSQL database. The migrations must be in a directory called scripts at the root of
// the embedded file system, named like 000001_create_items.up.sql and 000001_create_items.down.sql:
//
//	//go:embed scripts/*.sql
//	var scripts embed.FS
//
// Nothing is applied until Up is called.
func New(database *sql.DB, scripts embed.FS, opts ...Option) (*Migrator, error) {
	migrationSources, err := httpfs.New(http.FS(scripts), "scripts")
	if err != nil {
		return nil, fmt.Errorf("failed creating migration source: %w", err)
	}
	defer func() {
		_ = migrationSources.Close()
	}()

	cfg := &postgres.Config{}
	for _, opt := range opts {
		opt(cfg)
	}

	targetDBDriver, err := getDbDriver(database, cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to get db driver: %w", err)
	}

	m, err := migrate.NewWithInstance( //nolint:varnamelen
		"httpfs",
		migrationSources,
		"postgres",
		targetDBDriver,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create new migrate instance: %w", err)
	}

	return &Migrator{m}, nil
}

func getDbDriver(d *sql.DB, cfg *postgres.Config) (database.Driver, error) {
	drv, err := postgres.WithInstance(d, cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to get postgres driver: %w", err)
	}

	return drv, nil
}
