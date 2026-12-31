package workload_test

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestWithGracefulShutdown_stopsOnContextCancel(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	err := newWorkload(http.NewServeMux()).WithGracefulShutdown(ctx).Run(freePort(t))

	require.ErrorIs(t, err, context.Canceled)
}

// Not parallel, since the signal reaches every workload running in this process.
func TestWithGracefulShutdown_stopsOnSignal(t *testing.T) { //nolint:paralleltest // see above
	// keeps the signal from killing the test process if the workload isn't listening for it
	guard := make(chan os.Signal, 1)
	signal.Notify(guard, syscall.SIGTERM)
	defer signal.Stop(guard)

	port := freePort(t)
	done := make(chan error, 1)
	server := newWorkload(http.NewServeMux()).WithGracefulShutdown(t.Context())
	go func() { done <- server.Run(port) }()
	waitForPort(t, *port)
	time.Sleep(50 * time.Millisecond) // the signal listener starts alongside the HTTP server

	require.NoError(t, syscall.Kill(os.Getpid(), syscall.SIGTERM))

	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(waitTimeout):
		t.Fatal("workload did not stop after SIGTERM")
	}
}
