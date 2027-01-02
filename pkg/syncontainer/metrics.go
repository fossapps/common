package syncontainer

import (
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var refreshDuration = promauto.NewHistogramVec( //nolint:gochecknoglobals // measurement code is okay to be global
	prometheus.HistogramOpts{
		Name: "polling_container_refresh_duration_seconds",
		Buckets: []float64{
			0.005, // 5ms
			0.01,  // 10ms
			0.025, // 25ms
			0.05,  // 50ms
			0.1,   // 100ms
			0.25,  // 250ms
			0.5,   // 500ms
			1,
			2,
			5,
			10,
			30,
		},
		Help: "Duration of polling container refreshes in seconds",
	}, []string{"name", "status"})

var lastSuccess = promauto.NewGaugeVec( //nolint:gochecknoglobals // measurement code is okay to be global
	prometheus.GaugeOpts{
		Name: "polling_container_last_success_timestamp_seconds",
		Help: "Unix time of the last successful polling container refresh",
	}, []string{"name"})

func recordRefresh(name string, startTime time.Time, err error) {
	status := "success"
	if err != nil {
		status = "error"
	}
	refreshDuration.WithLabelValues(name, status).Observe(time.Since(startTime).Seconds())
	if err == nil {
		lastSuccess.WithLabelValues(name).SetToCurrentTime()
	}
}
