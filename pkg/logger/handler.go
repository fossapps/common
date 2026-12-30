package logger

import (
	"context"
	"log/slog"
	"net/http"
)

type loggerCtxKey struct{}

type LogEnrichFunc = func(*http.Request, *slog.Logger) *slog.Logger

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

func FromContext(ctx context.Context) *slog.Logger {
	val, found := ctx.Value(loggerCtxKey{}).(*slog.Logger)
	if !found {
		return Default(slog.LevelWarn)
	}

	return val
}
