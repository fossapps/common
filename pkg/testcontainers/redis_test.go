package testcontainers_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fossapps/common/pkg/testcontainers"
)

func TestInitializeRedis_returnsUsableClient(t *testing.T) {
	t.Parallel()
	client := testcontainers.InitializeRedis(t)
	t.Cleanup(func() { assert.NoError(t, client.Close()) })

	require.NoError(t, client.Set(t.Context(), "key", "value", time.Minute).Err())

	value, err := client.Get(t.Context(), "key").Result()
	require.NoError(t, err)
	assert.Equal(t, "value", value)
}
