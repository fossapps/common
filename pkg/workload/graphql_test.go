package workload_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/99designs/gqlgen/graphql"
	"github.com/stretchr/testify/assert"
	"github.com/vektah/gqlparser/v2"
	"github.com/vektah/gqlparser/v2/ast"
)

func TestWithGraphQL_panicsOnNilSchema(t *testing.T) {
	t.Parallel()

	assert.Panics(t, func() { newWorkload(http.NewServeMux()).WithGraphQL(nil) })
}

func TestWithGraphQL_servesQueriesAndMeasuresResolvers(t *testing.T) {
	t.Parallel()
	server := newWorkload(http.NewServeMux()).WithGraphQL(newStubSchema()).WithMeasurements()

	baseURL, _ := start(t, server)
	code, body := send(t, http.MethodPost, baseURL+"/graphql", `{"query":"{ hello }"}`)
	_, failedBody := send(t, http.MethodPost, baseURL+"/graphql", `{"query":"{ broken }"}`)
	_, metrics := get(t, baseURL+"/internal/metrics")

	assert.Equal(t, http.StatusOK, code)
	assert.JSONEq(t, `{"data":{"hello":"world"}}`, body)
	assert.Contains(t, failedBody, "resolver broke")
	assert.Contains(t, metrics, `graphql_resolver_duration_seconds_count{code="",resolver="hello",status="success"}`)
	assert.Contains(t, metrics, `graphql_resolver_duration_seconds_count{code="",resolver="broken",status="error"}`)
}

func TestWithGraphQL_servesExplorers(t *testing.T) {
	t.Parallel()
	baseURL, _ := start(t, newWorkload(http.NewServeMux()).WithGraphQL(newStubSchema()))

	// unknown paths under /ui/ redirect to the index page
	for _, path := range []string{"/ui", "/ui/graphiql", "/ui/apollo", "/ui/altair", "/ui/unknown"} {
		code, body := get(t, baseURL+path)
		assert.Equal(t, http.StatusOK, code, path)
		assert.Contains(t, body, "<html", path)
	}
}

// stubSchema stands in for the code gqlgen generates, and resolves the first field of a query.
type stubSchema struct{ schema *ast.Schema }

func newStubSchema() *stubSchema {
	source := &ast.Source{Input: "type Query { hello: String, broken: String }"}

	return &stubSchema{schema: gqlparser.MustLoadSchema(source)}
}

func (s *stubSchema) Schema() *ast.Schema { return s.schema }

func (s *stubSchema) Complexity(context.Context, string, string, int, map[string]any) (int, bool) {
	return 0, false
}

func (s *stubSchema) Exec(ctx context.Context) graphql.ResponseHandler {
	operation := graphql.GetOperationContext(ctx)
	fields := graphql.CollectFields(operation, operation.Operation.SelectionSet, []string{"Query"})
	field := fields[0]

	return func(ctx context.Context) *graphql.Response {
		ctx = graphql.WithFieldContext(ctx, &graphql.FieldContext{Object: "Query", Field: field, IsResolver: true})
		result, err := operation.ResolverMiddleware(ctx, func(context.Context) (any, error) {
			if field.Name == "broken" {
				return nil, errors.New("resolver broke")
			}

			return "world", nil
		})
		if err != nil {
			return graphql.ErrorResponse(ctx, "%s", err.Error())
		}
		data, err := json.Marshal(map[string]any{field.Name: result})
		if err != nil {
			return graphql.ErrorResponse(ctx, "%s", err.Error())
		}

		return &graphql.Response{Data: data}
	}
}
