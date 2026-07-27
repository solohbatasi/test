# Kadi Labs Corporate Platform — Implementation Plan

Status: proposed architecture  
Prepared: 2026-07-27  
Scope of this document: architecture and delivery planning only; no application implementation

## 1. Executive summary

Kadi Labs should be delivered as a single, versioned monorepo containing:

- a Go/Gin API that owns authentication, authorization, validation, business rules, persistence, publishing, workflows, audit logging, and media metadata;
- a Nuxt SSR application that serves the public corporate website and the administration interface while consuming the API;
- PostgreSQL as the authoritative datastore, accessed through pgx/v5 and sqlc-generated typed queries;
- an object-storage abstraction for media binaries, with PostgreSQL retaining metadata;
- explicit database migrations and an OpenAPI 3.1 contract;
- separate public, authentication, and administration API surfaces.

The platform will present Kadi Labs as a software engineering, product development, digital infrastructure, and systems-integration partner. PulseTik Africa will be the only initially confirmed Kadi Labs product. Unverified delivery work will use the exact attribution: “Selected delivery experience from the Kadi Labs engineering team.”

The first release should establish a secure publishing foundation and the core corporate site. Lower-frequency modules can then be added without weakening the foundational security or content model.

## 2. Repository inspection and current state

### 2.1 Findings

At inspection time:

- `H:\projects\Kadi_Labs` contains no application files or directories.
- The directory is not initialized as a Git repository.
- There is no existing Go module, Nuxt application, package manifest, migration, database schema, container configuration, CI workflow, test suite, or deployment configuration.
- No `AGENTS.md` or repository-specific engineering instructions are present.
- The approved logo expected at `frontend/public/brand/kadi-labs-logo.png` is not present.
- No `.openai/hosting.json` or other hosting project metadata is present.

### 2.2 Reusable code

There is no code to reuse. The supplied business requirements, brand wording, approved future asset path, product facts, delivery-experience wording, and Microsoft partnership restrictions are the reusable source material.

### 2.3 Missing decisions and prerequisites

The following do not prevent architecture planning but must be resolved before their corresponding implementation phase:

- supply the approved logo file at the specified path;
- choose production hosting, managed PostgreSQL, object storage, email delivery provider, CDN/WAF, and secret manager;
- confirm primary production domain and canonical URL;
- define enquiry and application retention periods and deletion policy under the Kenya Data Protection Act;
- provide legal text or approve professionally reviewed drafts for Privacy Policy and Terms of Use;
- define permitted upload formats and whether CV uploads are required;
- decide whether vacancy applications are retained locally, forwarded to HR, or integrated with an ATS;
- select observability services and incident-alert destinations;
- establish SMTP/API sender domains and DNS records (SPF, DKIM, and DMARC);
- determine whether editors may publish directly or require a review/approval workflow;
- clarify whether testimonials should launch disabled until verified content exists;
- confirm admin bootstrap procedure and named initial Super Administrator;
- define recovery-point and recovery-time objectives.

No fabricated metrics, testimonials, logos, clients, certifications, partner badges, or delivery ownership will be introduced while these inputs remain unavailable.

## 3. Architecture

### 3.1 System context

```text
Public visitor / Administrator
              |
        CDN / WAF / TLS
              |
        Nuxt SSR frontend
          |          |
    rendered UI   same-origin /api proxy
                     |
                  Gin API
       +-------------+-------------+
       |             |             |
   PostgreSQL   Object storage   Mail provider
       |
  audit and domain data
```

The browser should use a single public origin. Nuxt proxies `/api/*` to Gin internally, which keeps secure cookies first-party and greatly reduces CORS and CSRF complexity. Direct cross-origin API access may be enabled only for explicitly allowlisted origins.

### 3.2 Monorepo layout

```text
/
├── backend/
│   ├── cmd/api/
│   ├── internal/
│   │   ├── config/
│   │   ├── server/
│   │   ├── http/{handlers,middleware,request,response}/
│   │   ├── auth/
│   │   ├── authorization/
│   │   ├── content/
│   │   ├── products/
│   │   ├── services/
│   │   ├── casestudies/
│   │   ├── industries/
│   │   ├── insights/
│   │   ├── careers/
│   │   ├── inquiries/
│   │   ├── media/
│   │   ├── users/
│   │   ├── audit/
│   │   ├── navigation/
│   │   ├── settings/
│   │   ├── seo/
│   │   ├── database/{queries,sqlc}/
│   │   ├── mailer/
│   │   ├── storage/
│   │   └── platform/
│   ├── migrations/
│   ├── openapi/
│   ├── sqlc.yaml
│   └── go.mod
├── frontend/
│   ├── app/
│   ├── assets/
│   ├── components/{public,admin,ui}/
│   ├── composables/
│   ├── layouts/
│   ├── middleware/
│   ├── pages/
│   ├── plugins/
│   ├── public/brand/
│   ├── server/
│   ├── stores/
│   ├── types/
│   ├── utils/
│   ├── nuxt.config.ts
│   └── package.json
├── docs/
├── deploy/
├── scripts/
├── .github/workflows/
├── .env.example
├── compose.yaml
├── Makefile
└── README.md
```

