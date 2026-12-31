package workload

import (
	"log/slog"
	"net/http"

	"github.com/fossapps/common/pkg/logger"
)

// WithLogging adds a logger to the context of each HTTP request, for logger.FromContext to retrieve. It includes the
// origin, method, user agent, host and query of the request. Requests aren't logged by themselves.
func (w *Workload) WithLogging() *Workload {
	w.middlewares = append(
		w.middlewares,
		logger.Handler(w.logger, func(request *http.Request, s *slog.Logger) *slog.Logger {
			return s.
				With("origin", request.Header.Get("Origin")).
				With("method", request.Method).
				With("user-agent", request.Header.Get("User-Agent")).
				With("host", request.Host).
				With("query", request.URL.RawQuery)
		}))

	return w
}
