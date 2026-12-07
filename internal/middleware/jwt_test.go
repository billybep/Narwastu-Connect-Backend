package middleware

import (
	"app/internal/auth"
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

func signTestUserHS256(t *testing.T, secret string, userID uint, email string, exp time.Time) string {
	t.Helper()
	claims := &auth.JWTClaims{
		UserID: userID,
		Email:  email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(exp),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, err := tok.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("failed to sign HS256 token: %v", err)
	}
	return s
}

func signTestUserRS256(t *testing.T, userID uint, email string) string {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("failed to generate RSA key: %v", err)
	}
	claims := &auth.JWTClaims{
		UserID: userID,
		Email:  email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	s, err := tok.SignedString(key)
	if err != nil {
		t.Fatalf("failed to sign RS256 token: %v", err)
	}
	return s
}

func TestJWTMiddleware(t *testing.T) {
	const testSecret = "super-secret-user-key"

	validToken := signTestUserHS256(t, testSecret, 42, "jemaat@example.com", time.Now().Add(time.Hour))
	expiredToken := signTestUserHS256(t, testSecret, 42, "jemaat@example.com", time.Now().Add(-time.Hour))
	wrongSecretToken := signTestUserHS256(t, "other-secret", 42, "jemaat@example.com", time.Now().Add(time.Hour))
	rs256Token := signTestUserRS256(t, 42, "jemaat@example.com")

	algNoneTok := jwt.NewWithClaims(jwt.SigningMethodNone, &auth.JWTClaims{
		UserID: 42,
		Email:  "jemaat@example.com",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	})
	noneToken, err := algNoneTok.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("failed to sign alg=none token: %v", err)
	}

	tests := []struct {
		name       string
		secret     string
		authHeader string
		wantStatus int
	}{
		{
			name:       "valid HS256 token",
			secret:     testSecret,
			authHeader: "Bearer " + validToken,
			wantStatus: http.StatusOK,
		},
		{
			name:       "missing authorization header",
			secret:     testSecret,
			authHeader: "",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "non-bearer authorization header",
			secret:     testSecret,
			authHeader: "Basic dXNlcjpwYXNz",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "wrong signing secret",
			secret:     testSecret,
			authHeader: "Bearer " + wrongSecretToken,
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "expired token",
			secret:     testSecret,
			authHeader: "Bearer " + expiredToken,
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "alg none rejected",
			secret:     testSecret,
			authHeader: "Bearer " + noneToken,
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "RS256 rejected",
			secret:     testSecret,
			authHeader: "Bearer " + rs256Token,
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "empty configured secret rejected",
			secret:     "   ",
			authHeader: "Bearer " + validToken,
			wantStatus: http.StatusUnauthorized,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e := echo.New()
			var gotUserID any
			var gotEmail any
			var gotClaims *auth.JWTClaims

			e.GET("/api/protected", func(c echo.Context) error {
				gotUserID = c.Get("userID")
				gotEmail = c.Get("email")
				if cl, ok := c.Get("claims").(*auth.JWTClaims); ok {
					gotClaims = cl
				}
				return c.NoContent(http.StatusOK)
			}, JWTMiddleware(tc.secret))

			req := httptest.NewRequest(http.MethodGet, "/api/protected", nil)
			if tc.authHeader != "" {
				req.Header.Set("Authorization", tc.authHeader)
			}
			rec := httptest.NewRecorder()

			e.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d (body=%s)", rec.Code, tc.wantStatus, rec.Body.String())
			}

			if tc.wantStatus == http.StatusOK {
				if uid, ok := gotUserID.(uint); !ok || uid != 42 {
					t.Fatalf("userID = %v, want uint(42)", gotUserID)
				}
				if email, ok := gotEmail.(string); !ok || email != "jemaat@example.com" {
					t.Fatalf("email = %v, want jemaat@example.com", gotEmail)
				}
				if gotClaims == nil || gotClaims.UserID != 42 || gotClaims.Email != "jemaat@example.com" {
					t.Fatalf("claims = %+v, want UserID=42 Email=jemaat@example.com", gotClaims)
				}
			}
		})
	}
}

func TestSecurityAuditMiddleware(t *testing.T) {
	tests := []struct {
		name        string
		method      string
		routePath   string
		reqPath     string
		authHeader  string
		wantAudited bool
		wantHasAuth string
	}{
		{
			name:        "GET /members without auth is audited and allowed",
			method:      http.MethodGet,
			routePath:   "/members",
			reqPath:     "/members",
			wantAudited: true,
			wantHasAuth: "has_auth=false",
		},
		{
			name:        "PUT /members/:id with auth is audited with has_auth=true",
			method:      http.MethodPut,
			routePath:   "/members/:id",
			reqPath:     "/members/7",
			authHeader:  "Bearer some-token",
			wantAudited: true,
			wantHasAuth: "has_auth=true",
		},
		{
			name:        "POST /warta/upload is audited",
			method:      http.MethodPost,
			routePath:   "/warta/upload",
			reqPath:     "/warta/upload",
			wantAudited: true,
			wantHasAuth: "has_auth=false",
		},
		{
			name:        "POST /verse is audited",
			method:      http.MethodPost,
			routePath:   "/verse",
			reqPath:     "/verse",
			wantAudited: true,
			wantHasAuth: "has_auth=false",
		},
		{
			name:        "POST /schedules is audited",
			method:      http.MethodPost,
			routePath:   "/schedules",
			reqPath:     "/schedules",
			wantAudited: true,
			wantHasAuth: "has_auth=false",
		},
		{
			name:        "GET /health is not audited",
			method:      http.MethodGet,
			routePath:   "/health",
			reqPath:     "/health",
			wantAudited: false,
		},
		{
			name:        "GET /birthday/weekly is not audited",
			method:      http.MethodGet,
			routePath:   "/birthday/weekly",
			reqPath:     "/birthday/weekly",
			wantAudited: false,
		},
		{
			name:        "GET /warta/latest is not audited",
			method:      http.MethodGet,
			routePath:   "/warta/latest",
			reqPath:     "/warta/latest",
			wantAudited: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			logger := log.New(&buf, "", 0)

			e := echo.New()
			e.Use(NewSecurityAuditMiddleware(logger))
			e.Add(tc.method, tc.routePath, func(c echo.Context) error {
				return c.String(http.StatusOK, "ok")
			})

			req := httptest.NewRequest(tc.method, tc.reqPath, nil)
			if tc.authHeader != "" {
				req.Header.Set("Authorization", tc.authHeader)
			}
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200 (must never block)", rec.Code)
			}

			logged := buf.String()
			if tc.wantAudited {
				if !strings.Contains(logged, "[SECURITY-AUDIT]") {
					t.Fatalf("expected [SECURITY-AUDIT] log, got %q", logged)
				}
				if !strings.Contains(logged, tc.wantHasAuth) {
					t.Fatalf("expected %q in log %q", tc.wantHasAuth, logged)
				}
			} else if logged != "" {
				t.Fatalf("expected no audit log for %s %s, got %q", tc.method, tc.reqPath, logged)
			}
		})
	}
}
