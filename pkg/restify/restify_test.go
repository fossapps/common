package restify_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fossapps/common/pkg/logger"
	"github.com/fossapps/common/pkg/restify"
)

const maxBytes = 64

type greetInput struct {
	Name string `json:"name"`
}

type greetOutput struct {
	Greeting string `json:"greeting"`
}

func TestMutating_respondsWithResult(t *testing.T) {
	t.Parallel()

	response := serve(t, restify.Mutating(maxBytes, greet), "/", `{"name":"Sam"}`)

	assert.Equal(t, http.StatusOK, response.Code)
	assert.Equal(t, "application/json", response.Header().Get("Content-Type"))
	assert.JSONEq(t, `{"greeting":"hello Sam"}`, response.Body.String())
}

func TestMutating_rejectsInvalidBody(t *testing.T) {
	t.Parallel()
	tests := map[string]string{
		"empty":      ``,
		"malformed":  `{"name":`,
		"wrong type": `{"name":1}`,
		"too large":  `{"name":"` + strings.Repeat("a", maxBytes) + `"}`,
	}
	for name, body := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			handler := restify.Mutating(maxBytes, func(context.Context, greetInput) (greetOutput, error) {
				t.Error("work shouldn't run with an invalid body")

				return greetOutput{}, nil
			})

			assert.Equal(t, http.StatusBadRequest, serve(t, handler, "/", body).Code)
		})
	}
}

func TestMutating_hidesErrorFromClient(t *testing.T) {
	t.Parallel()

	response := serve(t, restify.Mutating(maxBytes, failToGreet), "/", `{"name":"Sam"}`)

	assert.Equal(t, http.StatusInternalServerError, response.Code)
	assert.Empty(t, response.Body.String())
}

func TestQuerying_respondsWithResult(t *testing.T) {
	t.Parallel()

	response := serve(t, restify.Querying(parseName, greet), "/?name=Sam", "")

	assert.Equal(t, http.StatusOK, response.Code)
	assert.Equal(t, "application/json", response.Header().Get("Content-Type"))
	assert.JSONEq(t, `{"greeting":"hello Sam"}`, response.Body.String())
}

func TestQuerying_rejectsInvalidInput(t *testing.T) {
	t.Parallel()
	handler := restify.Querying(parseName, func(context.Context, greetInput) (greetOutput, error) {
		t.Error("work shouldn't run with invalid input")

		return greetOutput{}, nil
	})

	assert.Equal(t, http.StatusBadRequest, serve(t, handler, "/", "").Code)
}

func TestQuerying_hidesErrorFromClient(t *testing.T) {
	t.Parallel()

	response := serve(t, restify.Querying(parseName, failToGreet), "/?name=Sam", "")

	assert.Equal(t, http.StatusInternalServerError, response.Code)
	assert.Empty(t, response.Body.String())
}

func TestHandlers_logFailures(t *testing.T) {
	t.Parallel()
	unencodable := func(context.Context, greetInput) (float64, error) { return math.NaN(), nil }
	tests := map[string]struct {
		handler http.Handler
		wantLog string
	}{
		"mutating, work fails":         {restify.Mutating(maxBytes, failToGreet), "database password is wrong"},
		"querying, work fails":         {restify.Querying(parseName, failToGreet), "database password is wrong"},
		"mutating, unencodable result": {restify.Mutating(maxBytes, unencodable), "failed to encode json"},
		"querying, unencodable result": {restify.Querying(parseName, unencodable), "failed to encode json"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var logs bytes.Buffer
			withLogger := logger.Handler(slog.New(slog.NewTextHandler(&logs, nil)), nil)

			response := serve(t, withLogger(test.handler), "/?name=Sam", `{"name":"Sam"}`)

			assert.Equal(t, http.StatusInternalServerError, response.Code)
			assert.Empty(t, response.Body.String())
			assert.Contains(t, logs.String(), test.wantLog)
		})
	}
}

func greet(_ context.Context, input greetInput) (greetOutput, error) {
	return greetOutput{Greeting: "hello " + input.Name}, nil
}

func failToGreet(context.Context, greetInput) (greetOutput, error) {
	return greetOutput{}, errors.New("database password is wrong")
}

func parseName(_ context.Context, r *http.Request) (greetInput, error) {
	name := r.URL.Query().Get("name")
	if name == "" {
		return greetInput{}, errors.New("name is required")
	}

	return greetInput{Name: name}, nil
}

// serve sends body to handler. The method doesn't matter, since choosing it is up to the mux.
func serve(t *testing.T, handler http.Handler, target string, body string) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, target, strings.NewReader(body))
	handler.ServeHTTP(recorder, request)

	return recorder
}