### 3.3 Backend design

Each domain package owns its service, repository interface/adapter, validation, and domain types. HTTP handlers translate requests and responses only. They must not contain SQL or publishing rules.

Dependencies are composed explicitly in `cmd/api/main.go`; avoid a service locator and avoid package globals. A typical request path is:

```text
middleware -> handler -> domain service -> authorization policy -> sqlc repository
```

Backend conventions:

- Go current supported stable release, pinned in `go.mod` and CI;
- Gin router with request ID, trusted-proxy configuration, structured recovery, access logging, security headers, body limits, rate limits, authentication, CSRF, and authorization middleware;
- `slog` JSON logs with request ID, actor ID where available, route name, status, duration, and safe error classification;
- pgx/v5 pool with bounded connections, query timeouts, health checks, and context propagation;
- sqlc checked queries with explicit selected columns; no handwritten string concatenation;
- Goose selected for migrations, executed as a deployment job rather than at API startup;
- domain errors mapped centrally to stable public error codes;
- graceful shutdown on `SIGINT`/`SIGTERM`, readiness disabled before server drain, bounded HTTP shutdown, and database pool closure;
- background scheduling initially avoided: public queries enforce `publish_at <= now()` so scheduled content becomes visible correctly without a scheduler. Cache invalidation accounts for the next publication boundary.

### 3.4 Frontend design

Use one Nuxt application with separate public and admin layouts:

- public pages use SSR or prerendering where appropriate, server-side API fetching, minimal hydration, and semantic HTML;
- administration pages use route middleware, API-backed permission information, accessible form components, and client-side interaction where necessary;
- the server proxy forwards browser API calls without exposing backend network locations;
- Pinia is limited to genuine cross-route client state such as the authenticated admin summary or unsaved editor state; fetched domain data remains in Nuxt `useFetch`/`useAsyncData`;
- rich text is stored as a constrained structured document or sanitized HTML produced through an allowlisted editor pipeline. Arbitrary scripts and raw embed HTML are prohibited;
- design tokens define color, typography, spacing, borders, shadows, motion, and breakpoints. The visual language uses disciplined typography, restrained color, sharp information hierarchy, and selective Kenyan/African context through writing and real approved project imagery—not clichés.

### 3.5 Caching and consistency

- Public detail/list endpoints emit `ETag`, `Last-Modified`, and suitable `Cache-Control` headers.
- Anonymous public content may be cached at the CDN with short `s-maxage` and stale-while-revalidate.
- Admin, authentication, preview, enquiry, and application responses use `Cache-Control: no-store`.
- Publish/unpublish/update operations increment a content version or purge tagged caches.
- Scheduled content cache lifetime must not extend past the next relevant `publish_at`.
- Write endpoints use database transactions and return the updated version.
- Mutable editorial records use an integer `version` or `updated_at` precondition to reject lost updates with `409 CONFLICT`.

## 4. Database design

### 4.1 Shared conventions

- PostgreSQL-generated UUID primary keys (`gen_random_uuid()`).
- All timestamps are `timestamptz` in UTC.
- Tables include `created_at` and `updated_at`; `deleted_at` is restricted to recoverable editorial/user records.
- Human-facing slugs are unique among active records.
- Content queries have deterministic ordering and bounded cursor or page-size pagination.
- Publication state is constrained to `draft`, `scheduled`, `published`, or `archived`.
- A database check enforces sensible state/time combinations; public SQL always checks state and publication time.
- Foreign-key delete behavior is explicit. Legal/audit records are normally restricted rather than cascaded.
- JSONB is used only for genuinely variable metadata, not to avoid relational design.

### 4.2 Identity and authorization

