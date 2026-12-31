package workload

import (
	"github.com/go-chi/chi/v5/middleware"
)

// WithRecovery responds with a 500 when an HTTP handler panics, and prints the stack trace to stderr.
func (w *Workload) WithRecovery() *Workload {
	// without changing the type of w.mux, how do I do this?
	w.middlewares = append(w.middlewares, middleware.Recoverer)

	return w
}
