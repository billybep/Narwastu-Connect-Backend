---
name: go-backend-refactor
description: >-
  Use this skill when refactoring Go/Echo/GORM code, removing dead code or
  duplicate middlewares, fixing internal bugs, cleaning go.mod, or adding
  unit and contract tests in Narwastu-Connect-Backend while preserving API v1
  compatibility.
---

# Go Backend Refactor (Narwastu-Connect-Backend)

Safely refactor and clean up existing Go 1.25 / Echo v4 / GORM code without breaking active mobile or admin dashboard clients.

## Strict Backward Compatibility (API v1)

1. Never alter existing v1 route paths, HTTP methods, JSON field names, top-level response shapes (array vs. object), or expected HTTP status codes.
2. Before modifying any handler, service, or middleware behavior, write characterization/contract tests capturing the current v1 request and response shape.
3. Keep Echo validation (`c.Validate`) disabled or non-rejecting on existing v1 endpoints unless confirmed that active frontends already satisfy every tag.

## Known Refactor Targets

1. **Consolidate JWT middlewares**: Unify `internal/middleware/jwt.go`, `internal/common/jwt.go`, `internal/auth/middleware.go`, and `internal/admin/middleware.go` into one shared auth/middleware package while preserving existing Echo context keys (`userID`, `email`, `admin`, `admin_id`, `admin_role`, `admin_email`) for callers that depend on them.
2. **Remove duplicate route registration**: `POST /admin/login` is registered in both `cmd/server/main.go` and `internal/admin/routes.go`; keep a single canonical registration.
3. **Fix `/api/me` context key mismatch**: `cmd/server/main.go` reads `c.Get("claims")` while `internal/middleware/jwt.go` sets `"userID"` and `"email"`. Align them without changing the expected JSON response shape for `/api/me`.
4. **Eliminate unsafe type assertions**:
   - Replace `c.Get("userID").(uint)` in `internal/auth/handler.go` (`DeleteMyAccount`) with comma-ok checking and proper `401` handling.
   - Replace `s.repo.(*repository)` in `internal/finance/service.go` (`AddTransaction`) by adding `UpdateBalance` cleanly to the `Repository` interface (or transactional service method).
5. **Deduplicate Supabase storage uploads**: Extract a shared upload helper in `internal/storage/supabase.go` for `UploadAvatar`, `UploadWartaJemaat`, and `UploadOrganizationPhoto` instead of repeating buffer-copy, content-type mapping, and public URL formatting.
6. **Resolve `DEBIT`/`CREDIT` accounting mismatch**: `internal/finance/admin/service.go` records income as `DEBIT` and expense as `CREDIT`, whereas `internal/admin/dashboard/repository.go` (`GetFinanceTrend`) sums `CREDIT` as income and `DEBIT` as expense. Confirm with the user/frontend whether the dashboard UI currently compensates for the inversion before changing query logic.
7. **Clean dependencies & naming**: Run `go mod tidy` to remove unused packages in `go.mod` (e.g., `gin`, `mysql`, `jwt/v4`) and promote direct imports out of `// indirect`; standardize `internal/sermon/services.go` to `service.go` when touching that package.

## Procedure

1. Inventory affected routes, context keys, and JSON payloads; add table-driven unit tests and Echo `httptest` contract tests first.
2. Refactor in small, single-concern commits/steps (dead code removal -> interface/helper extraction -> bug fix).
3. Keep existing comments/docstrings unrelated to your change intact.

## Verification

- Run `go test ./...` and confirm all unit and API contract tests pass.
- Run `go vet ./...` and `go build ./...` with zero errors.
- Review `git diff` to verify zero unintended changes to v1 URLs, JSON keys, or status codes.