| Table | Important fields and constraints |
|---|---|
| `users` | id, email (`citext`, unique active), display_name, password_hash, status, last_login_at, password_changed_at, version, timestamps, optional deleted_at |
| `roles` | id, key unique, name, description, system_role, timestamps |
| `permissions` | id, key unique, description, timestamps |
| `user_roles` | user_id, role_id, assigned_by, created_at; composite PK |
| `role_permissions` | role_id, permission_id, created_at; composite PK |
| `sessions` | id, user_id, token_hash unique, csrf_secret/hash material, expires_at, last_seen_at, revoked_at, IP/user-agent metadata with minimization, created_at |
| `password_reset_tokens` | id, user_id, token_hash unique, expires_at, used_at, created_at |
| `login_attempts` | normalized identifier hash, IP prefix/hash, succeeded, attempted_at; indexed for throttle windows |
| `user_mfa_methods` | extension table, disabled by default; encrypted secret reference/recovery-code hashes, verified_at |

Seed the roles Super Administrator, Content Manager, and Editor. Seed granular permissions such as `products.read`, `products.create`, `products.update`, `products.publish`, `users.manage`, `roles.manage`, and `audit.read`. Route middleware requires permission keys, while domain services repeat checks on sensitive state transitions and object-scoped actions.

### 4.3 Editorial and SEO model

Use explicit domain tables rather than a universal “content” JSON table:

| Table | Purpose |
|---|---|
| `pages` | managed general pages and legal pages |
| `products` | products; seed only confirmed PulseTik Africa |
| `product_features` | ordered product capabilities |
| `services` | service catalogue |
| `industries` | industry pages |
| `case_studies` | verified case studies or appropriately attributed delivery experience |
| `insights` | articles and announcements |
| `vacancies` | jobs with opening/closing dates and employment details |
| `team_members` | approved biographies and ordered visibility |
| `testimonials` | verified content only, unpublished by default |

Each publishable primary table normally includes:

`id`, `title`, `slug`, `summary`, `body`, `status`, `publish_at`, `published_at`, `version`, `created_by`, `updated_by`, `created_at`, `updated_at`, and selectively `deleted_at`.

Additional relational tables:

- `service_industries(service_id, industry_id)`;
- `case_study_services(case_study_id, service_id)`;
- `case_study_industries(case_study_id, industry_id)`;
- `product_features(product_id, title, description, icon_key, sort_order, timestamps)`;
- `content_media(content_type, content_id, media_id, role, sort_order)` if a polymorphic association is retained with application-enforced integrity; otherwise use explicit join tables for stronger FK integrity;
- `tags`, `insight_tags`;
- `redirects(source_path unique, destination_path, status_code constrained to 301/302/307/308, enabled, timestamps)`;
- `seo_metadata(entity_type, entity_id, title, description, canonical_url, noindex, og_media_id, timestamps)` or explicit one-to-one SEO tables if strict database FKs are preferred.

Recommended strict approach: explicit SEO columns or one-to-one SEO tables per public entity, generated through shared Go types, to preserve referential integrity. Avoid a polymorphic database association unless its operational simplicity is demonstrably worth the weaker FK enforcement.

Indexes include `(status, publish_at DESC, id)`, unique active slug partial indexes, relevant join-table indexes, vacancy close dates, and trigram/full-text indexes only after search requirements are confirmed.

### 4.4 Site configuration and navigation

| Table | Purpose |
|---|---|
| `site_settings` | typed setting key, value, value_type, is_public, updated_by, timestamps |
| `navigation_menus` | menu identity and location |
| `navigation_items` | hierarchical item, label, internal/external target, parent_id, sort_order, visibility |
| `footer_sections` / `footer_links` | structured footer content and ordering |
| `social_links` | network key, URL, label, enabled, sort order |

Microsoft settings are created with:

- `microsoft_partner_verified = false`;
- `microsoft_partner_name = null`;
- `microsoft_partner_badge = null`;
- `microsoft_partner_url = null`.

The public settings service must omit all Microsoft partnership fields unless verification is true. The frontend must additionally gate rendering, but the API is the authoritative control.

### 4.5 Workflows

| Table | Important fields |
|---|---|
| `contact_inquiries` | id, reference, name, organization, email, phone optional, enquiry_type, message, consent fields, status, assigned_to, source, timestamps |
| `inquiry_notes` | inquiry_id, author_id, note, created_at |
| `job_applications` | id, vacancy_id, applicant contact data, cover note, media/CV reference optional, consent, status, submitted_at, retention_until |
| `application_notes` | application_id, author_id, note, created_at |

Statuses use constrained values and allowed transitions in domain services. Public submission endpoints must be idempotent where practical and protected by rate limits and anti-automation controls. Sensitive records are not soft-deleted indefinitely; retention jobs must purge/anonymize them according to approved policy.

### 4.6 Media and audit

| Table | Important fields |
|---|---|
| `media_assets` | id, storage_key unique, original_filename, safe display name, MIME, extension, byte_size, width, height, checksum, alt_text, status, uploaded_by, timestamps, deleted_at |
| `media_variants` | asset_id, format, width, height, storage_key unique, byte_size, checksum |
| `audit_events` | id, occurred_at, actor_user_id nullable, action, target_type, target_id, request_id, IP/user-agent minimized, outcome, safe before/after diff JSONB, metadata JSONB |

