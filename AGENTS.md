# AGENTS.md

Boilerplate repo for new Go projects. Single module: `cmd/goilerplate` (urfave/cli/v3 cli), `server` (chi + oapi-codegen API), `worker` (example worker - delete if the project needs no worker).

## Commands

- Lint (also fixes): `task lint` — `go tool golangci-lint run --fix ./...`
- Format: `task format` — gofumpt via `go tool`
- Test: `task test` — `go test ./...`; one test: `go test ./server -run TestHealth`
- Generate: `task generate` — runs `go tool oapi-codegen -config oapi.config.yaml schema/openapi.yaml` from the repo root, regenerating `server/server.gen.go`. `go generate ./...` does the same through the directive in `server/server.go`, which changes to the repo root first, because oapi-codegen resolves `output` in `oapi.config.yaml` (`./server/server.gen.go`) against the process cwd; that `sh -c` wrapper means Windows needs a POSIX shell. Never edit the generated file; use `GetSpec()`, not deprecated `GetSwagger()`.
- Build/run: `task build` (writes `./bin/goilerplate`), `task build:docker`, `task run -- greet` (or `go run ./cmd/goilerplate ...`)

## API server

- Routes are mounted under `/api` in `server/serve.go`, so the schema path `/health` is served at `GET /api/health`. `server/middleware.go` sets `spec.Servers = [{URL: "/api"}]` so request validation matches the mount path.
- Adding an endpoint: edit `schema/openapi.yaml` → `task generate` → implement the method on `Server` in `server/server.go`. It is a strict server (`StrictServerInterface`), so every generated operation must be implemented.

## Toolchain quirks

- golangci-lint, oapi-codegen and gofumpt are all `tool` directives in go.mod, run via `go tool <name>`; do not `go install` them.
- `go get -u ./...` does not bump the golangci-lint tool dependency; use `go get github.com/golangci/golangci-lint/v2@latest` plus `go mod tidy`.
- Go version is pinned in three places — bump together: go.mod `go` (1.27.2), Dockerfile `FROM golang:1.27`, `.golangci.yaml` `run.go: "1.27"`. CI reads `go-version-file: go.mod`.
- Lint config is strict (revive and gocritic enable-all): revive `function-length` 50 statements, `line-length-limit` 120, `cyclomatic` 12. Unused method receivers must be nameless (`func (Server) GetHealth(...)`), `//nolint` takes no space after the slashes, and tests must use `require` not `assert` (testifylint).
- If `go tool golangci-lint` fails to link with cgo on new Xcode SDKs, run `CGO_ENABLED=0 go tool golangci-lint run ./...`; CI is unaffected.

## Worker example

- The cli command is `work`, not `worker` (the README is stale on this): `go run ./cmd/goilerplate work --period 200ms`.
- `Worker.Stop()` only cancels once `Start` has stored `w.cancel`, and `WaitUntilStopped()` returns immediately while the WaitGroup counter is still 0. In `runWorker` the signal goroutine can therefore fire before the worker starts and be a no-op; `WaitUntilStopped()` does not prove the worker ever started.
- `worker/` is a deletable example, not a library: delete `worker/` and the `work` command in `cmd/goilerplate/main.go`.

## Docker

- Final image is `gcr.io/distroless/static-debian13:nonroot` with `USER nonroot:nonroot` (so `{{.Config.User}}` is `nonroot:nonroot`). Keep it non-root.
- `compose.yaml` builds `arranhs/goilerplate:latest`. `main` pushes `develop` + sha tags; the Release workflow pushes `latest`.

## How this repo is used

- "goilerplate" is renamed throughout when a project starts from it (README First Steps, via `fd` + `sd`).
- Downstream repos pull updates via squash merge with `--allow-unrelated-histories` from a `boilerplate` remote (README "Update project with latest goilerplate changes").
- `.github/dependabot.yaml` covers two ecosystems only (gomod, github-actions), weekly, one grouped PR each.
- `docs/superpowers/`, `scratch/` and `bin/` are gitignored, so specs and plans written to `docs/superpowers/specs` are not tracked.
