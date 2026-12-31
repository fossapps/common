// Package restify turns typed functions into JSON HTTP handlers.
//
// Handlers respond with a 200 and the encoded result, a 400 if the input can't be read, or a 500 if the function fails.
// Error responses have no body. The causes of a 500 are logged with logger.FromContext, while a 400 isn't logged.
package restify

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/fossapps/common/pkg/logger"
)

// Mutating returns a handler that decodes the JSON request body into TIn, and responds with the result of work.
// Bodies that are invalid or larger than maxBytes are rejected with a 400. The decoded input isn't validated further.
func Mutating[TIn any, TOut any](
	maxBytes int64,
	work func(ctx context.Context, input TIn) (TOut, error),
) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// we can also do content negotiation, but let's keep that for later.
		w.Header().Set("Content-Type", "application/json")
		var inputVar TIn
		err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBytes)).Decode(&inputVar)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)

			return
		}
		respond(w, r, inputVar, work)
		// now we have the input variable. (todo: leave the validation for now, we'll add it soon)
	})
}

// Querying returns a handler for requests without a body, such as GET. inputParser builds the input from the request,
// for example from its query or path parameters. If it returns an error, the response is a 400 and work isn't called.
func Querying[TIn any, TOut any](
	inputParser func(ctx context.Context, r *http.Request) (TIn, error),
	work func(ctx context.Context, input TIn) (TOut, error),
) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		inputVar, err := inputParser(r.Context(), r)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)

			return
		}
		respond(w, r, inputVar, work)
	},
	)
}

// respond runs work and writes its result as JSON. The result is encoded before anything is written,
// so that a failure can still be reported with the right status code.
func respond[TIn any, TOut any](
	w http.ResponseWriter,
	r *http.Request,
	input TIn,
	work func(ctx context.Context, input TIn) (TOut, error),
) {
	log := logger.FromContext(r.Context())
	result, err := work(r.Context(), input)
	if err != nil {
		log.Error("request failed", "error", err)
		w.WriteHeader(http.StatusInternalServerError)

		return
	}
	body, err := json.Marshal(result)
	if err != nil {
		log.Error("failed to encode json", "error", err)
		w.WriteHeader(http.StatusInternalServerError)

		return
	}
	_, err = w.Write(body)
	if err != nil {
		log.Error("failed to write json", "error", err)
	}
}