Audit events are append-only to the application role. Password hashes, tokens, CV content, raw secrets, and unnecessary personal data must never appear in diffs. Consider partitioning `audit_events` by time when volume warrants it.

## 5. API design

### 5.1 Contract conventions

- OpenAPI 3.1 is the source-controlled contract.
- JSON uses consistent success/error envelopes and `snake_case`.
- Every response carries `request_id`; the same value is returned in an `X-Request-ID` header.
- List metadata contains bounded pagination information and stable cursors where used.
- Validation errors return safe field-level messages.
- Unknown/internal failures use a stable `INTERNAL_ERROR`, with details restricted to logs.
- Mutations use `Idempotency-Key` where duplicate submission is risky.
- Updates accept a version or `If-Match`; stale changes return `409`.
- Dates use RFC 3339; UUIDs remain opaque strings.

### 5.2 Health

```text
GET /api/v1/health
GET /api/v1/readiness
```

Liveness checks process health only. Readiness verifies critical dependencies with tight timeouts and reveals no database details.

### 5.3 Public routes

```text
GET  /api/v1/public/site
GET  /api/v1/public/navigation
GET  /api/v1/public/pages/:slug
GET  /api/v1/public/services
GET  /api/v1/public/services/:slug
GET  /api/v1/public/products
GET  /api/v1/public/products/:slug
GET  /api/v1/public/case-studies
GET  /api/v1/public/case-studies/:slug
GET  /api/v1/public/industries
GET  /api/v1/public/industries/:slug
GET  /api/v1/public/insights
GET  /api/v1/public/insights/:slug
GET  /api/v1/public/vacancies
GET  /api/v1/public/vacancies/:slug
POST /api/v1/public/contact-inquiries
POST /api/v1/public/vacancies/:id/applications
GET  /api/v1/public/sitemap-data
GET  /api/v1/public/redirects/resolve
```

Public read queries return only published records whose `publish_at` is null/eligible and whose other visibility rules are satisfied. Preview is never added to these routes via a casual query flag.

### 5.4 Authentication routes

```text
GET  /api/v1/auth/csrf
POST /api/v1/auth/login
POST /api/v1/auth/logout
POST /api/v1/auth/logout-all
GET  /api/v1/auth/session
POST /api/v1/auth/password/forgot
POST /api/v1/auth/password/reset
POST /api/v1/auth/password/change
GET  /api/v1/auth/preview/:token
```

Preview tokens are short-lived, signed or random server-stored grants scoped to a content item/revision, and do not confer general administration access.

### 5.5 Administration routes

Use predictable REST resources beneath `/api/v1/admin`. Representative routes:

```text
GET|POST       /api/v1/admin/products
GET|PATCH      /api/v1/admin/products/:id
DELETE         /api/v1/admin/products/:id
POST           /api/v1/admin/products/:id/publish
POST           /api/v1/admin/products/:id/archive
GET|POST       /api/v1/admin/products/:id/features
PATCH|DELETE   /api/v1/admin/products/:id/features/:feature_id
```

The same list/detail/create/update/archive/publish pattern applies as appropriate to:

- `pages`;
- `services`;
- `industries`;
- `case-studies`;
- `insights`;
- `vacancies`;
- `team-members`;
- `testimonials`.

Workflow and platform routes:

```text
GET|PATCH      /api/v1/admin/contact-inquiries[/:id]
POST           /api/v1/admin/contact-inquiries/:id/notes
GET|PATCH      /api/v1/admin/job-applications[/:id]
POST           /api/v1/admin/job-applications/:id/notes
GET|POST       /api/v1/admin/media
GET|PATCH      /api/v1/admin/media/:id
DELETE         /api/v1/admin/media/:id
GET|POST       /api/v1/admin/navigation/menus
PATCH          /api/v1/admin/navigation/menus/:id
GET|PATCH      /api/v1/admin/footer
GET|POST|PATCH /api/v1/admin/social-links[/:id]
GET|PATCH      /api/v1/admin/seo/:entity_type/:entity_id
GET|PATCH      /api/v1/admin/site-settings
GET|POST|PATCH /api/v1/admin/users[/:id]
POST           /api/v1/admin/users/:id/revoke-sessions
GET|POST|PATCH /api/v1/admin/roles[/:id]
GET             /api/v1/admin/permissions
GET             /api/v1/admin/audit-logs
POST            /api/v1/admin/preview-grants
```

