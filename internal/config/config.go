package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

// Config holds typed application settings loaded from environment variables at startup.
type Config struct {
	AppEnv       string
	Port         string
	CookieSecure bool
	DB           DBConfig
	JWT          JWTConfig
	GoogleOAuth  GoogleOAuthConfig
	Firebase     FirebaseConfig
	Supabase     SupabaseConfig
}

type DBConfig struct {
	DatabaseURL string
	Host        string
	Port        string
	User        string
	Password    string
	Name        string
	SSLMode     string
	AutoMigrate bool
}

type JWTConfig struct {
	UserSecret  string
	AdminSecret string
}

type GoogleOAuthConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

type FirebaseConfig struct {
	ServiceAccountJSON string
	CredentialsFile    string
}

type SupabaseConfig struct {
	URL    string
	Key    string
	Bucket string
}

// HasConnectionInfo reports whether DATABASE_URL or DB_HOST is configured.
func (d DBConfig) HasConnectionInfo() bool {
	return strings.TrimSpace(d.DatabaseURL) != "" || strings.TrimSpace(d.Host) != ""
}

// DSN builds the PostgreSQL connection string from DATABASE_URL or individual DB_* fields.
func (d DBConfig) DSN() string {
	if strings.TrimSpace(d.DatabaseURL) != "" {
		return d.DatabaseURL
	}
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		d.Host,
		d.Port,
		d.User,
		d.Password,
		d.Name,
		d.SSLMode,
	)
}

// Load reads environment variables, applies safe defaults, and validates required startup fields.
func Load() (Config, error) {
	appEnv := strings.TrimSpace(os.Getenv("APP_ENV"))
	if appEnv == "" {
		appEnv = "development"
	}

	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8080"
	}

	cookieSecureVal := strings.TrimSpace(os.Getenv("COOKIE_SECURE"))
	cookieSecure := strings.EqualFold(cookieSecureVal, "true") || cookieSecureVal == "1"

	autoMigrate := true
	autoMigrateVal := strings.TrimSpace(os.Getenv("DB_AUTO_MIGRATE"))
	if strings.EqualFold(autoMigrateVal, "false") || autoMigrateVal == "0" {
		autoMigrate = false
	}

	credsFile := strings.TrimSpace(os.Getenv("FIREBASE_CREDENTIALS_FILE"))
	if credsFile == "" {
		credsFile = "config/firebase_service_account.json"
	}

	cfg := Config{
		AppEnv:       appEnv,
		Port:         port,
		CookieSecure: cookieSecure,
		DB: DBConfig{
			DatabaseURL: os.Getenv("DATABASE_URL"),
			Host:        os.Getenv("DB_HOST"),
			Port:        os.Getenv("DB_PORT"),
			User:        os.Getenv("DB_USER"),
			Password:    os.Getenv("DB_PASSWORD"),
			Name:        os.Getenv("DB_NAME"),
			SSLMode:     os.Getenv("DB_SSLMODE"),
			AutoMigrate: autoMigrate,
		},
		JWT: JWTConfig{
			UserSecret:  os.Getenv("JWT_SECRET"),
			AdminSecret: os.Getenv("JWT_ADMIN_SECRET"),
		},
		GoogleOAuth: GoogleOAuthConfig{
			ClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
			ClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
			RedirectURL:  os.Getenv("OAUTH_REDIRECT_URL"),
		},
		Firebase: FirebaseConfig{
			ServiceAccountJSON: os.Getenv("FIREBASE_SERVICE_ACCOUNT_JSON"),
			CredentialsFile:    credsFile,
		},
		Supabase: SupabaseConfig{
			URL:    os.Getenv("SUPABASE_URL"),
			Key:    os.Getenv("SUPABASE_KEY"),
			Bucket: os.Getenv("SUPABASE_BUCKET"),
		},
	}

	if strings.TrimSpace(cfg.JWT.UserSecret) == "" {
		return Config{}, errors.New("JWT_SECRET environment variable is required")
	}
	if strings.TrimSpace(cfg.JWT.AdminSecret) == "" {
		return Config{}, errors.New("JWT_ADMIN_SECRET environment variable is required")
	}
	if !cfg.DB.HasConnectionInfo() {
		return Config{}, errors.New("DATABASE_URL or DB_HOST environment variable is required")
	}

	return cfg, nil
}
