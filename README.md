# Narwastu Connect Backend

Backend API service for **Narwastu Connect** (mobile congregation app and admin dashboard), built with **Go 1.25**, **Echo v4**, **GORM / PostgreSQL**, **Firebase Auth**, and **Supabase Storage**.

> **Note:** Media uploads (member avatars, organization photos, and Warta Jemaat PDFs/images) use **Supabase Storage** (`internal/storage/supabase.go`), superseding older local notes mentioning Cloudinary in `walkthrought.md`.

---

## Tech Stack

- **Language & HTTP:** Go 1.25, [Echo v4](https://echo.labstack.com/)
- **Database:** PostgreSQL 15+ with GORM (`gorm.io/gorm`, `gorm.io/driver/postgres`)
- **Authentication:** JWT (`HS256` via `github.com/golang-jwt/jwt/v5`), Google OAuth2, Firebase Auth
- **Object Storage:** Supabase Storage (`github.com/supabase-community/storage-go`)
- **Observability & Runtime:** Structured JSON logging (`log/slog`), rate limiting, security headers, graceful shutdown (`SIGINT`/`SIGTERM`, 10s timeout)

---

## Project Structure

```text
cmd/server/           # Thin entrypoint: config load, DB pool, graceful shutdown, contract tests
internal/
  config/             # Typed startup env configuration and validation
  server/             # Echo middleware setup, DI wiring, route registration, AutoMigrate list
  cache/              # Thread-safe generic TTL cache (verse/latest, warta/latest)
  middleware/         # JWT auth middleware and non-blocking security audit logging
  storage/            # Supabase Storage client with size caps & magic-byte MIME validation
  admin/              # Admin auth, RBAC middleware, seeder, and dashboard module
  auth/               # User OAuth2, Firebase ID token verification, JWT issuance
  event/              # Public & admin event handlers/services/repositories
  finance/            # Accounts, atomic transactions, weekly reports, admin income/expense
  member/             # Jemaat directory, birthdays, opt-in pagination, avatar upload
  organization/       # Leadership/organization directory & admin CRUD + photo upload
  schedule/           # Service schedules (Altar duty) & admin CRUD
  sermon/             # Weekly/monthly/yearly sermon articles
  verse/              # Verse of the day, likes, shares
  wartajemaat/        # Warta Jemaat bulletin PDF/image upload & latest fetch
migrations/           # Versioned PostgreSQL DDL & performance indexes
docs/
  openapi.yaml        # OpenAPI 3.0.3 contract for all 70 live v1 endpoints
  adr/                # Architecture Decision Records
pkg/repository/       # PostgreSQL connection & sql.DB pool initialization
```

---

## Quick Start

### 1. Configure Environment

```bash
cp .env.example .env
```

Fill in at minimum:
- `DATABASE_URL` (or `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_SSLMODE`)
- `JWT_SECRET` and `JWT_ADMIN_SECRET` (validated non-empty on startup)
- `SUPABASE_URL`, `SUPABASE_KEY`, `SUPABASE_BUCKET`
- `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, `OAUTH_REDIRECT_URL`
- Either `FIREBASE_SERVICE_ACCOUNT_JSON` or a local `config/firebase_service_account.json` file

### 2. Run Locally (Go)

```bash
set -a && source .env && set +a
go run ./cmd/server
```

### 3. Run with Docker Compose

`docker-compose.yml` starts PostgreSQL 15 and the non-root Alpine app container (`appuser`) on port `8080`, mounting `./config/firebase_service_account.json` read-only for local Firebase initialization:

```bash
docker-compose up --build --force-recreate
```

Verify health:

```bash
curl -i http://localhost:8080/health
```

---

## Database Migrations & Indexes

By default `DB_AUTO_MIGRATE=true` runs GORM `AutoMigrate` at startup for backward compatibility with existing deployments.

Baseline schema and performance indexes live in [`migrations/`](./migrations/README.md):
- `migrations/000001_init_schema.{up,down}.sql` — baseline DDL for all 15 domain tables.
- `migrations/000002_add_performance_indexes.{up,down}.sql` — indexes for `transactions(account_id, date DESC)`, `balances(account_id)`, `events(date_time)`, `members` (`is_active`, `full_name`, UTC birthday month/day expression index), and `warta_jemaats(created_at DESC)`.

Apply index migration directly via `psql`:

```bash
psql "$DATABASE_URL" -f migrations/000002_add_performance_indexes.up.sql
```

Or via `golang-migrate` (mark baseline `1` first if tables already exist from `AutoMigrate`):

```bash
migrate -path migrations -database "$DATABASE_URL" force 1
migrate -path migrations -database "$DATABASE_URL" up
```

---

## Testing & Verification

Run the full test suite with the Go race detector and static checks:

```bash
go test -count=1 -race ./...
go vet ./...
go build ./...
```

Key safety-net suites:
- `internal/server/routes_test.go` — snapshots all 70 HTTP `(Method, Path)` v1 routes to prevent accidental breaking changes.
- `cmd/server/contract_test.go` — verifies security headers, `/health` rate-limit skipper, burst `429`, and `/api/me` claims contract.
- `internal/middleware/jwt_test.go` & `internal/auth/token_test.go` — verifies `HS256` enforcement, rejection of `alg:none` / `RS256`, conditional cookie `Secure` flag, and outbound HTTP timeouts.
- `internal/storage/supabase_test.go` — verifies file size caps (`5 MB` images, `20 MB` warta), extension allowlists, and `http.DetectContentType` magic-byte verification.

---

## API Documentation & Architecture Decisions

- **OpenAPI 3.0.3 Spec:** [`docs/openapi.yaml`](./docs/openapi.yaml)
- **Architecture Decision Records:** [`docs/adr/README.md`](./docs/adr/README.md)
- **Release History:** [`CHANGELOG.md`](./CHANGELOG.md)

### Strict Backward Compatibility (API v1)

All refactoring and optimization phases preserve existing v1 URLs, HTTP methods, status codes, and JSON shapes:
- `GET /members` returns a raw JSON array by default; passing `?page=&limit=` opts into `{ "data": [...], "meta": {...} }`.
- Legacy unauthenticated routes (`/members*`, `POST /warta/upload`, `POST /verse`, `POST /schedules`) emit non-blocking `[SECURITY-AUDIT]` logs without returning `401`/`403` until frontend clients are verified/migrated (see [ADR-0001](./docs/adr/0001-strict-backward-compatibility-and-phased-security.md)).

---

## Production Deployment Notes

- Build uses multi-stage `Dockerfile` (`golang:1.25` -> `alpine:3.20`) running as non-root `appuser`.
- Set `APP_ENV=production` (ensures `Secure` flag on OAuth state cookies over HTTPS) and provide `FIREBASE_SERVICE_ACCOUNT_JSON` via environment secret instead of mounting a local file.
- Ensure `JWT_SECRET` and `JWT_ADMIN_SECRET` are set to distinct high-entropy secrets (startup exits with code `1` if missing).