Bulk operations, if later required, get explicit endpoints, bounded batch sizes, permissions, transactions where appropriate, and per-record results.

## 6. Frontend route and experience design

### 6.1 Public routes

```text
/
/about
/services
/services/[slug]
/products
/products/[slug]
/case-studies
/case-studies/[slug]
/industries
/industries/[slug]
/insights
/insights/[slug]
/careers
/careers/[slug]
/contact
/privacy
/terms
/preview/[token]
```

Nuxt supplies `error.vue` for custom not-found and general error states. Unknown content receives a true HTTP 404. Redirect middleware resolves managed legacy paths without redirect loops.

### 6.2 Administration routes

```text
/admin/login
/admin
/admin/pages
/admin/products
/admin/services
/admin/industries
/admin/case-studies
/admin/insights
/admin/careers
/admin/applications
/admin/team
/admin/testimonials
/admin/inquiries
/admin/media
/admin/navigation
/admin/footer
/admin/social-links
/admin/seo
/admin/settings
/admin/users
/admin/roles
/admin/audit
```

Create/edit screens may use nested `/new` and `/[id]` routes. Navigation visibility is permission-aware for usability, while API authorization remains mandatory.

### 6.3 Public information architecture

- Home: concise proposition, engineering capabilities, PulseTik Africa, selected delivery experience, industries, insight highlights, and a serious enquiry call-to-action.
- About: company position, operating principles, technical partnership model, and verified team content.
- Services: architecture, custom software/product engineering, systems integration, digital infrastructure, platform modernization, and managed technical partnership—final wording subject to administrator approval.
- Products: PulseTik Africa initially; no JavaPA item is presented as a Kadi Labs product without explicit confirmation.
- Case studies: only verified case studies; otherwise label the section and records with the approved engineering-team attribution.
- Industries: focus on real domain experience without implying unverified client ownership.
- Insights: useful technical and organizational writing, not keyword filler.
- Careers/contact: accessible, privacy-aware forms with clear success and failure states.

### 6.4 Visual system and accessibility

- Use a restrained neutral palette with one distinctive brand accent sampled only after the approved logo is supplied.
- Favor typographic hierarchy, grid, whitespace, fine borders, and purposeful imagery.
- Use Lucide icons consistently and sparingly.
- Avoid gratuitous gradients, ornamental animation, generic stock media, fictional UI, and repeated oversized rounded cards.
- Respect `prefers-reduced-motion`; restrict motion to short functional transitions.
- Meet WCAG 2.2 AA for contrast, focus visibility, keyboard interaction, target sizes, errors, labels, and landmarks.
- Build accessible dialog, menu, disclosure, tabs, table, pagination, toast/live-region, combobox, file-upload, and rich-text-editor wrappers.
- Ensure responsive layouts at narrow viewports, reserve image dimensions, use responsive AVIF/WebP variants, and lazy-load only below-fold media.

### 6.5 SEO

- Generate title, description, canonical, Open Graph, and social-image tags during SSR.
- Render `Organization`, `Product`, `Article`, and `BreadcrumbList` JSON-LD only where factual data exists.
- Generate `/sitemap.xml` from published routes and exclude admin, preview, drafts, and private workflows.
- Generate a conservative `/robots.txt`; production indexing is environment-controlled to prevent staging indexing.
- Validate canonical URLs against the configured public origin.
- Keep semantic heading order and meaningful link text.
- PulseTik Africa links to `https://pulsetikafrica.com`; factual capabilities may be listed without invented adoption metrics.

## 7. Security approach

### 7.1 Authentication and sessions

- Hash passwords with Argon2id using versioned, benchmarked parameters and per-password cryptographic salts; provide a rehash path as parameters evolve. If operational policy chooses bcrypt instead, use an approved cost and document the decision.
- Generate at least 256 bits of session-token entropy with `crypto/rand`; send the raw token once in the cookie and store only a SHA-256/HMAC hash in PostgreSQL.
- Use an opaque cookie such as `__Host-kadi_admin_session` with `HttpOnly`, `Path=/`, no `Domain`, `SameSite=Lax` or stricter, and `Secure` in production.
- Apply idle and absolute expiration, token rotation after login/privilege changes, per-session and all-session revocation.
- Return generic login/reset responses to prevent account enumeration.
- Throttle by normalized account identifier and network signal, with exponential delay/temporary lock safeguards and audit events.
- Password reset tokens are random, hashed at rest, single-use, short-lived, and invalidate relevant sessions after successful reset.
- Define an MFA interface and schema extension without claiming MFA is active in phase one.

### 7.2 CSRF, CORS, and browser controls

