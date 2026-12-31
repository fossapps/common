package restify

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/fossapps/common/pkg/logger"
)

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
