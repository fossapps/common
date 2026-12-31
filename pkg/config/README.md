# config

`config` loads JSON, TOML and YAML files into typed Go structs, with defaults, environment variable overrides and validation. It combines [configor](https://github.com/jinzhu/configor) with [validator](https://github.com/go-playground/validator).

## Quick start

Define a struct that mirrors your config file, then call `LoadConfig`:

```go
import "github.com/fossapps/common/pkg/config"

type AppConfig struct {
    Port     int    `json:"port" env:"APP_PORT" default:"8080"`
    DSN      string `json:"dsn" env:"DB_DSN" validate:"required"`
    LogLevel string `json:"log_level" default:"info" validate:"oneof=debug info warn error"`
}

cfg, err := config.LoadConfig[AppConfig]("app.json")
if err != nil {
    log.Fatal(err)
}
```

The format is chosen by the file extension: `.json`, `.toml`, `.yaml` or `.yml`. Use the matching struct tag (`json`, `toml` or `yaml`) to name the fields.

## Where files are loaded from

File names are relative to the first of these that applies:

1. The directory in the `CONFIG_PATH` environment variable, if it's set.
2. `internal/config` in the current Go module, found by walking up from the working directory to the nearest `go.mod`. This is what's used during development and in tests.
3. `/etc/app`, which is where to mount config files in a container.

## Which value wins

From highest to lowest priority:

1. Environment variables
2. Config files, where **the file listed first wins**
3. `default` tags

So list overrides before the files they override:

```go
cfg, err := config.LoadConfig[AppConfig]("overrides.yaml", "base.yaml")
```

> [!IMPORTANT]
> Files that don't exist are skipped without an error. Mark mandatory fields with `validate:"required"` or `required:"true"`, so that a missing file doesn't go unnoticed.

### Environment-specific files

For each file, a variant for the current environment is also loaded if it exists, and overrides that file. For `app.yaml` in production, that's `app.production.yaml`. The environment comes from `CONFIGOR_ENV`, and defaults to `test` in tests and `development` everywhere else.

If neither exists, `app.example.yaml` is used when there is one.

## Environment variables

The `env` tag sets the variable for a field. Without the tag, it's the path to the field in uppercase, prefixed with `CONFIGOR`:

| Field | Variable |
|-------|----------|
| `Port` with `env:"APP_PORT"` | `APP_PORT` |
| `Port` | `CONFIGOR_PORT` |
| `Host` inside of a `DB` struct | `CONFIGOR_DB_HOST` |

Set `CONFIGOR_ENV_PREFIX` to use another prefix. Empty variables are ignored, so they can't be used to clear a value.

## Validation

After everything is loaded, the struct is checked using its `validate` tags. `LoadConfig` returns an error if any of them fail. See the [validator docs](https://pkg.go.dev/github.com/go-playground/validator/v10) for the available rules.
