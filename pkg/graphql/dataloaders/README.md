# dataloaders

`dataloaders` provides generic, batched dataloader constructors built on top of [`graph-gophers/dataloader/v7`](https://github.com/graph-gophers/dataloader). Use these to solve the N+1 query problem in GraphQL resolvers.

All loaders use the same settings:

| Constant | Value | Purpose |
|----------|-------|---------|
| `MaxBatchSize` | 100 | Maximum keys collected before a batch is dispatched |
| `WaitTime` | 10 ms | How long to wait for additional keys before dispatching |

Within a batch, each key is only requested once, even if several resolvers load it. Nothing is cached after that, so loading a key again later fetches it again.

> [!IMPORTANT]
> Create new loaders for every request. A batch runs with the context of its first caller, so with shared loaders, one request being cancelled could fail the others, and data could be fetched with the wrong user's context.

## Quick start

```go
import "github.com/fossapps/common/pkg/graphql/dataloaders"

loader := dataloaders.Single(
    func(ctx context.Context, ids []int) ([]User, error) { return db.UsersByIDs(ctx, ids) },
    func(u User) int { return u.ID },
)

user, err := loader.Load(ctx, 42)() // Load returns a function that waits for the result
```

The first function fetches all the requested values with a single query. It can return them in any order and leave out the ones that don't exist. The second one returns the key of a value, which is used to hand each value to the caller that asked for it.

If the batch function fails, every caller in that batch gets the error.

## Constructors

### `Single` — one-to-one relationships

Returns a `*dataloader.Loader[TKey, *TValue]`. Each key resolves to at most one value; missing keys resolve to `nil` without an error. If several values have the same key, the last one is used.

```go
loader := dataloaders.Single(
    func(ctx context.Context, ids []int) ([]User, error) {
        return db.UsersByIDs(ctx, ids)
    },
    func(u User) int { return u.ID },
)

// Inside a resolver:
thunk := loader.Load(ctx, userID)
user, err := thunk()
```

### `Many` — one-to-many relationships

Returns a `*dataloader.Loader[TKey, []TValue]`. Each key resolves to a slice of values (`nil` for missing keys), in the order the batch function returned them.

```go
loader := dataloaders.Many(
    func(ctx context.Context, userIDs []int) ([]Post, error) {
        return db.PostsByUserIDs(ctx, userIDs)
    },
    func(p Post) int { return p.UserID },
)

// Inside a resolver:
thunk := loader.Load(ctx, userID)
posts, err := thunk()
```

## Types

```go
// KeyFunc extracts the key a value was requested by.
type KeyFunc[TKey comparable, TValue any] = func(TValue) TKey

// BatchFunc fetches a batch of values by their keys.
type BatchFunc[TKey comparable, TValue any] = func(ctx context.Context, keys []TKey) ([]TValue, error)

// Loader is satisfied by the loaders that Single and Many return, with *V and []V as TValue.
type Loader[TKey comparable, TValue any] interface {
    Load(ctx context.Context, key TKey) dataloader.Thunk[TValue]
}
```

## Usage pattern

Create the loaders in a middleware and store them in the request context, so that all resolvers in a request share them.

```go
type LoaderCtxKey struct{}

type Loaders struct {
    UserByID *dataloader.Loader[int, *User]
    PostsByUserID *dataloader.Loader[int, []Post]
}

func Middleware(db *DB) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            loaders := &Loaders{
                UserByID:      dataloaders.Single(db.UsersByIDs, func(u User) int { return u.ID }),
                PostsByUserID: dataloaders.Many(db.PostsByUserIDs, func(p Post) int { return p.UserID }),
            }
            ctx := context.WithValue(r.Context(), LoaderCtxKey{}, loaders)
            next.ServeHTTP(w, r.WithContext(ctx))
        })
    }
}
```

Then use them in a resolver:

```go
func (r *postResolver) Author(ctx context.Context, post *Post) (*User, error) {
    loaders := ctx.Value(LoaderCtxKey{}).(*Loaders)

    return loaders.UserByID.Load(ctx, post.UserID)()
}
```

gqlgen only runs resolvers concurrently, and so only batches them, when they're resolver methods like this one. Loading keys one by one in a loop creates a batch for each, so use `LoadMany` for that.
