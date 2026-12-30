package logger_test

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fossapps/common/pkg/logger"
)

func TestHandler_enrichesRequestLogger(t *testing.T) {
	t.Parallel()

	output := serveAndLog(t, func(r *http.Request, log *slog.Logger) *slog.Logger {
		return log.With("path", r.URL.Path)
	})

	assert.Contains(t, output, "msg=handled")
	assert.Contains(t, output, "path=/items")
}

func TestHandler_worksWithoutEnrichFunc(t *testing.T) {
	t.Parallel()

	output := serveAndLog(t, nil)

	assert.Contains(t, output, "msg=handled")
	assert.NotContains(t, output, "path=")
}

func TestFromContext_fallsBackToDefault(t *testing.T) {
	t.Parallel()

	assert.NotNil(t, logger.FromContext(t.Context()))
}

// serveAndLog sends a request to a handler which logs using the logger from its context, and returns what was logged.
func serveAndLog(t *testing.T, enrich logger.LogEnrichFunc) string {
	t.Helper()

	var output bytes.Buffer
	log := slog.New(slog.NewTextHandler(&output, nil))
	handler := logger.Handler(log, enrich)(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		logger.FromContext(r.Context()).Info("handled")
	}))

	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/items", nil)
	handler.ServeHTTP(httptest.NewRecorder(), request)

	return output.String()
}
