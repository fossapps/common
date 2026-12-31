# logger

`logger` provides a JSON [`slog`](https://pkg.go.dev/log/slog) logger, and HTTP middleware that gives each request its own logger.

## Quick start

```go
import "github.com/fossapps/common/pkg/logger"

log := logger.Default(slog.LevelInfo)
log.Info("service started", "port", 8080)
```

`Default` writes JSON to stdout, including the source file and line of each log call. Anything below the given level is dropped.

## Request loggers

`Handler` stores a logger in the context of each request. Its second argument can add attributes, which then appear on everything logged for that request:

```go
withLogger := logger.Handler(log, func(r *http.Request, log *slog.Logger) *slog.Logger {
    return log.With("method", r.Method, "path", r.URL.Path)
})

http.ListenAndServe(":8080", withLogger(mux))
```

Pass `nil` instead of the function to use the logger as it is. The middleware doesn't log requests by itself.

Get the logger anywhere the context is available:

```go
func getItem(w http.ResponseWriter, r *http.Request) {
    logger.FromContext(r.Context()).Info("getting item")
}
```

> [!NOTE]
> If the context has no logger, `FromContext` returns `Default(slog.LevelWarn)`. It's safe to use, but **info and debug logs are dropped**. Check that the middleware is installed if logs are missing.

Services using [`workload`](../workload/README.md) don't need to set this up, since `WithLogging` installs the middleware with a standard set of attributes.
