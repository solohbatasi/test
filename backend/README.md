# Kadi Labs API

The Kadi Labs API is the authoritative backend for the corporate website and administration platform. This Phase 1 foundation provides a Gin HTTP server, typed configuration, PostgreSQL pooling through pgx/v5, sqlc and Goose integration, security middleware, structured logging, consistent errors, health checks, and graceful shutdown.

## Requirements

- Go 1.26 or newer
- PostgreSQL 16 or newer
- GNU Make (optional; the commands can be run directly)

Goose, sqlc, and golangci-lint are invoked by pinned `go run` commands, so global installations are not required.

## Setup

1. Copy `.env.example` to a local environment file or inject its values through the process environment. The application deliberately does not read `.env` files itself.
2. Replace `SESSION_SECRET` and `CSRF_SECRET` with independent cryptographically random values of at least 32 characters.
3. Create the PostgreSQL database.
4. Run `make migration-up`.
5. Run `make sqlc-generate`.
6. Run `make run`.

Do not commit real credentials. Configuration is validated before the application attempts to connect.

## Commands

```text
make run
make build
make test
make vet
make lint
make fmt
make migration-create MIGRATION_NAME=add_example
make migration-up
make migration-down
make sqlc-generate
```

## Routes

```text
GET /api/v1/health
GET /api/v1/readiness
POST /api/v1/auth/login
POST /api/v1/auth/logout
POST /api/v1/auth/logout-all
GET  /api/v1/auth/me
POST /api/v1/auth/forgot-password
POST /api/v1/auth/reset-password
POST /api/v1/auth/change-password
GET  /api/v1/admin/users
POST /api/v1/admin/users
PATCH /api/v1/admin/users/:id/status
POST /api/v1/admin/users/:id/roles
DELETE /api/v1/admin/users/:id/roles/:role
POST /api/v1/admin/users/:id/revoke-sessions
```

The `/api/v1/public`, `/api/v1/auth`, and `/api/v1/admin` groups are reserved. Admin routes are protected by the authentication middleware when concrete routes are added.

Health reports process liveness without checking dependencies. Readiness checks PostgreSQL with a bounded context and never returns database details.

## First administrator

After migrations are applied, create the first Super Administrator interactively:

```text
go run ./cmd/admin create-superuser
```

The command reads the password from a non-echoing terminal, refuses duplicate email addresses, assigns the system role transactionally, and writes an audit event. It never accepts a password through command-line arguments or prints it.

## Package boundaries

- `cmd/api`: composition root and process lifecycle
- `internal/config`: environment parsing and validation
- `internal/database`: pgx pool construction and future generated queries
- `internal/http`: handlers, middleware, response contracts, routing, and request validation
- `internal/server`: HTTP lifecycle and graceful shutdown
- `internal/apperror`: stable application error taxonomy
- `internal/observability`: vendor-neutral metrics and error-monitoring extension points

See [docs/architecture.md](docs/architecture.md), [docs/api-errors.md](docs/api-errors.md), and [docs/openapi.yaml](docs/openapi.yaml).
