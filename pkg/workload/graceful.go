package workload

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

// WithGracefulShutdown shuts down on SIGINT or SIGTERM, making Run return nil. It also shuts down when ctx is done, but
// then Run returns an error wrapping ctx.Err(). A second signal during shutdown kills the process.
func (w *Workload) WithGracefulShutdown(ctx context.Context) *Workload {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	w.add(func() error {
		select {
		case <-ctx.Done():
			return fmt.Errorf("context cancelled: %w", ctx.Err())
		case <-sigCh:
			return nil
		}
	}, func(givenErr error) {
		signal.Stop(sigCh)
		close(sigCh)
	})

	return w
}
