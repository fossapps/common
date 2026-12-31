package logger

import (
	"context"
	"log/slog"
	"net/http"
)

type loggerCtxKey struct{}

// LogEnrichFunc returns the logger to use for a request, usually the given logger with attributes added to it.
type LogEnrichFunc = func(*http.Request, *slog.Logger) *slog.Logger

// Handler returns middleware that stores a logger in the context of each request, for FromContext to retrieve.
// The logger is the result of attributeExtractor, or log itself if attributeExtractor is nil.
// It doesn't log requests by itself.
func Handler(log *slog.Logger, attributeExtractor LogEnrichFunc) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if attributeExtractor == nil {
				next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), loggerCtxKey{}, log.With())))

				return
			}
			requestLog := attributeExtractor(r, log)
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), loggerCtxKey{}, requestLog)))
		})
	}
}

// FromContext returns the logger stored by Handler. Without one it returns Default at warn level, so it's never nil,
// but info and debug logs are dropped.
func FromContext(ctx context.Context) *slog.Logger {
	val, found := ctx.Value(loggerCtxKey{}).(*slog.Logger)
	if !found {
		return Default(slog.LevelWarn)
	}

	return val
}
