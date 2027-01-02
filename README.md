# common

Shared packages, helpers, and utilities for ApexSudo backend services.

## Requirements

- Go 1.26+
- Docker, only for `pkg/testcontainers` and for running this repository's own tests

## Installation

```bash
go get github.com/fossapps/common
```

## Packages

Each package has its own README with usage examples and details.

| Package | Description |
|---------|-------------|
| [`pkg/config`](./pkg/config/README.md) | Loads JSON, TOML and YAML files into typed structs, with defaults, environment variable overrides and validation |
| [`pkg/gormotel`](./pkg/gormotel/README.md) | Connects GORM to PostgreSQL, with read replicas and query logs that carry the attributes of the current request |
| [`pkg/graphql/dataloaders`](./pkg/graphql/dataloaders/README.md) | Generic batched dataloaders that solve the N+1 query problem in GraphQL resolvers |
| [`pkg/logger`](./pkg/logger/README.md) | JSON `slog` logger, plus HTTP middleware that adds a per-request logger to the context |
| [`pkg/migration`](./pkg/migration/README.md) | Runs PostgreSQL migrations embedded in the binary, using golang-migrate |
| [`pkg/restify`](./pkg/restify/README.md) | Turns typed functions into JSON HTTP handlers |
| [`pkg/syncontainer`](./pkg/syncontainer/README.md) | Holds values in memory for reads that can't fail, optionally refreshed by a background poller with metrics |
| [`pkg/testcontainers`](./pkg/testcontainers/README.md) | Test helpers that start PostgreSQL and Redis in Docker, with a new PostgreSQL database for each call |
| [`pkg/ulid`](./pkg/ulid/README.md) | Prefixed, time-sortable unique identifiers (ULIDs) |
| [`pkg/workload`](./pkg/workload/README.md) | Runs HTTP, gRPC, GraphQL and custom work under one lifecycle, with graceful shutdown, health checks, metrics and tracing |

### How they fit together

`workload` is the entry point of a service, and the other packages plug into it:

1. `config` loads the settings.
2. `migration` updates the database schema.
3. `gormotel` connects to the database, using `logger.FromContext` to log queries.
4. `restify` handlers and GraphQL resolvers, which use `dataloaders`, serve requests.
5. `workload` runs it all. Its `WithLogging` middleware sets the logger that `logger.FromContext` returns in all of the above.

## CLI

`cmd/scaffold` is a code-generation CLI for ApexSudo backend services.

### Installation

```bash
go install github.com/fossapps/common/cmd/scaffold@latest
```

### Commands

#### `scaffold dbCmd create_table <name>`

Generates a timestamped up/down migration pair that creates a table with standard columns (`id`, `created_at`, `updated_at`, `deleted_at`) and a `deleted_at` index.

```bash
scaffold dbCmd create_table users
```

> [!WARNING]
> The generated `CREATE TABLE` statement has a trailing comma after the `deleted_at` column, which PostgreSQL rejects. Remove it, or add your own columns after it, before running the migration.

#### `scaffold dbCmd create_migration <name>`

Generates a blank timestamped up/down migration pair.

```bash
scaffold dbCmd create_migration add_email_to_users
```

Both commands walk up from the current working directory to locate `internal/storage/database/migration/scripts` and fail with a clear error if it cannot be found. The target project must have `github.com/golang-migrate/migrate/v4/cmd/migrate` registered as a Go tool (`go get -tool ...`).

## Development

```bash
# Run tests (needs Docker)
go test ./...

# Run tests with coverage
go test ./... -coverprofile=cover.out -covermode=atomic -coverpkg=./...

# Run the linter
go tool golangci-lint run ./...

# Read the documentation of a package
go doc -all ./pkg/workload
```

CI requires at least 80% coverage in each package and 85% in total, excluding `cmd`.

## Releases

Pushes to `main` are released automatically by [semantic-release](https://semantic-release.gitbook.io) as stable versions (`v1.2.3`). Other branches aren't released.

Commit messages must follow the [Conventional Commits](https://www.conventionalcommits.org) spec to trigger a release.
