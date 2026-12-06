---
name: go-postgres-optimization
description: >-
  Use this skill when optimizing Go runtime and PostgreSQL/GORM performance in
  Narwastu-Connect-Backend: DB connection pooling, atomic transactional finance
  updates, eliminating N+1 queries, indexing, opt-in pagination, context
  timeouts, upload streaming, caching, and graceful shutdown.
---

# Go & PostgreSQL Optimization (Narwastu-Connect-Backend)

Improve reliability, concurrency safety, latency, and memory usage across Go handlers and PostgreSQL queries without altering default v1 API contracts.

## Strict Backward Compatibility (API v1)

1. **Opt-in pagination only**: Endpoints that currently return a JSON array (such as `/members`, transactions, schedules, events) must keep returning the exact array format by default. Only paginate/wrap responses when `?page=` or `?limit=` is explicitly supplied, or expose paginated endpoints under `/api/v2`.
2. Preserve existing default sort orders, date formats, and JSON keys when optimizing queries.

## Repo-Specific Optimization Checklist

1. **Database Connection Pool (`pkg/repository/db.go`)**:
   - Retrieve underlying `*sql.DB` via `db.DB()` and configure `SetMaxOpenConns`, `SetMaxIdleConns`, `SetConnMaxLifetime`, and `SetConnMaxIdleTime` from config.
2. **Atomic Transactional Finance Updates (`internal/finance/`, `internal/finance/admin/`)**:
   - Wrap `CreateTransaction` and `UpdateBalance` inside `db.Transaction(func(tx *gorm.DB) error { ... })`.
   - Replace read-modify-write balance updates in `internal/finance/repository.go` with atomic SQL (`gorm.Expr("balance + ?", delta)`) or `clause.Locking{Strength: "UPDATE"}` to prevent lost updates under concurrent requests.
3. **Eliminate N+1 Queries**:
   - Fix `GetWeeklySummary()` (`internal/finance/service.go` and `internal/finance/admin/service.go`), which currently loops over `accounts` and calls `GetBalance(acc.ID)` per account; fetch accounts with balances in a single `LEFT JOIN` or batch query.
   - Audit other list handlers using GORM `Preload` or loops for redundant queries.
4. **PostgreSQL Indexing**:
   - Add indexes for frequent filters and sorts: `transactions(account_id, date DESC)`, `events(date_time)`, `members(is_active)`, and functional/expression indexes or computed month/day columns for `members.date_of_birth` used in `FindBirthdaysInRange`.
5. **Context Propagation & Outbound Timeouts**:
   - Thread `c.Request().Context()` into services and GORM calls (`r.db.WithContext(ctx)`).
   - Replace bare `http.Get(...)` in `internal/auth/service.go` (`HandleGoogleCallback`, `HandleGoogleIDToken`) with `http.NewRequestWithContext` and a shared `http.Client{Timeout: 5 * time.Second}`.
6. **Bounded Upload Memory (`internal/storage/supabase.go`)**:
   - Enforce a max upload size (`http.MaxBytesReader` / `io.LimitReader`) instead of buffering arbitrary upload sizes unboundedly into `bytes.Buffer`.
7. **Runtime Resilience & Read Caching**:
   - Implement graceful shutdown in `cmd/server/main.go` using `signal.NotifyContext` and `e.Shutdown(ctx)`.
   - Replace `fmt.Println`/`log.Println` on hot paths with structured `log/slog`.
   - Consider short-TTL in-memory caching (invalidated on write) for read-heavy endpoints (`GET /verse/latest`, `GET /warta/latest`, `GET /admin/dashboard`).

## Verification

- Run `go test -race ./...` to catch data races and validate transactional balance behavior.
- Inspect slow/modified SQL queries with `EXPLAIN ANALYZE` against PostgreSQL.
- Verify upload size limits reject oversized payloads cleanly and default unpaginated responses match v1 shapes.
