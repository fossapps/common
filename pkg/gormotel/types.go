package gormotel

import (
	"context"

	"gorm.io/gorm"
)

type DBTracer interface {
	WithContext(ctx context.Context, methodName string) *gorm.DB
	WithPrimary(ctx context.Context, methodName string) *gorm.DB
}

type RepositoryProvider interface {
	WithRepository(repoName string) DBTracer
}

type ctxDetails struct {
	repoName   string
	methodName string
}
type ctxKey struct{}
