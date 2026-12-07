---
name: go-api-security-audit
description: >-
  Use this skill when auditing or hardening API security in
  Narwastu-Connect-Backend: authentication, RBAC, JWT validation, OAuth/Firebase
  token checks, file uploads, CORS, rate limiting, secret hygiene, and Docker
  hardening, using a phased rollout that protects live frontends.
---

# Go API Security Audit & Phased Hardening

Identify and remediate OWASP API security risks in Narwastu-Connect-Backend without breaking existing mobile or admin dashboard clients.

## Strict Backward Compatibility (Phased Security Rollout)

Separate fixes into **Non-Breaking** (apply immediately) and **Coordinated** (verify frontend traffic first).

### Phase A — Safe Non-Breaking Hardening (Apply Immediately)

1. **JWT Algorithm & Secret Validation**:
   - Enforce `jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()})` in all `jwt.Parse` / `jwt.ParseWithClaims` calls (`internal/middleware/jwt.go`, `internal/common/jwt.go`, `internal/auth/token.go`).
   - Load `JWT_SECRET` and `JWT_ADMIN_SECRET` via startup config and fail fast if empty—never read secrets in package-level `var` initializers.
2. **Upload Validation (`internal/storage/supabase.go`)**:
   - Enforce strict max file sizes, extension allowlists (`.jpg`, `.jpeg`, `.png` for images; `.pdf` for warta), and verify actual content using `http.DetectContentType` on the first 512 bytes instead of trusting filename extensions alone.
3. **OAuth State Cookie (`internal/auth/handler.go`)**:
   - Set `Secure: true` on the `oauthstate` cookie when running over HTTPS/production (configurable via env so `http://localhost` development keeps working).
4. **Infrastructure & Secret Hygiene**:
   - Add Echo rate limiting (`echoMiddleware.RateLimiter`) and security headers (`echoMiddleware.Secure()`).
   - Run the container in `Dockerfile` as a dedicated non-root `USER`.
   - Remove hardcoded emails, phone numbers, and `"passWord#123"` from `internal/admin/seeder.go`; read initial seed credentials from environment variables and enable seeding only explicitly.

### Phase B — Coordinated Hardening (Verify Frontend Before Enforcing)

1. **Unauthenticated Public Mutation/PII Routes**:
   - Currently exposed without auth: all routes in `internal/member/routes.go`, `POST /warta/upload` (`internal/wartajemaat/routes.go`), `POST /verse` (`cmd/server/main.go`), `POST /schedules` (`internal/schedule/routes.go`), plus missing `RequireAdminRole("system_administrator")` on `GET /admin/manage/admins` (`internal/admin/routes.go`).
   - **Rule**: Never switch these straight to `401`/`403` without first verifying that active frontends already send `Authorization: Bearer <token>` (and required role). If unconfirmed, deploy non-blocking audit logging middleware first or mount protected `/admin/...` routes alongside legacy routes until clients migrate.
2. **CORS Allowlist (`cmd/server/main.go`)**:
   - Replace `AllowOrigins: []string{"*"}` with env-configured `CORS_ALLOWED_ORIGINS` only after confirming every production, staging, and local frontend origin is listed.
3. **Google ID Token `aud` & `email_verified` (`internal/auth/service.go`)**:
   - Verify `aud` matches `GOOGLE_CLIENT_ID` and `email_verified == "true"` in `HandleGoogleIDToken` only after confirming the env value matches the mobile app's Google OAuth client ID.

## Audit Procedure

1. Walk every route in `cmd/server/main.go` and `internal/**/routes.go` to build an Auth & RBAC matrix (`public`, `user JWT`, `admin JWT`, `system_administrator`).
2. Check all JWT parsers, token TTLs, OAuth callbacks, and outbound HTTP calls.
3. Check file upload handlers for size caps, MIME sniffing, and safe path construction.
4. Scan repository files (`seeder.go`, `docker-compose.yml`, configs) for hardcoded credentials or PII.

## Verification

- Write table-driven tests covering invalid JWT signing algorithms (`none`, `RS256`), expired/empty secrets, unauthorized roles, and oversized/spoofed file uploads.
- Run `go test ./...`, `go vet ./...`, and `govulncheck ./...` (if available).