- Use synchronizer CSRF tokens bound to server sessions for all state-changing browser requests; require a custom header and reject missing/mismatched tokens.
- Verify `Origin`/`Referer` on unsafe same-origin requests as defense in depth.
- CORS defaults to disabled for cross-origin callers. If enabled, use exact environment allowlists, explicit methods/headers, credentials only for trusted origins, and never wildcard with credentials.
- Apply CSP with nonces/hashes, `frame-ancestors 'none'`, `object-src 'none'`, constrained `connect-src` and media sources; also HSTS in production, `X-Content-Type-Options: nosniff`, a strict referrer policy, and a minimal Permissions Policy.

### 7.3 Input, output, and uploads

- Enforce request content types and route-specific body limits before decoding; reject unknown JSON fields for administration DTOs where compatibility permits.
- Normalize email, URLs, phone numbers, whitespace, and slugs with domain-specific rules; never mutate passwords.
- Validate at the request boundary and enforce invariants again in domain services/database constraints.
- Vue escaping remains enabled. Rich text is sanitized server-side using an allowlist and sanitized again when conversion rules change.
- Upload using streaming limits; inspect magic bytes, verify extension/MIME compatibility, reject active formats unless explicitly required, assign random storage keys, retain safe display filenames separately, compute checksums, and process images in an isolated pipeline.
- Serve user media from a distinct asset origin where possible, with safe `Content-Type`, `Content-Disposition`, and nosniff headers. CVs/private files require authorized, expiring download URLs and malware scanning.

### 7.4 Application and infrastructure protections

- Parameterized sqlc/pgx queries only; least-privilege runtime database role separate from migration role.
- Rate limits are endpoint and identity aware. Use a shared store such as Redis only if multiple instances require coordinated limits; otherwise document load-balancer enforcement and local limiter limitations.
- Configure Gin trusted proxies explicitly to prevent spoofed client IPs.
- Hide panics, SQL errors, paths, configuration, stack traces, and dependency details from API responses.
- Redact secrets and personal data from logs. Do not log request bodies for forms, auth, or uploads.
- Make audit records append-only and provide filtered, paginated admin access.
- Secrets enter through runtime environment/secret injection only; `.env` files are excluded from source control.
- Run dependency, secret, static-analysis, container, and migration checks in CI.
- Establish dependency updates, vulnerability response, backup restore tests, incident response, and key/token rotation procedures.

## 8. Testing and quality approach

### 8.1 Backend

- Unit tests for domain rules, publishing eligibility, authorization policies, status transitions, validation, password/session utilities, redaction, and cache decisions.
- Handler tests using `httptest` for envelopes, statuses, request IDs, body limits, CSRF, permissions, and non-disclosure of internals.
- Repository integration tests against disposable PostgreSQL with real migrations and generated sqlc code.
- Migration tests for clean apply, rollback where safe, and upgrade from the previous release.
- Contract validation against OpenAPI, including representative error responses.
- Security tests for session fixation, revocation, CSRF, CORS, IDOR, permission escalation, XSS payloads, upload spoofing, open redirects, pagination abuse, and rate limits.
- Run `go test -race ./...`, `go vet`, staticcheck/golangci-lint, govulncheck, and formatting checks in CI.

### 8.2 Frontend

- Vitest tests for components, composables, permission-aware UI, form validation, SEO builders, and error states.
- Nuxt component tests for SSR-safe behavior and hydration.
- Playwright end-to-end tests for primary public journeys, admin login/logout, CRUD/publish workflows, preview, enquiries, applications, keyboard navigation, 404s, and authorization boundaries.
- axe-based automated accessibility checks backed by manual keyboard, screen-reader smoke, zoom/reflow, and contrast review.
- Validate structured data, sitemap, robots, canonical tags, social metadata, and HTTP status codes.
- Lighthouse CI budgets on representative mobile pages, targeting Performance 90+, Accessibility/Best Practices/SEO 95+ while treating regressions as release failures after baselines stabilize.
- Visual regression tests for a small set of critical responsive pages, avoiding brittle comprehensive snapshots.

### 8.3 Acceptance and data integrity

- Seed/demo content contains no unverified claims.
- PulseTik Africa capability content is checked against approved facts and links to its confirmed domain.
- Microsoft partner fields are tested in both false and true states; the default false state must expose no logo, badge, URL, or partnership wording.
- Draft, future-scheduled, archived, expired vacancy, and unauthorized preview records are tested as publicly inaccessible.
- Every admin module has a permission matrix acceptance test.

## 9. Deployment and operations

### 9.1 Environments

Use isolated development, staging, and production environments with separate databases, buckets, secrets, mail settings, and canonical origins. Staging must be access-controlled and `noindex`.

