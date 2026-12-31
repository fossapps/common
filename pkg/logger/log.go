// Package logger provides a JSON slog logger, and HTTP middleware which puts a logger for each request in its context.
package logger

import (
	"log/slog"
	"os"
	"runtime"
	"strings"
)

// Default returns a logger which writes JSON to stdout, including the source location of each log call.
// Records below level are dropped.
func Default(level slog.Level) *slog.Logger {
	_, file, _, _ := runtime.Caller(0) //nolint:dogsled // we only care for file

	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: strings.HasSuffix(file, ".go"), // only add source on local development
		Level:     level,
	}))
}
