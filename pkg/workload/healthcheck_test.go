package workload_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"net/http"
	"testing"

	"github.com/hellofresh/health-go/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWithHealthChecks_reportsHealthy(t *testing.T) {
	t.Parallel()
	check := health.Config{Name: "passing", Check: func(context.Context) error { return nil }}

	baseURL, _ := start(t, newWorkload(http.NewServeMux()).WithHealthChecks(check))
	code, body := get(t, baseURL+"/internal/healthz")

	assert.Equal(t, http.StatusOK, code)
	assert.Contains(t, body, "test-service")
}

func TestWithHealthChecks_reportsFailingCheck(t *testing.T) {
	t.Parallel()
	check := health.Config{Name: "failing", Check: func(context.Context) error { return errors.New("down") }}

	baseURL, _ := start(t, newWorkload(http.NewServeMux()).WithHealthChecks(check))
	code, body := get(t, baseURL+"/internal/healthz")

	assert.Equal(t, http.StatusServiceUnavailable, code)
	assert.Contains(t, body, "failing")
}

func TestWithHealthChecks_panicsOnInvalidCheck(t *testing.T) {
	t.Parallel()

	assert.Panics(t, func() { newWorkload(http.NewServeMux()).WithHealthChecks(health.Config{}) })
}

func TestDatabaseCheck_pingsDatabase(t *testing.T) {
	t.Parallel()
	errConnect := errors.New("connection refused")
	server := newWorkload(http.NewServeMux())

	require.NoError(t, server.DatabaseCheck(sql.OpenDB(stubConnector{})).Check(t.Context()))
	require.ErrorIs(t, server.DatabaseCheck(sql.OpenDB(stubConnector{err: errConnect})).Check(t.Context()), errConnect)
}

// stubConnector connects without a real database, or fails with err if it's set.
type stubConnector struct{ err error }

func (c stubConnector) Connect(context.Context) (driver.Conn, error) { return stubConn{}, c.err }
func (c stubConnector) Driver() driver.Driver                        { return nil }

type stubConn struct{ driver.Conn }

func (stubConn) Close() error { return nil }
