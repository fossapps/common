package workload

import (
	"context"
	"html/template"
	"net/http"
	"time"

	"github.com/99designs/gqlgen/graphql"
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/fossapps/common/pkg/logger"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/vektah/gqlparser/v2/ast"
	"go.opentelemetry.io/otel"
)

const uiIndexPageHTML = `<!DOCTYPE html>
<html>
<head>
  <meta charset="utf-8">
  <title>GraphQL Explorers</title>
  <style>
    *, *::before, *::after { box-sizing: border-box; }
    body {
      margin: 0;
      font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
      background: #0f0f11;
      color: #e8e8ea;
      display: flex;
      flex-direction: column;
      align-items: center;
      justify-content: center;
      min-height: 100vh;
      gap: 12px;
    }
    h1 {
      font-size: 1.1rem; font-weight: 500; color: #888;
      margin: 0 0 20px; letter-spacing: .05em; text-transform: uppercase;
    }
    .cards { display: flex; gap: 16px; flex-wrap: wrap; justify-content: center; }
    a.card {
      display: flex;
      flex-direction: column;
      gap: 6px;
      width: 200px;
      padding: 24px 20px;
      background: #1a1a1f;
      border: 1px solid #2a2a30;
      border-radius: 10px;
      text-decoration: none;
      color: inherit;
      transition: border-color .15s, background .15s;
    }
    a.card:hover { border-color: #555; background: #1f1f26; }
    .card-name { font-size: 1rem; font-weight: 600; }
    .card-desc { font-size: .8rem; color: #666; }
  </style>
</head>
<body>
  <h1>Choose a GraphQL Explorer</h1>
  <div class="cards">
    <a class="card" href="/ui/graphiql">
      <span class="card-name">GraphiQL</span>
      <span class="card-desc">The classic in-browser IDE by the GraphQL Foundation</span>
    </a>
    <a class="card" href="/ui/apollo">
      <span class="card-name">Apollo Sandbox</span>
      <span class="card-desc">Apollo Studio embedded explorer</span>
    </a>
    <a class="card" href="/ui/altair">
      <span class="card-name">Altair</span>
      <span class="card-desc">Feature-rich GraphQL client with subscriptions</span>
    </a>
  </div>
</body>
</html>`

// WithGraphQL serves a gqlgen schema on /graphql, and links to GraphiQL, Apollo Sandbox and Altair on /ui.
// Introspection is always enabled. It panics if schema is nil.
//
// Each resolver is logged, traced, and measured in the graphql_resolver_duration_seconds histogram.
func (w *Workload) WithGraphQL(schema graphql.ExecutableSchema) *Workload {
	if schema == nil {
		panic("schema cannot be nil")
	}
	srv := handler.New(schema)
	srv.AddTransport(transport.Options{})
	srv.AddTransport(transport.GET{})
	srv.AddTransport(transport.POST{})
	srv.SetQueryCache(lru.New[*ast.QueryDocument](1000))
	srv.Use(extension.Introspection{})
	srv.AroundFields(fieldMiddleware)

	// before I do that, all the things like measurements, and everything needs to be done.
	// let's see if we can expose measurements automatically
	w.mux.Handle("/graphql", srv)
	w.mux.Handle("/ui/graphiql", playground.Handler("GraphiQL", "/graphql"))
	w.mux.Handle("/ui/apollo", playground.ApolloSandboxHandler("Apollo Sandbox", "/graphql"))
	w.mux.Handle("/ui/altair", playground.AltairHandler("Altair", "/graphql", nil))
	uiIndexPage := template.Must(template.New("ui").Parse(uiIndexPageHTML))
	w.mux.HandleFunc("/ui", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=UTF-8")
		if err := uiIndexPage.Execute(w, nil); err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
		}
	})
	w.mux.HandleFunc("/ui/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/ui", http.StatusMovedPermanently)
	})

	return w
}

var resolverDuration = promauto.NewHistogramVec( //nolint: gochecknoglobals // this has to be global
	prometheus.HistogramOpts{
		Name: "graphql_resolver_duration_seconds",
		Buckets: []float64{
			0.005, // 5ms
			0.01,  // 10ms
			0.025, // 25ms
			0.05,  // 50ms
			0.1,   // 100ms
			0.25,  // 250ms
			0.5,   // 500ms
			0.8,   // 800ms
			1,
			2,
			5,
			10,
		},
		Help: "Resolver duration in seconds",
	}, []string{"resolver", "status", "code"})

func timeResolver(
	resolver string,
) func(status string, code string) time.Duration {
	startTime := time.Now()

	return func(status string, code string) time.Duration {
		elapsedTime := time.Since(startTime)
		resolverDuration.WithLabelValues(resolver, status, code).Observe(elapsedTime.Seconds())

		return elapsedTime
	}
}

func fieldMiddleware(ctx context.Context, next graphql.Resolver) (any, error) {
	fieldContext := graphql.GetFieldContext(ctx)
	operationContext := graphql.GetOperationContext(ctx)
	if fieldContext == nil || operationContext == nil || !fieldContext.IsResolver {
		return next(ctx)
	}
	log := logger.FromContext(ctx).
		With("operation_name", operationContext.OperationName).
		With("field_name", fieldContext.Field.Name)
	callback := timeResolver(fieldContext.Field.Name)
	ctx, span := otel.GetTracerProvider().Tracer(operationContext.OperationName).Start(ctx, fieldContext.Field.Name)
	defer span.End()

	res, err := next(ctx)
	if err == nil {
		elapsed := callback("success", "")
		log.With("elapsed", elapsed).Info("resolver finished")

		return res, nil
	}
	elapsed := callback("error", "")
	log.With("elapsed", elapsed).Error("resolver failed", "error", err.Error())
	// log the timing information

	return res, err
}
