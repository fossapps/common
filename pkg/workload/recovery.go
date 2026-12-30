package workload

import (
	"github.com/go-chi/chi/v5/middleware"
)

func (w *Workload) WithRecovery() *Workload {
	// without changing the type of w.mux, how do I do this?
	w.middlewares = append(w.middlewares, middleware.Recoverer)

	return w
}
