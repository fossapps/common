package syncontainer_test

import (
	"context"
	"crypto/rand"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fossapps/common/pkg/syncontainer"
)

func scrapeMetrics(t *testing.T) string {
	t.Helper()
	recorder := httptest.NewRecorder()
	promhttp.Handler().ServeHTTP(
		recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil),
	)

	return recorder.Body.String()
}

func TestPollingContainer_refreshesUntilContextIsDone(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		counter := 0
		container := syncontainer.NewPollingContainer(func(ctx context.Context) (int, error) {
			counter++

			return counter, nil
		}, syncontainer.Config{
			Name:         "refreshes",
			PollDuration: time.Minute,
		})
		assert.Zero(t, container.GetLatest())

		require.NoError(t, container.Start(ctx))
		assert.Equal(t, 1, container.GetLatest())

		time.Sleep(time.Minute)
		synctest.Wait()
		assert.Equal(t, 2, container.GetLatest())
		assert.Equal(t, time.Now(), container.LastUpdated())

		cancel()
		time.Sleep(time.Hour)
		assert.Equal(t, 2, container.GetLatest())
	})
}

func TestPollingContainer_returnsFirstFailure(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		called := false
		container := syncontainer.NewPollingContainer(func(ctx context.Context) (int, error) {
			if !called {
				called = true

				return 0, assert.AnError
			}

			return 2, nil
		}, syncontainer.Config{Name: "first-failure"})

		err := container.Start(t.Context())
		require.ErrorIs(t, err, assert.AnError)

		time.Sleep(time.Hour)
		assert.Zero(t, container.GetLatest(), "nothing should run in the background")

		require.NoError(t, container.Start(t.Context()))
		assert.Equal(t, 2, container.GetLatest())
	})
}

func TestPollingContainer_keepsValueOnLaterFailures(t *testing.T) {
	t.Parallel()
	name := "later-failure-" + rand.Text() // metrics are global, so they would add up with -count
	synctest.Test(t, func(t *testing.T) {
		counter := 0
		container := syncontainer.NewPollingContainer(func(ctx context.Context) (int, error) {
			counter++

			return counter, lo.Ternary(counter%2 == 0 && counter > 0, assert.AnError, nil)
		}, syncontainer.Config{Name: name})
		require.NoError(t, container.Start(t.Context()))
		startedAt := time.Now()

		time.Sleep(syncontainer.DefaultPollDuration)
		synctest.Wait()
		assert.Equal(t, 1, container.GetLatest())
		assert.Equal(t, startedAt, container.LastUpdated())

		time.Sleep(syncontainer.DefaultPollDuration)
		synctest.Wait()
		assert.Equal(t, 3, container.GetLatest())
	})

	metrics := scrapeMetrics(t)
	assert.Contains(t, metrics,
		`polling_container_refresh_duration_seconds_count{name="`+name+`",status="success"} 2`)
	assert.Contains(t, metrics,
		`polling_container_refresh_duration_seconds_count{name="`+name+`",status="error"} 1`)
	assert.Contains(t, metrics, `polling_container_last_success_timestamp_seconds{name="`+name+`"}`)
}

func TestPollingContainer_timesOutFactory(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		container := syncontainer.NewPollingContainer(func(ctx context.Context) (int, error) {
			<-ctx.Done()

			return 0, ctx.Err()
		}, syncontainer.Config{Name: "timeout", FactoryTimeout: time.Second})
		startedAt := time.Now()

		require.ErrorIs(t, container.Start(t.Context()), context.DeadlineExceeded)
		assert.Equal(t, time.Second, time.Since(startedAt))
	})
}

func TestPollingContainer_recoversFromPanics(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		counter := 0
		container := syncontainer.NewPollingContainer(func(ctx context.Context) (int, error) {
			counter++
			if counter == 2 {
				panic("intentional panic")
			}

			return counter, nil
		}, syncontainer.Config{Name: "panics"})
		require.NoError(t, container.Start(t.Context()))

		time.Sleep(syncontainer.DefaultPollDuration)
		synctest.Wait()
		assert.Equal(t, 1, container.GetLatest())

		time.Sleep(syncontainer.DefaultPollDuration)
		synctest.Wait()
		assert.Equal(t, 3, container.GetLatest())
	})
}
