package workload

import (
	"log/slog"
	"net/http"

	"github.com/fossapps/common/pkg/logger"
)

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
