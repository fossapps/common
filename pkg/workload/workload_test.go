package workload_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fossapps/common/pkg/workload"
)

const waitTimeout = 5 * time.Second

func TestRun_servesMuxAndStopsCleanly(t *testing.T) {
	t.Parallel()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /items", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("items")) })

	baseURL, stop := start(t, newWorkload(mux))
	code, body := get(t, baseURL+"/items")

	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, "items", body)
	require.NoError(t, stop())
}

func TestRun_failsWhenPortIsTaken(t *testing.T) {
	t.Parallel()
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", ":0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })

	err = newWorkload(http.NewServeMux()).Run(portOf(t, listener))

	require.ErrorContains(t, err, "workload startup failed")
}

func TestWithCustom_errorStopsTheWorkload(t *testing.T) {
	t.Parallel()
	errCustom := errors.New("custom failed")

	err := newWorkload(http.NewServeMux()).
		WithCustom(func() error { return errCustom }, func(error) {}).
		Run(freePort(t))

	require.ErrorIs(t, err, errCustom)
}

func TestWithCustom_convertsPanicToError(t *testing.T) {
	t.Parallel()

	err := newWorkload(http.NewServeMux()).
		WithCustom(func() error { panic("intentional panic") }, func(error) {}).
		Run(freePort(t))

	require.ErrorContains(t, err, "panic: intentional panic")
}

func TestWithCleanups_runsInOrderWithInterruptReason(t *testing.T) {
	t.Parallel()
	errCustom := errors.New("custom failed")
	var calls []string
	cleanup := func(name string) func(error) {
		return func(reason error) { calls = append(calls, fmt.Sprintf("%s: %v", name, reason)) }
	}

	err := newWorkload(http.NewServeMux()).
		WithCleanups(cleanup("first"), cleanup("second")).
		WithCustom(func() error { return errCustom }, func(error) {}).
		Run(freePort(t))

	require.ErrorIs(t, err, errCustom)
	assert.Equal(t, []string{"first: custom failed", "second: custom failed"}, calls)
}

func newWorkload(mux *http.ServeMux) *workload.Workload {
	return newWorkloadWithLog(mux, io.Discard)
}

func newWorkloadWithLog(mux *http.ServeMux, output io.Writer) *workload.Workload {
	log := slog.New(slog.NewTextHandler(output, &slog.HandlerOptions{Level: slog.LevelDebug}))

	return workload.New(mux, log, workload.Config{Name: "test-service", Version: "1.2.3"})
}

// start runs the workload until stop is called, or the test ends. It returns once the HTTP server accepts connections.
// stop waits for the workload to finish and returns the error from Run.
func start(t *testing.T, server *workload.Workload) (string, func() error) {
	t.Helper()
	port := freePort(t)
	ctx, cancel := context.WithCancel(context.Background())
	server.WithCustom(func() error {
		<-ctx.Done()

		return nil
	}, func(error) { cancel() })

	var runErr error
	done := make(chan struct{})
	go func() {
		defer close(done)
		runErr = server.Run(port)
	}()
	stop := func() error {
		cancel()
		select {
		case <-done:
			return runErr
		case <-time.After(waitTimeout):
			return errors.New("workload did not stop in time")
		}
	}
	t.Cleanup(func() { _ = stop() })
	waitForPort(t, *port)

	return fmt.Sprintf("http://localhost:%d", *port), stop
}

func waitForPort(t *testing.T, port uint) {
	t.Helper()
	require.Eventually(t, func() bool {
		conn, err := (&net.Dialer{}).DialContext(t.Context(), "tcp", fmt.Sprintf("localhost:%d", port))
		if err != nil {
			return false
		}

		return conn.Close() == nil
	}, waitTimeout, 10*time.Millisecond, "nothing is listening on port %d", port)
}

func freePort(t *testing.T) *uint {
	t.Helper()
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", ":0")
	require.NoError(t, err)
	require.NoError(t, listener.Close())

	return portOf(t, listener)
}

func portOf(t *testing.T, listener net.Listener) *uint {
	t.Helper()
	addr, ok := listener.Addr().(*net.TCPAddr)
	require.True(t, ok, "unexpected address type: %T", listener.Addr())

	return new(uint(addr.Port)) //nolint:gosec // ports are never negative
}

func get(t *testing.T, url string) (int, string) {
	t.Helper()

	return send(t, http.MethodGet, url, "")
}

func send(t *testing.T, method string, url string, body string) (int, string) {
	t.Helper()
	request, err := http.NewRequestWithContext(t.Context(), method, url, bytes.NewBufferString(body))
	require.NoError(t, err)
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	require.NoError(t, err)
	defer func() { _ = response.Body.Close() }()
	content, err := io.ReadAll(response.Body)
	require.NoError(t, err)

	return response.StatusCode, string(content)
}
