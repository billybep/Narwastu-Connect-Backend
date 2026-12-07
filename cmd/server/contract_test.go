package main

import (
	"app/internal/auth"
	myMiddleware "app/internal/middleware"
	"app/internal/server"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

func newContractTestEcho(secret string) *echo.Echo {
	e := echo.New()
	server.ConfigureMiddlewares(e)

	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})
	e.GET("/ping", func(c echo.Context) error {
		return c.String(http.StatusOK, "pong")
	})

	api := e.Group("/api", myMiddleware.JWTMiddleware(secret))
	api.GET("/me", func(c echo.Context) error {
		claims := c.Get("claims")
		return c.JSON(http.StatusOK, claims)
	})

	return e
}

func TestHealthSecurityHeadersAndRateLimitSkipper(t *testing.T) {
	e := newContractTestEcho("contract-test-secret")

	for i := 0; i < 75; i++ {
		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		req.RemoteAddr = "203.0.113.10:12345"
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("request %d to /health returned %d, want 200", i+1, rec.Code)
		}

		if i == 0 {
			var body map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("failed to decode /health JSON: %v", err)
			}
			if body["status"] != "ok" {
				t.Fatalf("body[status] = %q, want ok", body["status"])
			}
			if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
				t.Fatalf("X-Content-Type-Options = %q, want nosniff", got)
			}
			if got := rec.Header().Get("X-Frame-Options"); got != "SAMEORIGIN" {
				t.Fatalf("X-Frame-Options = %q, want SAMEORIGIN", got)
			}
		}
	}

	// Non-health routes must be rate limited after exceeding burst (60).
	gotRateLimited := false
	for i := 0; i < 80; i++ {
		req := httptest.NewRequest(http.MethodGet, "/ping", nil)
		req.RemoteAddr = "203.0.113.10:12345"
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		if rec.Code == http.StatusTooManyRequests {
			gotRateLimited = true
			break
		}
	}
	if !gotRateLimited {
		t.Fatal("expected non-health route to hit 429 Too Many Requests when exceeding burst")
	}
}

func TestAPIMeContract(t *testing.T) {
	const secret = "contract-test-secret"
	e := newContractTestEcho(secret)

	t.Run("missing token returns 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/me", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec.Code)
		}
	})

	t.Run("valid HS256 token returns non-null claims", func(t *testing.T) {
		claims := &auth.JWTClaims{
			UserID: 15,
			Email:  "user@narwastu.org",
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
				IssuedAt:  jwt.NewNumericDate(time.Now()),
			},
		}
		tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
		if err != nil {
			t.Fatalf("sign token: %v", err)
		}

		req := httptest.NewRequest(http.MethodGet, "/api/me", nil)
		req.Header.Set("Authorization", "Bearer "+tok)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200 (body=%s)", rec.Code, rec.Body.String())
		}

		var got map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("decode /api/me response: %v", err)
		}
		if got == nil {
			t.Fatal("expected non-null /api/me JSON object")
		}
		if got["user_id"] != float64(15) {
			t.Fatalf("user_id = %v, want 15", got["user_id"])
		}
		if got["email"] != "user@narwastu.org" {
			t.Fatalf("email = %v, want user@narwastu.org", got["email"])
		}
	})
}