Recommended deployable units:

- immutable `kadi-labs-api` container;
- immutable `kadi-labs-frontend` container;
- one-off migration job using the same backend release artifact;
- managed PostgreSQL with point-in-time recovery;
- S3-compatible private object storage plus CDN/transform pipeline for public derivatives;
- optional Redis only when shared throttling/cache invalidation needs justify it.

### 9.2 Release process

1. CI validates formatting, linting, tests, OpenAPI, sqlc freshness, migration safety, builds, dependency vulnerabilities, and frontend budgets.
2. Build signed/scanned immutable images tagged with the commit SHA.
3. Back up and run forward-compatible migrations using a dedicated migration identity.
4. Deploy API and frontend with rolling/blue-green health gates.
5. Run smoke tests against health, readiness, public SSR, login, and one read-only admin endpoint.
6. Monitor errors, latency, saturation, database pool health, and key business workflow failures.
7. Roll application code back independently where schema compatibility permits; repair data/schema with reviewed forward migrations rather than ad hoc startup migration.

### 9.3 Observability and continuity

- Structured logs correlate edge, Nuxt, and Gin requests with safe request IDs.
- Metrics cover request rate/error/latency, status classes, database pool utilization, query duration, cache effectiveness, auth throttles, upload failures, and mail outcomes.
- Distributed tracing is optional initially but OpenTelemetry-compatible boundaries should be preserved.
- Alerts must be actionable and avoid sending personal form content.
- Automated encrypted backups and object versioning require scheduled restore exercises.
- Define retention for logs, audit events, enquiries, applications, backups, and deleted media.
- Run containers as non-root with a read-only filesystem, dropped capabilities, bounded CPU/memory, and network policies.

## 10. Implementation phases

### Phase 0 — Decisions and repository foundation

- Initialize Git and governance files.
- Confirm infrastructure/provider decisions, domains, retention, legal content, mail, and administrator bootstrap.
- Add the approved logo at the required path.
- Establish Go/Nuxt versions, workspace scripts, coding standards, ADR format, CI skeleton, environment contract, and local compose stack.
- Finalize content inventory and factual-claims approval process.

Exit: reproducible local skeleton and approved architecture decisions; no business feature dependency remains ambiguous.

### Phase 1 — Backend and data foundation

- Add configuration, logging, request IDs, recovery, response envelopes, graceful shutdown, health/readiness, pgx pool, Goose, sqlc, OpenAPI validation, and test harness.
- Implement schema foundations, seed roles/permissions and guarded Microsoft settings.
- Establish security headers, CORS/body limits, error mapping, and baseline rate limiting.

Exit: migrated PostgreSQL, healthy API, generated typed queries, tested middleware, and versioned contract.

### Phase 2 — Authentication, authorization, and audit

- Implement users, Argon2id password handling, hashed sessions, cookies, CSRF, throttled login, logout/revocation, password reset, permission policies, and audit events.
- Build admin login/session shell and permission-aware navigation.
- Complete security threat-model review before content mutations launch.

Exit: secure administration access with tested role/permission enforcement and revocable sessions.

### Phase 3 — Core CMS and media

- Implement pages, services, products/features, industries, case studies, insights, SEO metadata, redirects, media, publishing states, optimistic concurrency, preview grants, and cache invalidation.
- Seed PulseTik Africa facts and approved engineering experience carefully; do not seed invented proof.
- Build reusable admin list/editor/publish/media experiences.

Exit: editors can safely draft, preview, schedule, publish, archive, and revise core content.

### Phase 4 — Public corporate site

- Implement the visual system, layouts, navigation/footer, Home, About, Services, Products, Case Studies, Industries, Insights, Contact, legal pages, errors, sitemap, robots, metadata, structured data, and redirects.
- Perform responsive, accessibility, performance, content-accuracy, and browser testing.

Exit: production-quality public site consuming only public API data and meeting agreed quality budgets.

### Phase 5 — Workflows and remaining administration

- Implement contact triage, careers/vacancies, applications, private file handling, notes, status workflows, notifications, team members, testimonials, social links, settings, users, roles, permissions, and audit log UI.
- Add retention/anonymization jobs and operational exports only where approved and permission-protected.

Exit: all requested modules exist with end-to-end authorization, privacy, and audit coverage.

### Phase 6 — Hardening and launch

- Complete penetration/security review, load tests, accessibility audit, backup restore, migration rehearsal, disaster recovery runbook, privacy checks, Lighthouse tuning, content approval, and production monitoring.
- Validate Microsoft partnership remains hidden unless formally verified.
- Launch through a controlled release and monitor.

Exit: signed launch checklist, recoverable production deployment, and operational ownership.

