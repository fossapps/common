package testcontainers

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	testredis "github.com/testcontainers/testcontainers-go/modules/redis"
)

// InitializeRedis starts a new Redis container and returns a client connected to it. The container is terminated when
// the test ends, but closing the client is up to the caller. The test fails immediately if anything goes wrong.
func InitializeRedis(tb testing.TB) *redis.Client {
	tb.Helper()
	redisContainer, err := testredis.Run(tb.Context(), "redis:8")
	require.NoError(tb, err)
	port, err := redisContainer.MappedPort(tb.Context(), "6379/tcp")
	require.NoError(tb, err)
	tb.Cleanup(func() {
		ctx, cancelFn := context.WithTimeout(context.Background(), time.Second*10) //nolint:mnd //this is readable
		require.NotNil(tb, cancelFn)
		err := redisContainer.Terminate(ctx)
		require.NoError(tb, err)
	})

	return redis.NewClient(&redis.Options{Addr: "localhost:" + port.Port()})
}
