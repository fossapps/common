// Package workload runs an HTTP server together with gRPC, GraphQL and custom work under a single lifecycle.
// When one part stops, everything else is shut down too.
//
// Create a Workload with New, add features using its With methods, and start everything with Run.
package workload

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/oklog/run"
)

// Workload is a set of servers and other work that starts and stops together. Create it with New.
// It isn't safe for concurrent use while it's being configured, and it can only be run once.
type Workload struct {
	group       *run.Group
	mux         *http.ServeMux
	config      Config
	middlewares []Middleware
	logger      *slog.Logger
}

// Config describes the service.
type Config struct {
	// Name identifies the service in health checks and traces.
	Name string
	// Version is reported in health checks and traces.
	Version string

	// ReadHeaderTimeout limits how long the HTTP server waits for request headers. It defaults to 3 seconds.
	ReadHeaderTimeout *time.Duration
}

// New creates a Workload that serves mux. Some With methods also register their own routes on mux.
// Nothing starts until Run is called.
func New(mux *http.ServeMux, logger *slog.Logger, cfg Config) *Workload {
	return &Workload{
		group:       &run.Group{},
		mux:         mux,
		logger:      logger,
		config:      cfg,
		middlewares: []Middleware{},
	}
}
