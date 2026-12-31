# gormotel

`gormotel` connects [GORM](https://gorm.io) to PostgreSQL. It sends reads to replicas, and logs queries with the logger of the request they belong to.

> [!NOTE]
> Queries are labelled with their repository and method for OpenTelemetry, but **no spans are created yet**. That needs the GORM tracing plugin, which is waiting for upstream fixes ([#77](https://github.com/go-gorm/opentelemetry/pull/77), [#78](https://github.com/go-gorm/opentelemetry/pull/78)). Code written against this package won't need to change once it's added.

## Quick start

Connect once at startup:

```go
import (
    "github.com/fossapps/common/pkg/gormotel"
    "github.com/fossapps/common/pkg/logger"
)

provider, err := gormotel.New(gormotel.DBConfig{
    Primary:                   "host=primary user=app dbname=app",
    ReadReplicas:              []string{"host=replica user=app dbname=app"},
    IgnoreRecordNotFoundError: true,
    SlowThreshold:             200 * time.Millisecond,
}, logger.FromContext)
if err != nil {
    return err
}
```

Then give each repository its own `DBTracer`, and pass the name of the current method with each query:

```go
type UserRepository struct {
    db gormotel.DBTracer
}

func NewUserRepository(provider gormotel.RepositoryProvider) *UserRepository {
    return &UserRepository{db: provider.WithRepository("users")}
}

func (r *UserRepository) FindByID(ctx context.Context, id string) (*User, error) {
    var user User
    err := r.db.WithContext(ctx, "FindByID").Where("id = ?", id).Take(&user).Error
    if err != nil {
        return nil, fmt.Errorf("failed to find user: %w", err)
    }

    return &user, nil
}
```

## Configuration

| `DBConfig` field | Description |
|------------------|-------------|
| `Primary` | DSN of the primary database |
| `ReadReplicas` | DSNs of the read replicas, used in round-robin order. Optional |
| `IgnoreRecordNotFoundError` | Don't log `gorm.ErrRecordNotFound` as an error. Queries still return it |
| `SlowThreshold` | Log queries that take longer than this as warnings. Zero turns it off |

`New` returns an error if the primary or any of the replicas can't be reached.

## Reading from the primary

With replicas configured, `WithContext` reads from a replica and writes to the primary. Replicas can lag behind, so use `WithPrimary` to read something that was just written:

```go
r.db.WithPrimary(ctx, "FindByID").Where("id = ?", id).Take(&user)
```

Without replicas, both use the primary.

## Logging

The second argument of `New` is a `LoggerFactory`, which picks the logger for each query from its context. With [`logger.FromContext`](../logger/README.md), query logs get the same attributes as the rest of the request.

| Query | Level |
|-------|-------|
| Failed | `ERROR` |
| Slower than `SlowThreshold` | `WARN` |
| Anything else | Not logged |

Query parameters are left out of the logs, since they can contain sensitive data.

## Using an existing connection

`FromRaw` wraps a `*gorm.DB` you already have, for tests or for options that `New` doesn't support. The connection keeps its own logger and plugins.

```go
provider := gormotel.FromRaw(gormDB)
```
