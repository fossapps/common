package workload

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/samber/lo"
)

const defaultReadHeaderTimeout = 3 * time.Second
const defaultPort = 8080

// Middleware wraps an HTTP handler with additional behavior.
type Middleware = func(http.Handler) http.Handler

// Run starts the HTTP server and everything else that was added, then blocks until it has all stopped. The server
// listens on port, or 8080 if it's nil.
//
// It returns the error of whichever part stopped first, or nil if that part stopped without one.
// The HTTP server is the last part to be shut down, and gives requests in progress 3 seconds to finish.
func (w *Workload) Run(port *uint) error {
	var handler http.Handler = w.mux
	// Wrap in reverse, so the first one registered is the outermost.
	for _, middleware := range slices.Backward(w.middlewares) {
		handler = middleware(handler)
	}

	httpServer := &http.Server{
		Addr:              fmt.Sprintf(":%d", lo.FromPtrOr(port, defaultPort)),
		Handler:           handler,
		ReadHeaderTimeout: lo.FromPtrOr(w.config.ReadHeaderTimeout, defaultReadHeaderTimeout),
	}
	w.add(func() error {
		return httpServer.ListenAndServe()
	}, func(interruptReason error) {
		w.logger.Warn("shutting down http server", "reason", interruptReason)
		const timeout = defaultReadHeaderTimeout
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		err := httpServer.Shutdown(ctx)
		if err != nil {
			w.logger.Error("failed to shutdown http server", "error", err)
		}
	})

	err := w.group.Run()
	if err != nil {
		return fmt.Errorf("workload startup failed: %w", err)
	}

	return nil
}
