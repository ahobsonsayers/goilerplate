# goilerplate - boilerplate for my go projects

Boilerplate for starting a new Go project: task runner, strict linting, GitHub workflows, a chi + oapi-codegen API server and an example worker.

Linting configuration can also be [found in the gist here](https://gist.github.com/ahobsonsayers/5a6baccee157e5d5c1ac4c1ccd163348).

## Requirements

- Go 1.27+ (the pinned version is in [go.mod](go.mod))
- [Task](https://taskfile.dev/installation/) for the `task` commands
- Docker, only for the container tasks

## First steps

Clone the repo, then replace every reference to `goilerplate` with your project name:

```bash
git clone https://github.com/ahobsonsayers/goilerplate my-project
cd my-project

read -rp "Enter project name: " PROJECT_NAME

git grep -l --null goilerplate |
    xargs -0 sed -i.bak "s|goilerplate|${PROJECT_NAME}|g"

find . -name '*.bak' -delete # Drop old files
rm -rf .git  # drop the boilerplate history and start your own
```

Then run `task test` to confirm the rename did not break anything.

## Update a project with the latest boilerplate changes

Ask your coding agent:

> Create a branch named `boilerplate-update`. Add https://github.com/ahobsonsayers/goilerplate as a git remote named `boilerplate` (skip if it already exists) and fetch it. Squash merge `boilerplate/main` into this repository with `--allow-unrelated-histories`. Conflicts will hit almost every file, because this repo renamed `goilerplate` to my project name (see the `module` line in go.mod): take the incoming boilerplate version for those files, but keep `go.mod` and `go.sum` merged so my dependencies survive alongside any new boilerplate ones, then run `go mod tidy`. Next run the same rename command as "First steps", and check with `grep -rl goilerplate .` that nothing is left. Run `task generate`, `task lint`, `task test` and `task build`, then commit the result. Do not push.

## Commands

- `greet` - a simple example cli command you can replace
- `serve` - run the API server (see [API server](#api-server))
- `work` - example worker (see [Example worker](#example-worker)) - delete if your project does not need a worker

## Development

```bash
task lint      # golangci-lint, fixes what it can
task format    # gofumpt
task test      # go test ./...
task build     # ./bin/goilerplate
```

Run one test with the standard tool: `go test ./server -run TestHealth`.

Lint config is strict (revive and gocritic run with every rule enabled), so expect
small functions, 120 character lines and `require` rather than `assert` in tests.

Container:

```bash
task run:docker    # build the image and run `serve` on port 8080
docker compose up  # or use compose.yaml
```

CI runs lint and tests on pull requests, pushes an image from `main`, and cuts a
release with the Release workflow (see [.github/workflows](.github/workflows)).

## API server

The `server` package ([server/serve.go](server/serve.go)) starts a chi router with request-time OpenAPI validation. Routes are generated from [schema/openapi.yaml](schema/openapi.yaml) by oapi-codegen (config in [oapi.config.yaml](oapi.config.yaml)).

```bash
task generate
task run -- serve --port 8080
curl localhost:8080/api/health
```

The router mounts the generated handler under `/api`, so a schema path of `/health` is served at `/api/health`.

To add an endpoint, add the path to the schema, run `task generate`, then implement the method on `Server` in [server/server.go](server/server.go). Do not edit `server/server.gen.go`.

If your project does not need a server, delete `server/`, `schema/` and `oapi.config.yaml`, then remove the `serve` command in [cmd/goilerplate/main.go](cmd/goilerplate/main.go), the `generate` task in [Taskfile.yaml](Taskfile.yaml) and the `server` dependencies from `go.mod`.

## Example worker

The `worker` package ([worker/worker.go](worker/worker.go)) contains an example of a worker that runs in a goroutine, with proper synchronisation. Run it with:

```bash
go run ./cmd/goilerplate work --period 200ms
```

Replace `(*Worker).Process` in [worker/worker.go](worker/worker.go) with the work your project needs.

If your project does not need a worker, delete `worker/` and the `work` command in [cmd/goilerplate/main.go](cmd/goilerplate/main.go).
