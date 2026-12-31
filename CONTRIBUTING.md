# Contributing

Thank you for helping to improve `common`. This guide covers how to report issues, set up the project and get a change merged.

By taking part, you agree to follow our [Code of Conduct](./CODE_OF_CONDUCT.md).

## Reporting bugs and requesting features

Search the [existing issues](https://github.com/fossapps/common/issues) first, then [open a new one](https://github.com/fossapps/common/issues/new/choose) using the bug report or feature request form. Don't include passwords, tokens or customer data.

Don't open an issue for a security vulnerability. Follow the [security policy](./SECURITY.md) to report it privately.

For a new package, a breaking change or anything large, open an issue before writing code, so the approach can be agreed first. Small fixes can go straight to a pull request.

## Setting up

You need:

- The Go version given in [`go.mod`](./go.mod), or later
- Docker, running, because some tests start PostgreSQL and Redis containers

Fork the repository if you don't have write access, clone it, and create a branch from `main`:

```bash
git clone git@github.com:fossapps/common.git
cd common
go mod download
git switch -c my-change
```

The linter is registered as a Go tool in `go.mod`, so it doesn't need a separate installation.

## Making a change

- **Packages:** shared code goes in `pkg/<name>`, and the code generation CLI is in `cmd/scaffold`.
- **Compatibility:** other services import these packages, so avoid breaking exported APIs where you can.
- **Documentation:** each package has its own README. Update it when behaviour or the exported API changes. A new package needs a README and a row in the [package table](./README.md#packages).
- **Dependencies:** run `go mod tidy` after adding or removing one.

### Tests

Add tests for new behaviour, and a regression test for each bug fix. The linter enforces some conventions:

- Tests go in an external package, such as `package ulid_test`, and use the exported API.
- Tests and subtests call `t.Parallel()`, so they can't depend on shared state.

Use [`testify`](https://github.com/stretchr/testify) for assertions, and [`pkg/testcontainers`](./pkg/testcontainers/README.md) when a test needs PostgreSQL or Redis.

### Checks

Run these before you push:

```bash
# Format the code
go tool golangci-lint fmt

# Run the linter
go tool golangci-lint run ./...

# Run the tests with coverage (needs Docker)
go test -tags=integration ./... -coverprofile=cover.out -covermode=atomic -coverpkg=./...

# Show the coverage of each function
go tool cover -func=cover.out
```

CI requires at least 80% coverage in each package and 85% in total, excluding `cmd`. Don't commit `cover.out`.

If you need to silence a linter, use a `//nolint` comment that names the linter, and explain why.

## Commit messages

Commit messages follow [Conventional Commits](https://www.conventionalcommits.org), with the package as an optional scope:

```text
feat(ulid): add ulid package
```

[semantic-release](https://semantic-release.gitbook.io) uses them to choose the next version:

| Commit | Release |
|--------|---------|
| `fix`, `perf` | Patch |
| `feat` | Minor |
| Any type with a `BREAKING CHANGE:` footer | Major |
| `docs`, `chore`, `ci`, `test`, `refactor`, `style` | None |

Mark a breaking change with the footer, rather than only a `!` after the type, and describe what users need to do:

```text
feat(config): return an error for unknown keys

BREAKING CHANGE: remove unused keys from config files before upgrading.
```

## Opening a pull request

1. Keep it to one change. Unrelated fixes are easier to review separately.
2. Write the title as a Conventional Commit too, such as `feat: add restify package`.
3. Fill in the pull request template, including how to verify the change and any breaking changes.
4. Make sure the checks pass. CI runs on every push and pull request. If you're using a fork, a maintainer may need to approve the run before it starts.

Changes merged into `main` are released automatically, so there's no need to create a tag or change a version number.

## License

Contributions are made under the same [license](./LICENSE) as the project.