## 11. Expected files to create or modify

Exact domain files may be split as implementation reveals complexity; the following is the expected initial footprint.

### Root and documentation

```text
.editorconfig
.env.example
.gitignore
README.md
Makefile
compose.yaml
docs/kadi-labs-implementation-plan.md
docs/architecture/*.md
docs/adr/*.md
docs/security/threat-model.md
docs/security/data-retention.md
docs/operations/{deployment,backup-restore,incident-response}.md
```

### Backend

```text
backend/go.mod
backend/go.sum
backend/sqlc.yaml
backend/cmd/api/main.go
backend/internal/config/*.go
backend/internal/server/*.go
backend/internal/http/handlers/*.go
backend/internal/http/middleware/*.go
backend/internal/http/request/*.go
backend/internal/http/response/*.go
backend/internal/{auth,authorization,audit}/*.go
backend/internal/{content,products,services,casestudies,industries,insights}/*.go
backend/internal/{careers,inquiries,media,users,navigation,settings,seo}/*.go
backend/internal/database/{pool.go,queries/*.sql,sqlc/*.go}
backend/internal/{mailer,storage,platform}/*.go
backend/migrations/*.sql
backend/openapi/openapi.yaml
backend/**/*_test.go
```

### Frontend

```text
frontend/package.json
frontend/package-lock.json (or the single selected package-manager lockfile)
frontend/nuxt.config.ts
frontend/tsconfig.json
frontend/tailwind.config.ts
frontend/app.vue
frontend/error.vue
frontend/assets/css/main.css
frontend/public/brand/kadi-labs-logo.png
frontend/layouts/{default,admin,auth}.vue
frontend/pages/index.vue
frontend/pages/{about,services,products,case-studies,industries,insights,careers,contact,privacy,terms}/...
frontend/pages/admin/...
frontend/pages/preview/[token].vue
frontend/components/ui/*.vue
frontend/components/public/*.vue
frontend/components/admin/*.vue
frontend/composables/*.ts
frontend/middleware/*.ts
frontend/server/api/[...path].ts
frontend/stores/*.ts
frontend/types/*.ts
frontend/utils/*.ts
frontend/tests/{unit,e2e}/*
```

### Delivery

```text
deploy/backend.Dockerfile
deploy/frontend.Dockerfile
deploy/proxy/*
scripts/dev/*
scripts/ci/*
.github/workflows/ci.yml
.github/workflows/security.yml
.github/workflows/deploy-staging.yml
.github/workflows/deploy-production.yml
```

## 12. Principal risks and mitigations

| Risk | Mitigation |
|---|---|
| Empty repository creates broad delivery scope | Phase foundation first; enforce contracts, standards, and vertical slices |
| Unverified claims damage credibility | Approval workflow, conservative seed data, exact delivery-experience attribution, no fake proof |
| Microsoft partnership displayed prematurely | Default false database setting, API filtering, frontend guard, acceptance tests |
| Large CMS surface produces inconsistent CRUD code | Shared HTTP primitives and UI components, but domain services and schemas remain explicit |
| Admin account compromise | Strong password hashing, opaque hashed sessions, CSRF, throttling, revocation, least privilege, audit, MFA extension |
| Personal data leakage in enquiries/applications | Data minimization, private storage, permission boundaries, log redaction, retention and deletion jobs |
| Stored XSS through CMS | Server-side allowlist sanitization, constrained editor, CSP, safe Vue rendering, security tests |
| Unsafe uploads | Streamed limits, magic-byte validation, randomized keys, malware scan, isolation, private access for CVs |
| Scheduled content leaks early | State/time rules in public SQL, endpoint tests, preview isolation, cache-boundary handling |
| Migration or rollback failure | Dedicated migration job, rehearsals, backward-compatible rollout, PITR and restore testing |
| Performance degradation from SSR/API coupling | CDN caching, conditional requests, optimized queries/indexes, response budgets, graceful dependency timeouts |
| Authorization drift across many modules | Permission registry, middleware policies, service-level checks, matrix tests; no handler hardcoding |

## 13. Definition of architecture readiness

Implementation may begin after stakeholders approve:

- this architecture and the phase sequence;
- domain/canonical URL and infrastructure choices;
- the initial content taxonomy and verified factual source material;
- the privacy, retention, upload, and legal-content decisions;
- the role/permission matrix and publishing workflow;
- the supplied approved logo asset;
- the operational ownership and launch acceptance criteria.

The recommended first implementation increment is a thin vertical slice: repository foundation, one migration, health/readiness, response envelopes, a read-only published page endpoint, and one SSR page. This validates the deployment and contract boundaries before scaling across all modules.
