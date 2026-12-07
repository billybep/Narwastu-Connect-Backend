package config

import "testing"

func setMinimalRequiredEnv(t *testing.T) {
	t.Helper()
	t.Setenv("JWT_SECRET", "test-user-secret")
	t.Setenv("JWT_ADMIN_SECRET", "test-admin-secret")
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/db?sslmode=disable")
	t.Setenv("DB_HOST", "")
	t.Setenv("PORT", "")
	t.Setenv("APP_ENV", "")
	t.Setenv("COOKIE_SECURE", "")
	t.Setenv("DB_AUTO_MIGRATE", "")
	t.Setenv("FIREBASE_CREDENTIALS_FILE", "")
}

func TestLoadDefaults(t *testing.T) {
	setMinimalRequiredEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}

	if cfg.Port != "8080" {
		t.Fatalf("Port = %q, want 8080", cfg.Port)
	}
	if cfg.AppEnv != "development" {
		t.Fatalf("AppEnv = %q, want development", cfg.AppEnv)
	}
	if cfg.CookieSecure {
		t.Fatal("CookieSecure = true, want false by default")
	}
	if !cfg.DB.AutoMigrate {
		t.Fatal("DB.AutoMigrate = false, want true by default")
	}
	if cfg.Firebase.CredentialsFile != "config/firebase_service_account.json" {
		t.Fatalf("CredentialsFile = %q, want default path", cfg.Firebase.CredentialsFile)
	}
	if cfg.DB.DSN() != "postgres://user:pass@localhost:5432/db?sslmode=disable" {
		t.Fatalf("unexpected DSN: %q", cfg.DB.DSN())
	}
}

func TestLoadValidationErrors(t *testing.T) {
	t.Run("missing JWT_SECRET", func(t *testing.T) {
		setMinimalRequiredEnv(t)
		t.Setenv("JWT_SECRET", "   ")
		if _, err := Load(); err == nil {
			t.Fatal("expected error when JWT_SECRET is empty")
		}
	})

	t.Run("missing JWT_ADMIN_SECRET", func(t *testing.T) {
		setMinimalRequiredEnv(t)
		t.Setenv("JWT_ADMIN_SECRET", "")
		if _, err := Load(); err == nil {
			t.Fatal("expected error when JWT_ADMIN_SECRET is empty")
		}
	})

	t.Run("missing DATABASE_URL and DB_HOST", func(t *testing.T) {
		setMinimalRequiredEnv(t)
		t.Setenv("DATABASE_URL", "")
		t.Setenv("DB_HOST", "")
		if _, err := Load(); err == nil {
			t.Fatal("expected error when both DATABASE_URL and DB_HOST are empty")
		}
	})
}

func TestLoadDBFallbackAndFlags(t *testing.T) {
	setMinimalRequiredEnv(t)
	t.Setenv("DATABASE_URL", "")
	t.Setenv("DB_HOST", "pg.local")
	t.Setenv("DB_PORT", "5432")
	t.Setenv("DB_USER", "narwastu")
	t.Setenv("DB_PASSWORD", "secret")
	t.Setenv("DB_NAME", "connect")
	t.Setenv("DB_SSLMODE", "require")
	t.Setenv("DB_AUTO_MIGRATE", "false")
	t.Setenv("PORT", "9090")
	t.Setenv("APP_ENV", "production")
	t.Setenv("COOKIE_SECURE", "true")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}

	wantDSN := "host=pg.local port=5432 user=narwastu password=secret dbname=connect sslmode=require"
	if cfg.DB.DSN() != wantDSN {
		t.Fatalf("DSN = %q, want %q", cfg.DB.DSN(), wantDSN)
	}
	if cfg.DB.AutoMigrate {
		t.Fatal("DB.AutoMigrate = true, want false when DB_AUTO_MIGRATE=false")
	}
	if cfg.Port != "9090" || cfg.AppEnv != "production" || !cfg.CookieSecure {
		t.Fatalf("unexpected flags: port=%q appEnv=%q cookieSecure=%v", cfg.Port, cfg.AppEnv, cfg.CookieSecure)
	}

	t.Setenv("DB_AUTO_MIGRATE", "0")
	cfgZero, err := Load()
	if err != nil {
		t.Fatalf("Load() unexpected error with 0: %v", err)
	}
	if cfgZero.DB.AutoMigrate {
		t.Fatal("DB.AutoMigrate = true, want false when DB_AUTO_MIGRATE=0")
	}
}
