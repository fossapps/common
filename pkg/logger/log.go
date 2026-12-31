package logger

import (
	"log/slog"
	"os"
	"runtime"
	"strings"
)

func Default(level slog.Level) *slog.Logger {
	_, file, _, _ := runtime.Caller(0) //nolint:dogsled // we only care for file

	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: strings.HasSuffix(file, ".go"), // only add source on local development
		Level:     level,
	}))
}
