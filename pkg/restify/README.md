# restify

`restify` turns typed functions into JSON HTTP handlers, so that they don't have to deal with decoding, encoding and status codes.

## Quick start

```go
import "github.com/fossapps/common/pkg/restify"

type CreateUserInput struct {
    Name string `json:"name"`
}

type GetUserInput struct {
    ID string
}

type User struct {
    ID   string `json:"id"`
    Name string `json:"name"`
}

func createUser(ctx context.Context, input CreateUserInput) (User, error) { /* ... */ }
func getUser(ctx context.Context, input GetUserInput) (User, error)       { /* ... */ }

func parseGetUser(_ context.Context, r *http.Request) (GetUserInput, error) {
    return GetUserInput{ID: r.PathValue("id")}, nil
}

const maxBodyBytes = 1 << 20 // 1 MiB

mux := http.NewServeMux()
mux.Handle("POST /users", restify.Mutating(maxBodyBytes, createUser))
mux.Handle("GET /users/{id}", restify.Querying(parseGetUser, getUser))
```

The types are inferred from the functions. Handlers don't check the HTTP method, so set it in the route.

## Handlers

### `Mutating(maxBytes, work)`

Decodes the JSON request body and passes it to `work`. Use it for requests with a body, such as POST, PUT and PATCH. Bodies larger than `maxBytes` are rejected.

The input is only decoded. Unknown fields are ignored and missing ones are left at their zero value, so `work` has to validate it.

### `Querying(inputParser, work)`

Passes the result of `inputParser` to `work`. Use it for requests without a body, such as GET and DELETE. The parser reads the input from path values, query parameters or headers, and returns an error if it's invalid.

## Responses

| Status | When | Body |
|--------|------|------|
| `200` | `work` succeeded | The result as JSON |
| `400` | The body is invalid or too large, or `inputParser` failed | Empty |
| `500` | `work` failed, or its result can't be encoded | Empty |

Errors are never sent to the client. The cause of a 500 is logged using [`logger.FromContext`](../logger/README.md), but a 400 isn't logged.

There's currently no way to respond with another status, such as a 404. Write a regular `http.Handler` when you need one.
