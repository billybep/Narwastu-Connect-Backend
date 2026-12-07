# Database Migrations

Baseline SQL migrations in this directory match the 15 GORM models currently managed by `server.RunAutoMigrate`.

## Backward Compatibility Default

By default, `DB_AUTO_MIGRATE` is `true` so existing deployments continue running unchanged. Once you adopt SQL migrations in an environment, set `DB_AUTO_MIGRATE=false`.

## Running with `golang-migrate`

Fresh database:
```bash
migrate -path migrations -database "$DATABASE_URL" up
```

Existing database already created by GORM `AutoMigrate` (mark baseline version 1 as applied without re-running DDL, or apply idempotently):
```bash
migrate -path migrations -database "$DATABASE_URL" force 1
```

## Running with `psql`

```bash
psql "$DATABASE_URL" -f migrations/000001_init_schema.up.sql
```
