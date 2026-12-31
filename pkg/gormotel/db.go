// Package gormotel connects GORM to PostgreSQL, with read replicas and logging that follows the request context.
//
// Every query is labelled with the repository and method it comes from. The labels are meant for
// OpenTelemetry spans, but the tracing plugin isn't registered yet, so no spans are created for now.
package gormotel

import (
	"context"
	"fmt"
	"time"

	"github.com/samber/lo"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/plugin/dbresolver"
)

type dbContainer struct {
	db       *gorm.DB
	repoName string
}

func (d dbContainer) WithRepository(repoName string) DBTracer {
	return &dbContainer{
		db:       d.db,
		repoName: repoName,
	}
}

func (d dbContainer) WithContext(ctx context.Context, methodName string) *gorm.DB {
	traceCtx := context.WithValue(ctx, ctxKey{}, ctxDetails{
		repoName:   d.repoName,
		methodName: methodName,
	})

	return d.db.WithContext(traceCtx)
}

func (d dbContainer) WithPrimary(ctx context.Context, methodName string) *gorm.DB {
	return d.WithContext(ctx, methodName).Clauses(dbresolver.Write).Session(&gorm.Session{})
}

// DBConfig configures the connections and query logging for New.
type DBConfig struct {
	// Primary is the DSN of the primary database.
	Primary string
	// ReadReplicas are the DSNs of the read replicas, used in round-robin order. Leave it empty to use the
	// primary for everything.
	ReadReplicas []string
	// IgnoreRecordNotFoundError stops gorm.ErrRecordNotFound from being logged as an error.
	IgnoreRecordNotFoundError bool
	// SlowThreshold is the duration above which a query is logged as a warning. Zero turns this off.
	SlowThreshold time.Duration
}

// FromRaw wraps an existing GORM connection, keeping its logger and plugins. It's useful in tests, or when the
// connection needs options that New doesn't have.
func FromRaw(db *gorm.DB) RepositoryProvider {
	return &dbContainer{
		db: db,
	}
}

// New connects to the primary and its read replicas. Queries are logged with the logger that loggerFor
// returns for their context, such as logger.FromContext to include the attributes of the current request.
// Only failed and slow queries are logged, without their parameters.
func New(cfg DBConfig, loggerFor LoggerFactory) (RepositoryProvider, error) {
	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		DSN: cfg.Primary,
	}), &gorm.Config{
		Logger: newLogger(cfg, loggerFor),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to db: %w", err)
	}
	if len(cfg.ReadReplicas) == 0 {
		return &dbContainer{db: gormDB}, nil
	}
	err = gormDB.Use(dbresolver.Register(dbresolver.Config{
		Replicas: lo.Map(cfg.ReadReplicas, func(item string, index int) gorm.Dialector {
			return postgres.Open(item)
		}),
		Policy:            dbresolver.StrictRoundRobinPolicy(),
		TraceResolverMode: true,
	}))
	if err != nil {
		return nil, fmt.Errorf("failed setting up read replicas: %w", err)
	}
	// add tracing.NewPlugin once the following PRs merge:
	// https://github.com/go-gorm/opentelemetry/pull/77
	// https://github.com/go-gorm/opentelemetry/pull/78 (best to also have this merged)
	// also make sure there's a new release (the guy isn't making releases)

	return &dbContainer{db: gormDB}, nil
}
