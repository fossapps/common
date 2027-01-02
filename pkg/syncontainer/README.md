# syncontainer

`syncontainer` holds values in memory, so that reading them is instant and can't fail. A value can be replaced by hand, or refreshed in the background by a poller.

It suits data that rarely changes and that a service can't work without, such as JWT signing keys, static rows from a database, or content from a CMS.

## Quick start

```go
import "github.com/fossapps/common/pkg/syncontainer"

signingKeys := syncontainer.NewPollingContainer(
    func(ctx context.Context) ([]Key, error) { return db.SigningKeys(ctx) },
    syncontainer.Config{Name: "signing-keys"},
)

// Fetches the first value, then refreshes it in the background until ctx is done.
if err := signingKeys.Start(ctx); err != nil {
    return err
}

keys := signingKeys.GetLatest() // no I/O, and no error to handle
```

## `PollingContainer`

| `Config` field | Default | Purpose |
|----------------|---------|---------|
| `Name` | none | Identifies the container in logs and metrics. Always set it, to a name that's unique within the service, since it isn't checked |
| `PollDuration` | 30 s | Time between refreshes |
| `FactoryTimeout` | 5 s | Limit for each call to the factory function |

### `Start(ctx)`

Waits for the first value, so the container is never empty once `Start` succeeds.

- **If the first fetch fails**, `Start` returns the error and nothing runs in the background. It can be called again to retry.
- **If a later refresh fails**, the container keeps its last value and tries again at the next poll. The error is logged with [`logger.FromContext`](../logger/README.md) and counted in the metrics.
- **If the factory function panics**, the panic is turned into an error and handled as above, except that it isn't counted in the metrics.

Don't call `Start` again once it has succeeded, because each successful call starts another polling loop.

> [!IMPORTANT]
> Polling stops when `ctx` is done, so pass a context that lives as long as the service, not one with a startup timeout.

The factory function must return when its context is done. Refreshes never overlap, so one that hangs also blocks all later ones.

### Metrics

| Metric | Type | Labels |
|--------|------|--------|
| `polling_container_refresh_duration_seconds` | Histogram | `name`, `status` (`success` or `error`) |
| `polling_container_last_success_timestamp_seconds` | Gauge | `name` |

A refresh that is interrupted because `ctx` is done counts as an `error`, although it isn't logged.

The metrics are registered with the default Prometheus registry, which [`workload`](../workload/README.md) serves when `WithMeasurements` is used.

Since failed refreshes don't affect readers, alert on the age of the data to notice them:

```promql
time() - polling_container_last_success_timestamp_seconds > 300
```

## `Container`

`PollingContainer` is built on `Container`, which can also be used by itself when values arrive some other way, such as from a message queue. Its zero value is ready to use:

```go
var settings syncontainer.Container[Settings]

settings.ReplaceValue(newSettings)
settings.GetLatest()   // the zero value of Settings if it was never set
settings.LastUpdated() // the zero time if it was never set
```

Both types are safe for concurrent use, but only the container itself is synchronized. Readers of a pointer, map or slice all share the same data, so **don't modify what `GetLatest` returns**. Replace the value instead.
