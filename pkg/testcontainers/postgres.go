// Package testcontainers starts PostgreSQL and Redis in Docker for tests. It needs a running Docker daemon.
package testcontainers

import (
	"context"
	"fmt"
	"io"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/exec"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

var containerProvider = sync.OnceValues[*postgres.PostgresContainer, error]( //nolint:gochecknoglobals // synconce needs
	func() (*postgres.PostgresContainer, error) {
		ctx := context.Background()
		container, err := postgres.Run(ctx,
			"postgres:19-alpine3.23",
			postgres.WithUsername("my_user"),
			postgres.WithPassword("my_pass"),
			testcontainers.WithWaitStrategy(
				wait.ForLog("database system is ready to accept connections").
					WithOccurrence(2).
					WithStartupTimeout(time.Minute*5)),
		)
		if err != nil {
			return nil, fmt.Errorf("failed to start postgres container: %w", err)
		}

		return container, nil
	})

// InitializeDatabase creates an empty PostgreSQL database and returns its DSN. The container is started by the first
// call and shared by the whole test binary, while every call gets its own database, so parallel tests don't affect each
// other. // The test fails immediately if anything goes wrong.
func InitializeDatabase(tb testing.TB) string {
	tb.Helper()

	container, err := containerProvider()
	require.NoError(tb, err)
	port, err := container.MappedPort(tb.Context(), "5432")
	require.NoError(tb, err)

	dbName := isolatedDBName(tb)
	createDatabase(tb, container, dbName)

	return fmt.Sprintf(
		"host=localhost user=my_user dbname=%s password=my_pass port=%s sslmode=disable TimeZone=UTC",
		dbName, port.Port(),
	)
}

// createDatabase creates a database called name using the createdb tool bundled in the
// container, so that this library doesn't need to depend on a postgres driver.
func createDatabase(tb testing.TB, container *postgres.PostgresContainer, name string) {
	tb.Helper()

	exitCode, reader, err := container.Exec(
		tb.Context(),
		[]string{"createdb", "--username=my_user", name},
		exec.Multiplexed(),
	)
	require.NoError(tb, err)
	output, err := io.ReadAll(reader)
	require.NoError(tb, err)
	require.Zero(tb, exitCode, "failed to create database %q: %s", name, output)
}

var (
	dbNameSanitizer = regexp.MustCompile(`[^a-z0-9_]+`)
	dbNameSeq       atomic.Int64 //nolint:gochecknoglobals // since this is atomic thing, needs to be global
)

func isolatedDBName(tb testing.TB) string {
	tb.Helper()

	const maxNameLen = 40 // leave room for the suffix within Postgres' 63-byte limit

	name := dbNameSanitizer.ReplaceAllString(strings.ToLower(tb.Name()), "_")
	if len(name) > maxNameLen {
		name = name[:maxNameLen]
	}

	return fmt.Sprintf("%s_%08d", name, dbNameSeq.Add(1))
}
