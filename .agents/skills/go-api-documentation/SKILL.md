---
name: go-api-documentation
description: >-
  Use this skill when creating or updating API documentation for
  Narwastu-Connect-Backend: OpenAPI 3.0 / Swagger specs, README.md,
  .env.example, Architecture Decision Records (ADRs), and CHANGELOG.md.
---

# Go API & Project Documentation (Narwastu-Connect-Backend)

Keep API contracts, environment setup, architectural decisions, and release notes accurate and synchronized with the actual Go codebase.

## Strict Backward Compatibility (Truthful Contract Docs)

1. Always document the exact live v1 endpoints, auth headers, query params, status codes, and JSON shapes actually implemented by the handlers—never document aspirational or unimplemented payloads as live.
2. Explicitly mark legacy/unauthenticated endpoints slated for deprecation and document any new `/api/v2` or opt-in parameters separately.

## Deliverables & Standards

1. **OpenAPI 3.0 Specification (`docs/openapi.yaml` or `swaggo/swag`)**:
   - Cover all three route groups: Public, User-protected (`/api/*`), and Admin (`/admin/*`).
   - Define `BearerAuth` security schemes separately for User JWT and Admin JWT, and document exact response schemas (including raw arrays vs. objects and error formats).
2. **`README.md`**:
   - Document system overview, tech stack (Go 1.25, Echo v4, GORM/PostgreSQL, Firebase Auth, Supabase Storage), folder layout, local & Docker run steps, test commands, and deployment notes.
   - Supersede outdated instructions in `walkthrought.md` (note that media storage uses Supabase Storage, not Cloudinary).
3. **`.env.example`**:
   - List every environment variable read via `os.Getenv` in the codebase (`DATABASE_URL`, `DB_*`, `PORT`, `JWT_SECRET`, `JWT_ADMIN_SECRET`, `GOOGLE_*`, `FIREBASE_SERVICE_ACCOUNT_JSON`, `SUPABASE_URL`, `SUPABASE_KEY`, `SUPABASE_BUCKET`, plus any newly added `CORS_ALLOWED_ORIGINS`, etc.) with safe placeholder values—zero real secrets or PII.
4. **Architecture Decision Records (`docs/adr/`)**:
   - Record major technical decisions with Context, Decision, and Consequences (e.g., `DEBIT`/`CREDIT` accounting convention, phased auth hardening for v1 backward compatibility, migration from `AutoMigrate` to SQL migrations).
5. **`CHANGELOG.md`**:
   - Follow Keep a Changelog (`Added`, `Changed`, `Deprecated`, `Removed`, `Fixed`, `Security`) using valid `YYYY-MM-DD` dates and SemVer tags.

## Verification

- Cross-check every route in `cmd/server/main.go` and `internal/**/routes.go` against OpenAPI paths to confirm 100% coverage.
- Run `rg "os\.Getenv" internal cmd pkg` and confirm every key appears in `.env.example`.
- Scan documentation files to ensure zero real tokens, keys, passwords, or personal phone/email records are included.
