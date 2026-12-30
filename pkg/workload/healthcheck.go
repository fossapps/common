package workload

import (
	"context"
	"database/sql"
	"time"

	"github.com/hellofresh/health-go/v5"
)

func (w *Workload) WithHealthChecks(cfg ...health.Config) *Workload {
	healthCheck, err := health.New(health.WithComponent(health.Component{
		Name:    w.config.Name,
		Version: w.config.Version,
	}))
	if err != nil {
		return w
	}
	for _, cfg := range cfg {
		err := healthCheck.Register(cfg)
		if err != nil {
			panic(err)
		}
	}
	w.mux.Handle("GET /internal/healthz", healthCheck.Handler())

	return w
}

func (w *Workload) DatabaseCheck(sqlDB *sql.DB) health.Config {
	return health.Config{
		Name:      "database",
		Timeout:   time.Second,
		SkipOnErr: false,
		Check: func(ctx context.Context) error {
			return sqlDB.PingContext(ctx)
		},
	}
}
