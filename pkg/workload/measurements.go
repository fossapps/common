package workload

import (
	"net/http"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var duration = promauto.NewHistogramVec( //nolint:gochecknoglobals // measurement code is okay to be global
	prometheus.HistogramOpts{
		Name: "http_request_duration_seconds",
		Buckets: []float64{
			0.005, // 5ms
			0.01,  // 10ms
			0.015, // 15ms
			0.03,  // 30ms
			0.05,  // 50ms
			0.075, // 75ms
			0.1,   // 100ms
			0.2,   // 200ms
			0.25,  // 250ms
			0.3,   // 300ms
			0.5,   // 500ms
			0.8,   // 800ms
			1,
			2,
			5,
			10,
		},
		Help: "HTTP request duration in seconds",
	}, []string{"method", "pattern"})

func timeHTTPRequest(method string) func(pattern string) time.Duration {
	startTime := time.Now()

	return func(pattern string) time.Duration {
		elapsedTime := time.Since(startTime)
		duration.WithLabelValues(method, pattern).Observe(elapsedTime.Seconds())

		return elapsedTime
	}
}

func isWebSocketRequest(r *http.Request) bool {
	return strings.EqualFold(r.Header.Get("Upgrade"), "websocket")
}

func (w *Workload) measurementHandler(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		// Upgraded connections (e.g. GraphQL subscriptions over WebSocket) stay open for minutes,
		// so their lifetime is not a request duration and would pin the histogram's upper buckets.
		if isWebSocketRequest(request) {
			handler.ServeHTTP(writer, request)

			return
		}

		cb := timeHTTPRequest(request.Method)
		_, pattern := w.mux.Handler(request)
		handler.ServeHTTP(writer, request)
		cb(getPathWithoutVerb(pattern, request.Method))
	})
}

func getPathWithoutVerb(path string, method string) string {
	return strings.TrimPrefix(path, method+" ")
}

// WithMeasurements records the http_request_duration_seconds histogram by method and route pattern, and serves all
// Prometheus metrics on GET /internal/metrics. WebSocket connections aren't measured.
func (w *Workload) WithMeasurements() *Workload {
	w.middlewares = append(w.middlewares, w.measurementHandler)
	w.mux.Handle("GET /internal/metrics", promhttp.Handler())

	return w
}
