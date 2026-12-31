# workload

`workload` runs an HTTP server together with gRPC, GraphQL, or anything custom under a single lifecycle powered by [`oklog/run`](https://github.com/oklog/run). When one part stops, everything else is shut down too.

Nothing is enabled by default: each feature is added with a `With...` method, and `Run` starts everything.

## Quick start

```go
import (
    "github.com/fossapps/common/pkg/logger"
    "github.com/fossapps/common/pkg/workload"
)

mux := http.NewServeMux()

server := workload.New(mux, logger.Default(slog.LevelInfo), workload.Config{
    Name:    "my-service",
    Version: "1.0.0",
})

err := server.
    WithGracefulShutdown(ctx).
    WithTracing(ctx).
    WithLogging().
    WithRecovery().
    WithMeasurements().
    WithHealthChecks(server.DatabaseCheck(db)).
    WithGraphQL(executableSchema).
    WithGRPC(ctx, []workload.ProtoService{
        {Description: &pb.MyService_ServiceDesc, Implementation: myService},
    }, 50051).
    Run(nil) // blocks until shutdown
```

## Routes

| Route | Added by | Purpose |
|-------|----------|---------|
| `GET /internal/healthz` | `WithHealthChecks` | Health checks ([hellofresh/health-go](https://github.com/hellofresh/health-go)) |
| `GET /internal/metrics` | `WithMeasurements` | Prometheus metrics |
| `/graphql` | `WithGraphQL` | GraphQL endpoint |
| `/ui` | `WithGraphQL` | Links to the GraphiQL, Apollo Sandbox and Altair explorers |

## Lifecycle

### `New(mux, logger, config)`

Creates a workload that serves `mux`. `Config.Name` and `Config.Version` identify the service in health checks and traces. `Config.ReadHeaderTimeout` is optional and defaults to 3 seconds.

### `Run(port)`

Starts the HTTP server (port **8080** if `port` is nil) and everything else that was added, then blocks until it has all stopped. It returns the error from whichever part stopped first, or nil if that part stopped without one. In-flight HTTP requests get 3 seconds to finish.

### `WithGracefulShutdown(ctx)`

Shuts down on `SIGINT` or `SIGTERM`, in which case `Run` returns nil. Cancelling `ctx` also shuts down, but `Run` then returns an error wrapping `ctx.Err()`.

A second signal during shutdown kills the process immediately, skipping any remaining cleanup.

### `WithCustom(execute, interrupt)`

Adds anything else that should run alongside the servers. `execute` should block for as long as the work runs, and `interrupt` must make it return. Panics inside `execute` are returned as errors.

### `WithCleanups(cleanups...)`

Runs the given functions in order when shutdown starts. Each receives the error that caused the shutdown, which is nil for a clean one. Parts are interrupted in the order they were added, so cleanups can run before the servers have stopped.

## HTTP middleware

These apply to every route on the mux. The first one added is the outermost.

### `WithLogging()`

Adds a logger to the request context with the origin, method, user agent, host and query. Get it with `logger.FromContext(ctx)`. It doesn't log requests by itself.

### `WithRecovery()`

Responds with a 500 when a handler panics.

### `WithMeasurements()`

Records `http_request_duration_seconds` by method and route pattern. Requests that match no route have an empty `pattern`, and WebSocket connections are skipped.

### `WithTracing(ctx)`

Traces HTTP requests with OpenTelemetry and exports the spans over OTLP. It's configured with environment variables:

| Variable | Description |
|----------|-------------|
| `TRACING_EXPORTER` | Exporting is off when this is empty; any other value turns it on |
| `TRACING_COLLECTOR_ENDPOINT` | Collector URL. The scheme selects the protocol: `http://`, `https://`, `grpc://` or `grpcs://`. Defaults to `http://` when there's no scheme |

HTTP endpoints need the full path, such as `http://collector:4318/v1/traces`. gRPC endpoints only need the host and port, such as `grpc://collector:4317`.

If the configuration is invalid, a warning is logged and the service runs without exporting.

## Servers and health checks

### `WithHealthChecks(checks...)`

Serves the given `health.Config` checks, responding with a 503 when one fails. Panics if a check is invalid, such as one without a name. `DatabaseCheck(db)` returns a ready-made check that pings a `*sql.DB`.

### `WithGraphQL(schema)`

Serves a [gqlgen](https://gqlgen.com) schema over GET, POST and OPTIONS, with introspection enabled and a cache of 1,000 parsed queries. Panics if `schema` is nil.

Each resolver is logged, traced, and recorded in `graphql_resolver_duration_seconds`. The metric is only exposed when `WithMeasurements` is added.

### `WithGRPC(ctx, services, port)`

Serves the given services on `port`, with tracing, logging, panic recovery and [protovalidate](https://github.com/bufbuild/protovalidate) request validation. On shutdown it waits for in-flight calls to finish, without a time limit.

Reflection is enabled unless `KUBERNETES_SERVICE_HOST` is set, so it's off inside Kubernetes.

Errors are converted with `ToStatus`: a `gqlerror.Error` whose `code` extension is a gRPC code name, such as `NOT_FOUND`, gets that code. Every other error is returned as `Internal`.
