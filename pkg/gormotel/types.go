package gormotel

import (
	"context"

	"gorm.io/gorm"
)

// DBTracer creates GORM sessions for a single repository. The methodName given to each session identifies the
// repository method running the query. It's stored in the context for tracing, which isn't enabled yet.
type DBTracer interface {
	// WithContext returns a session bound to ctx. If there are read replicas, reads go to them and writes go to
	// the primary.
	WithContext(ctx context.Context, methodName string) *gorm.DB
	// WithPrimary is like WithContext, but also reads from the primary. Use it when a read can't tolerate
	// replication lag, such as reading a row right after writing it.
	WithPrimary(ctx context.Context, methodName string) *gorm.DB
}

// RepositoryProvider holds a database connection, and hands out a DBTracer to each repository using it.
type RepositoryProvider interface {
	// WithRepository returns a DBTracer for the repository called repoName, sharing the same connection.
	WithRepository(repoName string) DBTracer
}

type ctxDetails struct {
	repoName   string
	methodName string
}
type ctxKey struct{}
