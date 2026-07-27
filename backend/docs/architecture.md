# Backend architecture

## Principles

The API owns authentication, authorization, validation, domain rules, persistence, publishing, administration operations, and audit behavior. Nuxt consumes the API and does not access PostgreSQL.

Dependencies are assembled explicitly in `cmd/api/main.go`. Database pools and services are passed through constructors; there are no global database variables.

```text
process lifecycle
  -> router and middleware
    -> request handler
      -> domain service (Phase 2+)
        -> authorization policy
          -> sqlc repository
            -> pgx pool
```

Handlers translate HTTP inputs and outputs. Request DTOs are separate from database models. Domain services will own business rules and transaction boundaries. sqlc queries are context-aware and must select explicit columns.

## Middleware order

1. Request ID
2. Structured request logging and metrics hook
3. Panic recovery
4. Security headers
5. CORS
6. Maximum request size
7. Request context timeout
8. Rate limiting
9. Central error rendering
10. Route-specific authentication, CSRF, and permission middleware

Recovery sits near the outside so panics in later middleware are caught. Logging wraps recovery so recovered requests still record their status and duration. Request IDs exist before both. CORS runs before route handlers so error responses receive the correct headers for approved origins.

## Authentication boundary

Phase 1 defines the `Authenticator`, `Principal`, CSRF, and permission middleware contracts. Phase 2 will implement hashed server-side sessions, cookie handling, CSRF token storage, permission lookup, session rotation, revocation, login throttling, and password reset. No placeholder authentication accepts a request.

## Database lifecycle

The composition root parses pgx pool configuration, applies explicit minimum and maximum connections, and pings PostgreSQL before serving. Failure is logged with a generic message and exits cleanly. Migrations are a separate deployment operation; the API never migrates at startup.

## Observability

Logs are JSON and include request ID, route, method, safe path, response status, duration, client IP, and authenticated user ID when present. Request bodies, authorization values, cookies, database URLs, and secrets are never logged.

Metrics and error monitoring use narrow interfaces with no-op defaults. Vendor adapters can later implement these interfaces. Distributed tracing should use request contexts and OpenTelemetry-compatible instrumentation without changing domain APIs.

## Trust boundaries

The default deployment uses a same-origin frontend proxy. Cross-origin browser requests require an exact allowlist. Trusted proxies are disabled until infrastructure addresses are explicitly configured. Production enables HSTS. User-generated rich text and media require additional domain controls in later phases.
