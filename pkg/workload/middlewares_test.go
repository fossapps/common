package workload_test

import (
	"bytes"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fossapps/common/pkg/logger"
)

func TestWithLogging_addsRequestAttributes(t *testing.T) {
	t.Parallel()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /items", func(_ http.ResponseWriter, r *http.Request) {
		logger.FromContext(r.Context()).Info("handled")
	})
	var output bytes.Buffer

	baseURL, stop := start(t, newWorkloadWithLog(mux, &output).WithLogging())
	get(t, baseURL+"/items?page=2")
	require.NoError(t, stop()) // also makes it safe to read output

	assert.Contains(t, output.String(), "msg=handled")
	assert.Contains(t, output.String(), "method=GET")
	assert.Contains(t, output.String(), `query="page=2"`)
}

func TestWithRecovery_respondsWithInternalServerError(t *testing.T) {
	t.Parallel()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /panic", func(http.ResponseWriter, *http.Request) { panic("intentional panic") })

	baseURL, _ := start(t, newWorkload(mux).WithRecovery())
	code, _ := get(t, baseURL+"/panic")

	assert.Equal(t, http.StatusInternalServerError, code)
}

func TestWithMeasurements_recordsRequestDuration(t *testing.T) {
	t.Parallel()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /measured/{id}", func(http.ResponseWriter, *http.Request) {})

	baseURL, _ := start(t, newWorkload(mux).WithLogging().WithMeasurements())
	get(t, baseURL+"/measured/1")
	code, metrics := get(t, baseURL+"/internal/metrics")

	assert.Equal(t, http.StatusOK, code)
	assert.Contains(t, metrics, `http_request_duration_seconds_count{method="GET",pattern="/measured/{id}"}`)
}
