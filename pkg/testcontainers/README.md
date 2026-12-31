# testcontainers

`testcontainers` starts PostgreSQL and Redis in Docker for integration tests, using [testcontainers-go](https://golang.testcontainers.org). It needs a running Docker daemon.

Both helpers fail the test immediately if something goes wrong, so there are no errors to handle.

## PostgreSQL

`InitializeDatabase` creates an empty database and returns its DSN:

```go
import "github.com/fossapps/common/pkg/testcontainers"

func TestUserRepository(t *testing.T) {
    t.Parallel()
    dsn := testcontainers.InitializeDatabase(t)

    provider, err := gormotel.New(gormotel.DBConfig{Primary: dsn}, logger.FromContext)
    require.NoError(t, err)
    // ...
}
```

The first call starts a PostgreSQL 19 container, and later calls in the same test binary reuse it. Every call creates a new database though, so tests can run in parallel without affecting each other. `go test` builds one binary per package, so each package gets its own container.

The DSN is in the `key=value` format, which works with GORM, pgx and `database/sql`. The database has no tables, so run your [migrations](../migration/README.md) first if you need them.

There's nothing to clean up: testcontainers removes the container after the tests finish.

## Redis

`InitializeRedis` starts a Redis 8 container and returns a [go-redis](https://github.com/redis/go-redis) client for it:

```go
func TestCache(t *testing.T) {
    t.Parallel()
    client := testcontainers.InitializeRedis(t)
    t.Cleanup(func() { _ = client.Close() })

    require.NoError(t, client.Set(t.Context(), "key", "value", time.Minute).Err())
}
```

Unlike PostgreSQL, **every call starts a new container**, which is stopped when the test ends. Share the client between subtests to keep them fast. Closing the client is up to you.
