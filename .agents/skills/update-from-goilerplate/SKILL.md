---
name: update-from-goilerplate
description: Use when updating a project created from the goilerplate template with changes from https://github.com/ahobsonsayers/goilerplate, or when asked to "pull the latest boilerplate changes", "sync with goilerplate" or "update from the boilerplate".
---

# Updating a project from goilerplate

## Overview

Pull upstream goilerplate changes into a project created from it, file by file. Never squash merge `boilerplate/main`: the template ships files the project replaced or deleted, and a whole-tree merge silently reverts them.

This skill is agent tooling, not project code. Read it from the goilerplate repo; never copy it, or anything else under `.agents/`, into the project being updated.

Stop if the module line in `go.mod` is `github.com/ahobsonsayers/goilerplate` — that is the template itself.

## 1. Profile the project

Read `AGENTS.md`, `README.md`, `go.mod`, `Taskfile.yaml`, `Dockerfile` and `.github/workflows/`. Record:

- project name: the last segment of the `module` line in `go.mod`
- entrypoint and binary: `cmd/<project>`, `./bin/<project>`
- owned files: `go.mod`, `go.sum`, `Taskfile.yaml`, `oapi.config.yaml`, `Dockerfile`, `compose.yaml`, `README.md`, `AGENTS.md`, `.github/**`, `.golangci.yaml`, `scripts/`, `.gitignore`, `.dockerignore`, `.gitattributes`, `LICENSE`; any root file not listed here is project-owned
- template-only paths: `frontend/`, `worker/`, `schema/`, `.agents/`
- shared code: `cmd/`, `server/`
- the verify commands, the server command, and the routes this project actually has

## 2. Set up

1. `git status --short` must be empty, else stop.
2. Confirm `git branch --show-current` is `<default>`; otherwise stop and ask. The sync must not sit on top of feature work.
3. Branch `boilerplate-update`: if it does not exist, create it from `<default>` with `git switch -c boilerplate-update <default>`. If it exists, reuse it only when `git log --oneline <default>..boilerplate-update` is empty, and reset it to `<default>` first with `git switch -C boilerplate-update <default>`: an empty range means it has no unique commits, but it can be behind and would otherwise restore an old tree. If it has commits, stop and ask before deleting or resetting it.
4. Remote, and capture the reflog before fetching:

   ```sh
   git remote add boilerplate https://github.com/ahobsonsayers/goilerplate   # only if missing
   git remote get-url boilerplate                                             # must match exactly
   git reflog show --date=iso boilerplate/main                                # save this output
   git fetch boilerplate
   ```

   The fetch adds a reflog entry for the new tip. Only the saved output is worth reading; never treat this run's entry as a previously synced tip.

5. Find the last synced goilerplate tip, in this order: `.boilerplate-sync` (one SHA); the tip in the last sync commit (`git log <default> -1 --format=%B --grep='sync goilerplate'`); the saved reflog. Confirm it with `git cat-file -e <tip>^{commit}`. If none is found, or none is unambiguous, stop and ask — never guess.
6. Review before editing:

   ```sh
   git log --oneline <tip>..boilerplate/main
   git diff --name-status <tip>..boilerplate/main
   ```

   List every changed file, post a per-file plan, then continue unless blocked.

`<default>` is the local default branch: `git symbolic-ref --short refs/remotes/origin/HEAD | sed 's|^origin/||'`, falling back to `main`. If the clone is shallow, run `git fetch --unshallow` first.

## 3. Classify and port

| Upstream file | Action |
| --- | --- |
| Template-only, absent here | Skip. Do not add it. |
| Template-only, present here (kept `frontend/`, `worker/`, `schema/`) | Port and adapt it like shared code. |
| Owned by the project (list in step 1) | Reconcile by hand. Never `--theirs`, never wholesale. |
| Shared code (`cmd/`, `server/`) | Port, then adapt to the project's names, layout and routes. |
| `.agents/` | Skip. Local agent tooling, never project code. |
| Deleted upstream | Delete only if present here and still wanted; otherwise report it. |

When porting, replace `goilerplate` with `<project>` in identifiers, package paths and file contents. Keep `goilerplate` where it names the template itself, such as the upstream URL in docs.

Two goilerplate-specific traps:

- A Go version bump upstream moves three pins together: `go.mod` `go`, `Dockerfile` `FROM golang:X` and `.golangci.yaml` `run.go`.
- A change to the generated server arrives in `schema/`; port the schema and rerun `task generate` rather than copying `server/server.gen.go`.

## 4. Protect project specifics

Before editing, write down what upstream must not overwrite: Dockerfile stages, args, user and env; workflow schedules and tags; module path and dependencies; directory layout and mount points; logger, spec and binary names. Re-read that list after every owned-file edit.

## 5. Verify

1. Name check: `git grep --untracked -n goilerplate -- ':!*.md'` must print nothing, and `go list -m` must not end in `/goilerplate`. Markdown may name the template and its URL; a hit in code, build files or the module path is a missed rename.
2. If `go.mod` changed, run `go mod tidy` so `go.sum` matches.
3. If `frontend/` exists and its lockfile changed, run `task fe:install` first: CI installs before it checks. Then run the project's checks that still exist: `task generate`, `task lint`, `task test`, `task build`. If `frontend/` exists, also run `task fe:lint:ci`: CI runs it, and neither `task lint` nor `task build` checks formatting or linting there. If lint fails to link with cgo, retry once with `CGO_ENABLED=0`.
4. If the project has a server, smoke test the routes from step 1. Start it the way this project does; the stock template needs the subcommand and the port:

   ```sh
   PORT=18080
   ./bin/<project> serve --port "$PORT" &   # or the project's run task
   pid=$!
   for i in $(seq 1 20); do curl -sf -o /dev/null "localhost:$PORT<health-route>" && break; sleep 0.5; done
   curl -s -o /dev/null -w '%{http_code}\n' "localhost:$PORT<health-route>"
   curl -s -o /dev/null -w '%{http_code}\n' "localhost:$PORT<real-route>"
   kill $pid; wait $pid 2>/dev/null
   ```

   Expect 200 from both. The stock template serves its health route at `/api/health`, not `/health`; use whatever step 1 found. If a route validates input, add one invalid request and expect 400. If the port is busy, use another and say which. Then run `ps -u $USER -o pid,etime,args` and stop anything left over.

## 6. Finish

- Write the new tip to `.boilerplate-sync`.
- Review `git diff`, then stage the intended files and `.boilerplate-sync`. The marker must be in the commit; an untracked marker makes the next run stop on a dirty tree.
- Commit on `boilerplate-update`: `chore: sync goilerplate <old>..<new>`. Do not push.
- Report one line per changed upstream file: took as-is / ported / skipped and why. Then the verification commands and their results.

## Common mistakes

- Squash merging `boilerplate/main`, which deletes the project's server, Docker image and CI.
- Taking upstream `go.mod`, `Taskfile.yaml` or workflows wholesale, losing project dependencies and repo-specific stages.
- Copying `.agents/` or this skill into the project.
- Reading the reflog after the fetch, so this run's tip becomes the base and no changes are ported.
- Claiming done without running the build and the smoke test.
- Leaving the smoke-test server running.
