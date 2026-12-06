---
name: go-clean-architecture
description: >-
  Use this skill when restructuring packages, breaking down cmd/server/main.go,
  introducing centralized config and dependency injection, standardizing module
  layers, or replacing startup AutoMigrate with versioned SQL migrations in
  Narwastu-Connect-Backend.
---

# Go Clean Architecture (Narwastu-Connect-Backend)

Evolve the codebase from a monolithic `main.go` and mixed global-state patterns into a clean, modular layout while keeping external API v1 behavior completely unchanged.

## Strict Backward Compatibility (API v1)

1. Structural refactoring must remain 100% invisible to existing frontend clients: keep all existing routes (`/health`, `/auth/*`, `/api/*`, `/admin/*`, and public domain routes) mounted at identical paths and methods.
2. Introduce any new standardized response envelopes (`{"data": ..., "meta": ...}`), strict DTO validators, or restructured schemas only under `/api/v2` or opt-in query parameters.

## Target Directory & Module Layout

```text
cmd/server/main.go          # Thin entrypoint: load config, init server, start & graceful shutdown
internal/
  config/                   # Typed env config loaded and validated once at startup
  platform/
    db/                     # Postgres connection & pool setup (replacing global repository.DB)
    storage/                # Supabase storage client wrapper
    middleware/             # Consolidated JWT, RBAC, CORS, rate-limit, security headers
    logger/                 # Structured slog setup
  server/                   # Echo setup, DI wiring, and route registration
  <domain>/                 # e.g., auth, admin, event, finance, member, organization, schedule, sermon, verse, wartajemaat
    model.go
    dto.go
    repository.go           # Interface + GORM implementation (ctx-aware)
    service.go              # Interface + business logic
    handler.go              # HTTP binding/response mapping only
    routes.go               # Route mounting for the module
migrations/                 # Versioned SQL migrations (golang-migrate or goose)
```

## Structural Rules

1. **Eliminate global mutable state**: Inject `*gorm.DB`, `*auth.Client` (Firebase), `*storage.Client`, and config structs via constructors instead of relying on package globals (`repository.DB`, `auth.FirebaseAuth`, package-level `os.Getenv` secret vars).
2. **Uniform module boundaries**: Keep handlers thin (HTTP parsing/status codes only), services focused on business rules, and repositories focused on persistence behind explicit interfaces for testability.
3. **Versioned SQL migrations**: Replace `repository.DB.AutoMigrate(...)` on every production startup with explicit `migrations/` files (`golang-migrate` or `goose`), keeping `AutoMigrate` at most behind a local dev flag if needed.
4. **Scoped validation**: Do not wire a global Echo `Validator` that suddenly rejects legacy v1 payloads lacking required fields; validate new/v2 endpoints or explicitly verified fields first.

## Procedure

1. Extract `internal/config` and `internal/platform/*` first without changing route wiring behavior.
2. Move DI wiring and route mounting from `cmd/server/main.go` into `internal/server`, preserving exact route order and middleware attachment.
3. Standardize one domain module at a time (`handler` -> `service` -> `repository` interfaces) and add tests per module.
4. Generate baseline SQL migrations matching current GORM models before disabling startup `AutoMigrate`.

## Verification

- Run `go build ./...` and `go test ./...`.
- Compare the complete route table (`e.Routes()`) before and after restructuring to verify every v1 HTTP method and path matches identically.
