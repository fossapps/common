package workload

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/oklog/run"
)

type Workload struct {
	group       *run.Group
	mux         *http.ServeMux
	config      Config
	middlewares []Middleware
	logger      *slog.Logger
}

type Config struct {
	Name    string
	Version string

	ReadHeaderTimeout *time.Duration
}

func New(mux *http.ServeMux, logger *slog.Logger, cfg Config) *Workload {
	return &Workload{
		group:       &run.Group{},
		mux:         mux,
		logger:      logger,
		config:      cfg,
		middlewares: []Middleware{},
	}
}
