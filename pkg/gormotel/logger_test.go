package gormotel_test

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fossapps/common/pkg/gormotel"
	"github.com/fossapps/common/pkg/logger"
	"github.com/fossapps/common/pkg/testcontainers"
)

func TestNew_logsQueriesWithRequestAttributes(t *testing.T) {
	t.Parallel()
	provider, err := gormotel.New(gormotel.DBConfig{
		Primary:       testcontainers.InitializeDatabase(t),
		SlowThreshold: 50 * time.Millisecond,
	}, logger.FromContext)
	require.NoError(t, err)
	repository := provider.WithRepository("items")

	first := logsOfRequest(t, "/first", func(ctx context.Context) {
		assert.Error(t, repository.WithContext(ctx, "Find").Exec("SELECT nope WHERE 'a' = ?", "secret").Error)
	})
	second := logsOfRequest(t, "/second", func(ctx context.Context) {
		assert.NoError(t, repository.WithPrimary(ctx, "Sleep").Exec("SELECT pg_sleep(0.1)").Error)
	})
	fast := logsOfRequest(t, "/fast", func(ctx context.Context) {
		assert.NoError(t, repository.WithContext(ctx, "Ping").Exec("SELECT 1").Error)
	})

	assert.Contains(t, first, "level=ERROR")
	assert.Contains(t, first, "path=/first")
	assert.NotContains(t, first, "secret", "query parameters shouldn't be logged")
	assert.Contains(t, second, "level=WARN", "slow queries should be logged")
	assert.Contains(t, second, "path=/second")
	assert.Empty(t, fast)
}

// logsOfRequest runs work inside of an HTTP request which has its own logger, and returns what was logged.
func logsOfRequest(t *testing.T, path string, work func(ctx context.Context)) string {
	t.Helper()
	var logs bytes.Buffer
	withLogger := logger.Handler(
		slog.New(slog.NewTextHandler(&logs, nil)),
		func(r *http.Request, log *slog.Logger) *slog.Logger { return log.With("path", r.URL.Path) },
	)
	handler := withLogger(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { work(r.Context()) }))
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	handler.ServeHTTP(httptest.NewRecorder(), request)

	return logs.String()
}
