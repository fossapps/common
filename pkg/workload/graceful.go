package workload

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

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
