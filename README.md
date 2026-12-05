# goilerplate - boilerplate for my go projects

Boilerplate for starting a new Go project: task runner, strict linting, GitHub workflows, a chi + oapi-codegen API server, an embedded React frontend and an example worker.

Linting configuration can also be [found in the gist here](https://gist.github.com/ahobsonsayers/5a6baccee157e5d5c1ac4c1ccd163348).

## Requirements

- Go 1.27.2+ (the pinned version is in [go.mod](./go.mod))
- [Task](https://taskfile.dev/installation/) for the `task` commands
- [Bun](https://bun.sh/) for the frontend tasks
- Docker, only for the container tasks

## First steps

Clone the repo, then replace every reference to `goilerplate` with your project name:

```bash
git clone https://github.com/ahobsonsayers/goilerplate my-project
cd my-project

read -rp "Enter project name: " PROJECT_NAME

rm -rf .agents  # agent tooling is read from upstream, never copied

# skip lines that carry the skill URL, so the URL survives the rename
git grep -l --null goilerplate |
    xargs -0 sed -i.bak "/update-from-goilerplate/!s|goilerplate|${PROJECT_NAME}|g"

find . -name '*.bak' -delete # Drop old files
rm -rf .git  # drop the boilerplate history and start your own
```

Then run `task test` to confirm the rename did not break anything.

## Update a project with the latest boilerplate changes

Ask your coding agent to use the [`update-from-goilerplate`](https://github.com/ahobsonsayers/goilerplate/blob/main/.agents/skills/update-from-goilerplate/SKILL.md) skill:

```text
Update this project with the latest template changes. Follow the skill at:
https://github.com/ahobsonsayers/goilerplate/blob/main/.agents/skills/update-from-goilerplate/SKILL.md
```

## Commands

- `greet` - a simple example cli command you can replace
- `serve` - run the API server (see [API server](#api-server))
- `work` - example worker (see [Example worker](#example-worker)) - delete if your project does not need a worker

## Development

```bash
task lint      # golangci-lint, fixes what it can
task format    # gofumpt
task test      # go test ./...
task build     # builds the frontend and the binary
```

Run one test with the standard tool: `go test ./server -run TestHealth`.

Lint config is strict (revive and gocritic run with enable-all, minus a few disabled rules), so expect
small functions, 120 character lines and `require` rather than `assert` in tests.

Container:

```bash
task docker:run    # build the image and run `serve` on port 8080
docker compose up  # or use compose.yaml
```

CI runs lint and tests on pull requests, pushes an image from `main`, and cuts a
release with the Release workflow (see [.github/workflows](./.github/workflows)).

## API server

The `server` package ([server/serve.go](./server/serve.go)) starts a chi router with request-time OpenAPI validation. Routes are generated from [schema/openapi.yaml](./schema/openapi.yaml) by oapi-codegen (config in [oapi.config.yaml](./oapi.config.yaml)).

```bash
task generate
task run:server
curl localhost:8080/api/health
```

The router mounts the generated handler under `/api`, so a schema path of `/health` is served at `/api/health`.

To add an endpoint, add the path to the schema, run `task generate`, then implement the method on `Server` in [server/server.go](./server/server.go). Do not edit `server/server.gen.go`.

If your project does not need a server, delete `server/`, `schema/` and `oapi.config.yaml`, then remove the `serve` command in [cmd/goilerplate/main.go](./cmd/goilerplate/main.go), the `generate` task in [Taskfile.yaml](./Taskfile.yaml) and the `server` dependencies from `go.mod`.

### Frontend

The `frontend` package ([frontend/embed.go](./frontend/embed.go)) embeds the built React app and serves it at `/`; the API stays under `/api`. It uses React, Tailwind and shadcn components, with Vite+ (Vite, Oxlint, Oxfmt, TypeScript) as the toolchain.

```bash
task install      # go mod download
task fe:install   # bun install
task build        # builds the frontend (fe:build), then the binary
```

`task build` runs `fe:build` first, so the binary always embeds the current `frontend/dist`. The root Go tasks are `lint`, `format`, `test` and `generate`; use `task fe:lint` (format, lint and type check) and `task fe:format` for the frontend.

For development, run the API and the Vite dev server separately. Vite proxies `/api` to `localhost:8080`.

```bash
task run:server
task fe:dev       # http://localhost:5173
```

If your project does not need a frontend, delete `frontend/`, then in [server/serve.go](./server/serve.go) remove the `frontend` import and the `http.FileServer` block in `newRouter`, and delete `TestFrontend` in [server/server_test.go](./server/server_test.go). Then remove the `fe` include and the `fe:build` dependency on the `build` task in [Taskfile.yaml](./Taskfile.yaml), the `frontend` stage and `COPY --from=frontend /app/dist` line in [Dockerfile](./Dockerfile), and the `frontend` job in [.github/workflows/lint-test.yaml](./.github/workflows/lint-test.yaml).

## Example worker

The `worker` package ([worker/worker.go](./worker/worker.go)) contains an example of a worker that runs in a goroutine, with proper synchronisation. Run it with:

```bash
task run:worker -- --period 200ms
```

Replace `(*Worker).Process` in `worker/worker.go` with the work your project needs.

If your project does not need a worker, delete `worker/` and the `work` command in [cmd/goilerplate/main.go](./cmd/goilerplate/main.go).
