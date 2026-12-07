# ADR-0001: Strict API v1 Backward Compatibility & Phased Security Rollout

- **Date:** 2026-12-07
- **Status:** Accepted

## Context

Narwastu-Connect-Backend serves live mobile (Flutter) and admin dashboard frontends that have been running in production for over a year. Several legacy routes (e.g., `/members*`, `POST /warta/upload`, `POST /verse`, `POST /schedules`) were mounted without authentication middleware, and list endpoints return raw JSON arrays rather than paginated envelopes.

Enforcing `401 Unauthorized` or changing JSON response shapes immediately without verifying client headers/parsers would break live frontend workflows.

## Decision

1. Enforce **Strict Backward Compatibility for API v1**:
   - Preserve all 70 existing `(Method, Path)` routes, status codes, and JSON field names, guarded by `TestV1RouteSnapshot` (`internal/server/routes_test.go`).
   - Make new response formats opt-in (e.g., `GET /members` returns a raw JSON array by default and returns `{data, meta}` only when `?page=` or `?limit=` is explicitly supplied) or introduce breaking schemas under `/api/v2`.
2. Split security hardening into two phases:
   - **Phase A (Non-Breaking, applied immediately):** `HS256`-only JWT validation, startup secret checks, upload size caps + magic-byte MIME validation, rate limiting, security headers, conditional `Secure` OAuth cookie, non-root Docker user, env-driven admin seeder, and non-blocking `[SECURITY-AUDIT]` logging on unauthenticated legacy routes.
   - **Phase B (Coordinated, after verifying client traffic):** enforce auth/RBAC on legacy routes, restrict `CORS` allowlist, and enforce `aud` + `email_verified` checks on Google ID tokens.

## Consequences

- Live mobile and dashboard clients keep working seamlessly across all security, structural, and performance upgrades.
- Operators gain `[SECURITY-AUDIT]` telemetry showing whether clients already send `Authorization` headers before Phase B enforcement is turned on.
