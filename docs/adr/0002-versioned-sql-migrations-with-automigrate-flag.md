# ADR-0002: Versioned SQL Migrations with `DB_AUTO_MIGRATE` Compatibility Flag

- **Date:** 2026-12-07
- **Status:** Accepted

## Context

Previously, `cmd/server/main.go` unconditionally ran `GORM AutoMigrate(...)` across all 15 models on every container startup. While convenient during early prototyping, GORM `AutoMigrate` does not manage expression/partial PostgreSQL indexes (such as birthday month/day extraction indexes) or provide deterministic rollback history.

However, abruptly removing `AutoMigrate` could break deployments that rely on automatic table initialization before a migration CLI step is added to CI/CD.

## Decision

1. Introduce versioned, idempotent PostgreSQL migrations under `migrations/`:
   - `000001_init_schema.{up,down}.sql` covering all 15 GORM models.
   - `000002_add_performance_indexes.{up,down}.sql` adding query and partial/expression indexes.
2. Gate `server.RunAutoMigrate(db)` behind `DB_AUTO_MIGRATE` in `internal/config/config.go`, defaulting to `true` for backward compatibility.

## Consequences

- Existing deployments continue booting identically with zero config changes.
- Environments can transition to explicit `golang-migrate` or `psql` execution and set `DB_AUTO_MIGRATE=false` for faster, deterministic startups.
