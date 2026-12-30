package workload_test

import (
	"bytes"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWithTracing_isDisabledWhenMisconfigured(t *testing.T) {
	tests := map[string]struct{ exporter, endpoint, wantLog string }{
		"exporter not set":     {wantLog: "TRACING_EXPORTER is not set"},
		"endpoint not set":     {exporter: "otlp", wantLog: "invalid tracing collector endpoint"},
		"unsupported protocol": {exporter: "otlp", endpoint: "ftp://localhost", wantLog: "unsupported tracing collector"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Setenv("TRACING_EXPORTER", test.exporter)
			t.Setenv("TRACING_COLLECTOR_ENDPOINT", test.endpoint)
			mux := http.NewServeMux()
			mux.HandleFunc("GET /items", func(http.ResponseWriter, *http.Request) {})
			var output bytes.Buffer

			baseURL, stop := start(t, newWorkloadWithLog(mux, &output).WithTracing(t.Context()))
			code, _ := get(t, baseURL+"/items")
			require.NoError(t, stop())

			assert.Equal(t, http.StatusOK, code)
			assert.Contains(t, output.String(), test.wantLog)
		})
	}
}
