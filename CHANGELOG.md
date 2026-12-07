# Changelog
All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

<!-- 

## [Unreleased]
## [1.1.11] - DATE
### Added
- 

### Changed
- Tambah endpoint untuk dashboard

### Fixed
- 

### Security
- fix admin auth, hanya system_administrator CRUD admin

-->
## [1.1.14] - 2026-12-07
### Added
- Spesifikasi OpenAPI 3.0.3 (`docs/openapi.yaml`) yang mendokumentasikan seluruh 70 endpoint v1 aktual (`Public`, `/api/*`, `/admin/*`) beserta skema `UserBearerAuth` dan `AdminBearerAuth`
- Dokumentasi proyek lengkap di `README.md` (arsitektur, quick start lokal & Docker, migrasi DB, testing, dan catatan deployment production) menggantikan catatan usang Cloudinary di `walkthrought.md`
- Template environment variable di `.env.example` mencakup seluruh key env aplikasi, DB pool, JWT, OAuth, Firebase, Supabase, dan seeder tanpa kredensial asli
- Architecture Decision Records (`docs/adr/README.md`, `ADR-0001` s/d `ADR-0003`) terkait phased security rollout, SQL migrations + `DB_AUTO_MIGRATE`, dan konvensi `DEBIT`/`CREDIT`

### Fixed
- Perbaiki typo tanggal rilis historis pada entri `1.1.9` di `CHANGELOG.md`

## [1.1.13] - 2026-12-07
### Added
- Konfigurasi DB connection pooling (`DB_MAX_OPEN_CONNS`, `DB_MAX_IDLE_CONNS`, `DB_CONN_MAX_LIFETIME`, `DB_CONN_MAX_IDLE_TIME`) via `OpenDBWithPool`
- Migrasi index performa PostgreSQL (`migrations/000002_add_performance_indexes.{up,down}.sql`) untuk `transactions`, `balances`, `events`, `members`, dan `warta_jemaats`
- Pagination opt-in (`?page=&limit=`) pada `GET /members` dengan default response array v1 tetap dipertahankan
- Thread-safe generic TTL cache (`internal/cache`) untuk `GET /verse/latest` (30s) dan `GET /warta/latest` (60s) dengan auto-invalidation saat write
- Graceful shutdown (`SIGINT`/`SIGTERM`, 10s timeout) dan structured JSON logging (`log/slog`) di `cmd/server/main.go`
- Unit & concurrency tests (`internal/cache`, `internal/finance/admin`, `internal/member`, plus tambahan test di `internal/config`, `internal/finance`, dan `internal/auth`)

### Changed
- Transaksi finance (`AddTransaction`, `CreateIncome`, `CreateExpense`) kini atomik dalam `db.Transaction` dengan SQL `balance = balance + ?`
- Hilangkan N+1 query pada `GetWeeklySummary` (user & admin) menggunakan single `LEFT JOIN` query (`GetAccountsWithBalances`)
- Ganti `http.Get` & `oauth2.NoContext` di `internal/auth/service.go` dengan `http.NewRequestWithContext` dan timeout 10 detik

### Fixed
- Perbaiki unsafe type assertion `c.Get("userID").(uint)` pada `LikeVerse` di `internal/verse/handler.go`

## [1.1.12] - 2026-12-07
### Added
- Centralized startup configuration di `internal/config` (`DB_AUTO_MIGRATE` default `true` untuk backward compatibility)
- Baseline PostgreSQL migrations (`migrations/000001_init_schema.{up,down}.sql` + `migrations/README.md`) untuk seluruh 15 tabel GORM
- Route snapshot test (`internal/server/routes_test.go`) yang mengunci seluruh route API v1 serta unit tests untuk `internal/config`, `internal/finance`, dan `internal/admin`

### Changed
- Pecah `cmd/server/main.go` menjadi thin entrypoint dengan wiring DI dan router terpusat di `internal/server/`
- Hapus ketergantungan global `repository.DB` pada `internal/auth` dan `internal/verse`, serta tambahkan constructor eksplisit (`OpenDB`, `NewFirebaseClient`, `NewGoogleOAuthConfigFrom`)
- Rapikan `go.mod` dan `go.sum` (`go mod tidy`, hapus `gin` tak terpakai) dan standarkan `internal/sermon/services.go` menjadi `service.go`

### Fixed
- Hapus concrete type assertion `s.repo.(*repository)` di `internal/finance/service.go`
- Anchor `.gitignore` dari `config` menjadi `/config/` agar `internal/config/` ter-track oleh Git sementara `/config/` tetap ter-ignore

## [1.1.11] - 2026-12-07
### Added
- Unit tests dan API v1 contract tests (`cmd/server`, `internal/auth`, `internal/middleware`, `internal/storage`, `internal/admin`)
- Non-blocking security audit logging middleware untuk route publik sensitif
- Antigravity workspace skills (`.agents/skills/`) dengan aturan Strict Backward Compatibility API v1

### Security
- Wajibkan algoritma `HS256` pada seluruh parser JWT dan fail-fast check `JWT_SECRET` & `JWT_ADMIN_SECRET` saat startup
- Validasi batas ukuran, allowlist ekstensi, dan MIME magic-bytes (`http.DetectContentType`) pada upload Supabase Storage
- Pasang Echo security headers (`Secure`), rate limiter per IP (skip `/health`), dan flag `Secure` kondisional pada cookie `oauthstate`
- Hardening `Dockerfile` dengan non-root user (`appuser`) dan pindahkan kredensial `internal/admin/seeder.go` ke environment variable

### Fixed
- Perbaiki `GET /api/me` agar menerima `claims` valid dari `JWTMiddleware`
- Perbaiki unsafe type assertion pada `DeleteMyAccount` dan hapus duplikasi route `POST /admin/login` serta dead code JWT middleware
- Urutkan upload file baru sebelum penghapusan file lama di Supabase Storage

## [1.1.10] - DATE
### Fixed
- Get Jadwal Ibadah hari ini menampilkan hanya ibadah yang ada hari ini

## [1.1.9] - 2025-10-24
### Fixed
- Perbedaan jam server dan admin dashboard pada tampilan jadwal ibadah di dashboard
- role error, admin tidak bisa tambah jadwal ibadah

## [1.1.8] - 2025-10-24
### Added
- Tambah endpoint untuk dashboard

### Fixed
- fix admin auth, hanya system_administrator CRUD admin

## [1.1.7] - 2025-10-21
### Added
- crud for admin dashboard endpoint

## [1.1.6] - 2025-10-12
### Added
- CRUD untuk Jadwal Pelayan Altar

## [1.1.5] - 2025-10-10
### Added
- CRUD Finance & Events
- Role Base 

## [1.1.4] - 2025-10-07
### Added
- Seed Default Admin

## [1.1.3] - 2025-10-07
### Added
- Admin login

## [1.1.2] - 2025-10-04
### Added
- endpoint upload warta
- endpoint get latest warta

## [1.1.1] - 2025-10-01
### Added
- CRUD Member untuk Narwastu Connect Dashboard
- Upload Photo Profile Member (supabase)


## [1.0.0] - 2025-09-29
### Added
- 

### Changed
- Optimasi query Postgres untuk perhitungan minggu berjalan

### Fixed
- Perbaikan fungsi untuk endpoint weeklybirthday `response null pada minggu berjalan dengan range akhir bulan dan awal bulan`