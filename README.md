# goinit

Generates a ready-to-run Go REST API project: standard library router, PostgreSQL,
JWT auth with rotating refresh tokens, Docker and tests included.

```sh
goinit -module github.com/you/myapp myapp
```

## Install

```sh
go install github.com/dobadevv/goinit@latest
```

Or from a checkout: `go build -o bin/goinit .`

### Requirements

Checked before anything is written; goinit stops if one is missing.

- Go (its version picks the `golang:X.Y-alpine` image in the generated Dockerfile)
- [sqlc](https://sqlc.dev)
- git

Network access is needed for `go get` / `go mod tidy`. Docker is only needed to run the
generated project.

## Usage

```sh
goinit -module <module path> <name or path>
```

| Argument | Meaning |
|---|---|
| `-module` | Go module path written to `go.mod` and used in imports (required) |
| `<name or path>` | Directory to create. Its last element is the project name: lowercase letter first, then `a-z`, `0-9`, `-`, `_` |

The project name is used for the Postgres user/database defaults, the JWT issuer
default, the Swagger title and the README heading.

goinit never overwrites: if the target directory exists it exits with an error and
touches nothing. If rendering fails it removes only the directory it just created.

### What it does

1. Renders `templates/**/*.tmpl` into the new directory.
2. `go mod init <module>`
3. `go get -tool` swag and mockgen (pinned versions)
4. `sqlc generate` → `internal/repository`
5. `go mod tidy -e` (resolves external imports before mocks and docs exist)
6. `go generate ./...` → gomock mocks
7. `go tool swag init` → `docs/`
8. `go mod tidy`
9. `git init` (no commit)

Then:

```sh
cd myapp
cp .env.example .env        # set JWT_SECRET: openssl rand -base64 48
make up                     # postgres + api, migrations run on startup
scripts/smoke.sh            # full auth flow with curl
```

## The generated project

- **Stack:** `net/http` (Go 1.22+ patterns), pgx/v5, sqlc, goose, golang-jwt/jwt/v5,
  bcrypt, go-playground/validator, `log/slog`, swaggo, gomock.
- **Flow:** server → handler → service → repository (sqlc). No domain/usecase layers.
- **Features:** register, login, refresh (rotation, only token hashes stored), logout,
  `GET /me`, health check, Swagger UI.
- **Rules:** interfaces are defined by the caller and hold only the methods it uses;
  only `internal/server` wires real implementations; transactions live in their own
  file in `internal/repository`.

Its own `README.md` and `AGENTS.md` (imported by `CLAUDE.md`) document the layout,
conventions and how to add an endpoint.

## Development

```sh
go test -short ./...   # unit tests: rendering, CLI arguments
go test ./...          # plus end-to-end: generate a project, then go build/vet/test it
```

The end-to-end test needs go, sqlc, git and network (~30s).

### Changing the templates

Templates are plain project files with a `.tmpl` suffix, rendered with `text/template`
(`missingkey=error`). Available values:

| Value | Example |
|---|---|
| `{{.Module}}` | `github.com/you/myapp` |
| `{{.Name}}` | `myapp` |
| `{{.GoVersion}}` | `1.27` |

Keep generated files out of `templates/`: `go.mod`, `go.sum`, sqlc output, `mock/`
directories and `docs/` are recreated by the steps above. Files ending in `.sh` are
written executable. After a change, run `go test ./...`, and to check Docker, generate
a project and run `make up && scripts/smoke.sh` in it.
