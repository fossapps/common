package gormotel

import (
	"context"
	"log/slog"

	"gorm.io/gorm/logger"
)

// LoggerFactory returns the logger to use for a query, based on the context the query runs with.
type LoggerFactory = func(ctx context.Context) *slog.Logger

func newLogger(cfg DBConfig, loggerFor LoggerFactory) logger.Interface {
	return logger.NewSlogLogger(slog.New(contextHandler{loggerFor: loggerFor}), logger.Config{
		IgnoreRecordNotFoundError: cfg.IgnoreRecordNotFoundError,
		LogLevel:                  logger.Error,
		ParameterizedQueries:      true,
		SlowThreshold:             cfg.SlowThreshold,
	})
}

// contextHandler passes each record to the logger for its context. GORM's logger is created once at
// startup, so this is what lets queries be logged with the attributes of the request they belong to.
type contextHandler struct {
	loggerFor LoggerFactory
}

func (h contextHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.loggerFor(ctx).Enabled(ctx, level)
}

func (h contextHandler) Handle(ctx context.Context, record slog.Record) error {
	return h.loggerFor(ctx).Handler().Handle(ctx, record) //nolint:wrapcheck // only passes the record on
}

func (h contextHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return contextHandler{loggerFor: func(ctx context.Context) *slog.Logger {
		return slog.New(h.loggerFor(ctx).Handler().WithAttrs(attrs))
	}}
}

func (h contextHandler) WithGroup(name string) slog.Handler {
	return contextHandler{loggerFor: func(ctx context.Context) *slog.Logger {
		return slog.New(h.loggerFor(ctx).Handler().WithGroup(name))
	}}
}
