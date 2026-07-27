# Docker deployment

## Prerequisites

Use a Linux host with Docker Engine, Compose v2, DNS, TLS termination, outbound SMTP access, and enough persistent storage for PostgreSQL and media. Copy `.env.example` to `.env`, replace every example domain and secret, and restrict the file to the deployment account.

Generate independent secrets with a cryptographic password generator. Use a dedicated PostgreSQL application role and do not expose port 5432 publicly.

## Release

```sh
docker compose build --pull
docker compose run --rm migrate
docker compose up -d
docker compose ps
curl --fail https://example.com/api/v1/health
curl --fail https://example.com/api/v1/readiness
```

The Compose network uses `api`, `web`, and `postgres` internally. These names must never appear in public URLs. Nginx exposes only the site origin and sends `/api/*` to Gin and all other requests to Nuxt. During SSR, Nuxt uses `API_ORIGIN=http://api:8080`.

Migrations are an explicit release step and are never run by the API process. Back up first. For rollback, restore the previous images and run a reviewed down migration only when it is data-safe.

TLS should be terminated by the host ingress or an HTTPS-enabled Nginx/Traefik layer. The included Nginx file is the internal HTTP routing baseline.
