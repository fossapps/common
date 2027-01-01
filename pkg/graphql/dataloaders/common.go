// Package dataloaders provides generic dataloaders which batch lookups by key, to avoid N+1 queries in GraphQL
// resolvers. It's built on top of github.com/graph-gophers/dataloader/v7.
//
// Create loaders for each request instead of sharing them, because a batch runs with the context of its
// first caller.
package dataloaders

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/graph-gophers/dataloader/v7"
)

const (
	// MaxBatchSize is the maximum number of keys collected into a single batch call.
	MaxBatchSize = 100
	// WaitTime is how long a loader waits to accumulate keys before dispatching a batch.
	WaitTime = 10 * time.Millisecond
)

// KeyFunc extracts the key a value was requested by.
type KeyFunc[TKey comparable, TValue any] = func(TValue) TKey

// BatchFunc fetches the values for all keys at once. They can be in any order, and keys without a value can be
// left out. An error is returned to every caller in the batch.
type BatchFunc[TKey comparable, TValue any] = func(ctx context.Context, keys []TKey) ([]TValue, error)

// Loader is satisfied by the loaders that Single and Many return, with *V and []V as TValue respectively.
type Loader[TKey comparable, TValue any] interface {
	// Load queues key for the next batch, and returns a function which blocks until its value is available.
	Load(ctx context.Context, key TKey) dataloader.Thunk[TValue]
}

// stabilizeKeys function tries it's best to stabilize keys.
// It doesn't guarantee any order, BUT for a given set of inputs, it tries to return same set of outputs.
// For the most part, it tries to basically arrange in order, but that may not be a guarantee.
// This is specially nice when it comes to caching the entire dataloader response to make the cache hit ratio high.
//
// The input is left untouched, because the dataloader matches results to keys by position.
func stabilizeKeys[T comparable](keys []T) []T {
	sorted := slices.Clone(keys)
	slices.SortStableFunc(sorted, func(left, right T) int {
		return strings.Compare(fmt.Sprintf("%#v", left), fmt.Sprintf("%#v", right))
	})

	return sorted
}
