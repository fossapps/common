# migration

`migration` runs PostgreSQL migrations that are embedded in the binary, using [golang-migrate](https://github.com/golang-migrate/migrate).

## Quick start

Put the migrations in a directory called `scripts`, next to the Go file that embeds them:

```
internal/storage/database/migration/
├── migration.go
└── scripts/
    ├── 000001_create_items.up.sql
    └── 000001_create_items.down.sql
```

```go
import (
    "database/sql"
    "embed"
    "fmt"

    "github.com/fossapps/common/pkg/migration"
)

//go:embed scripts/*.sql
var scripts embed.FS

func Run(dsn string) error {
    db, err := sql.Open("postgres", dsn)
    if err != nil {
        return fmt.Errorf("failed to open database: %w", err)
    }
    defer db.Close()

    migrator, err := migration.New(db, scripts)
    if err != nil {
        return err
    }

    return migrator.Up()
}
```

The directory has to be called `scripts`, as `New` looks for it by that name. The `postgres` driver is registered by this package, so there's no need to import one.

The [`scaffold` CLI](../../README.md#cli) can generate migration files in the layout above.

## Running migrations

`Up` applies all pending migrations. It returns nil when there are none, so it's safe to run on every startup.

`Migrator` embeds `*migrate.Migrate`, which provides everything else:

| Method | Purpose |
|--------|---------|
| `Down()` | Reverts all migrations |
| `Steps(n)` | Applies `n` migrations, or reverts them if `n` is negative |
| `Version()` | Returns the current version, and whether the last migration failed halfway (dirty) |
| `Force(version)` | Sets the version without running anything, to recover from a dirty state |

Unlike `Up`, these return `migrate.ErrNoChange` when there's nothing to do.

> [!IMPORTANT]
> `Migrator.Close` also closes the `*sql.DB` given to `New`. Use a separate connection for migrations, as in the example above, or don't call it.

## Options

### `WithMigrationsTable(table)`

Tracks the applied migrations in the given table instead of `schema_migrations`. This allows several sets of migrations in one database:

```go
migrator, err := migration.New(db, scripts, migration.WithMigrationsTable("billing_migrations"))
```
