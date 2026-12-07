package server

import (
	"app/internal/auth"
	"app/internal/config"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

func TestV1RouteSnapshot(t *testing.T) {
	e := New(Dependencies{
		Config: config.Config{
			JWT: config.JWTConfig{
				UserSecret:  "test-user-secret",
				AdminSecret: "test-admin-secret",
			},
		},
	})

	expectedRoutes := []string{
		// Public
		"GET /health",
		"GET /auth/google/login",
		"GET /auth/google/callback",
		"POST /auth/signout",
		"GET /verse/latest",
		"POST /verse",
		"POST /auth/mobile",
		"GET /events",
		"GET /events/weekly",
		"GET /events/:id",
		"GET /schedules",
		"GET /schedules/latest",
		"GET /schedules/:date",
		"POST /schedules",
		"POST /warta/upload",
		"GET /warta/latest",
		"GET /birthday/weekly",
		"GET /members",
		"GET /members/:id",
		"PUT /members/:id",
		"POST /members",
		"POST /members/:id/avatar",
		"DELETE /members/:id",
		"GET /articles/weekly",
		"GET /articles/monthly",
		"GET /articles/yearly",
		"GET /articles/:id",

		// User protected (/api/*)
		"DELETE /api/auth/delete",
		"GET /api/me",
		"POST /api/verse/:id/like",
		"POST /api/verse/:id/share",
		"POST /api/events",
		"PUT /api/events/:id",
		"DELETE /api/events/:id",
		"GET /api/accounts",
		"GET /api/accounts/:id/transactions",
		"POST /api/transactions",
		"GET /api/accounts/:id/balance",
		"GET /api/reports/finance/weekly",
		"GET /api/reports/finance/weekly/summary",
		"GET /api/reports/finance/weekly/accounts/:id",
		"GET /api/organization",
		"GET /api/organization/:category",
		"POST /api/organization",
		"PUT /api/organization/:id",
		"DELETE /api/organization/:id",

		// Admin (/admin/*)
		"POST /admin/login",
		"POST /admin/manage/create",
		"GET /admin/manage/admins",
		"GET /admin/list/events",
		"GET /admin/list/events/:id",
		"POST /admin/events",
		"PUT /admin/events/:id",
		"DELETE /admin/events/:id",
		"GET /admin/report/finance/transactions/:accountID",
		"GET /admin/report/finance/summary",
		"POST /admin/finance/income",
		"POST /admin/finance/expense",
		"GET /admin/list/schedules",
		"GET /admin/list/schedules/:id",
		"POST /admin/schedules",
		"PUT /admin/schedules/:id",
		"DELETE /admin/schedules/:id",
		"POST /admin/organization",
		"GET /admin/organization",
		"GET /admin/organization/:id",
		"PUT /admin/organization/:id",
		"DELETE /admin/organization/:id",
		"POST /admin/organization/:id/upload",
		"GET /admin/dashboard",
	}

	gotCounts := make(map[string]int)
	for _, r := range e.Routes() {
		if r.Method == echo.RouteNotFound {
			continue
		}
		key := r.Method + " " + r.Path
		gotCounts[key]++
	}

	// Verify no duplicate route registrations
	for key, count := range gotCounts {
		if count > 1 {
			t.Errorf("duplicate route registration detected: %s (%d times)", key, count)
		}
	}

	expectedSet := make(map[string]bool, len(expectedRoutes))
	for _, exp := range expectedRoutes {
		expectedSet[exp] = true
		if gotCounts[exp] == 0 {
			t.Errorf("missing expected v1 route: %s", exp)
		}
	}

	var extra []string
	for got := range gotCounts {
		if !expectedSet[got] {
			extra = append(extra, got)
		}
	}
	sort.Strings(extra)
	if len(extra) > 0 {
		t.Errorf("unexpected extra routes registered: %v", extra)
	}
}

func TestServerHealthAndAPIMeContract(t *testing.T) {
	const userSecret = "server-contract-secret"
	e := New(Dependencies{
		Config: config.Config{
			JWT: config.JWTConfig{
				UserSecret:  userSecret,
				AdminSecret: "server-admin-secret",
			},
		},
	})

	t.Run("GET /health returns 200 and security headers", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		var body map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode JSON: %v", err)
		}
		if body["status"] != "ok" {
			t.Fatalf("status field = %q, want ok", body["status"])
		}
		if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Fatalf("missing nosniff header")
		}
	})

	t.Run("GET /api/me rejects unauthenticated and accepts valid HS256 token", func(t *testing.T) {
		unauthReq := httptest.NewRequest(http.MethodGet, "/api/me", nil)
		unauthRec := httptest.NewRecorder()
		e.ServeHTTP(unauthRec, unauthReq)
		if unauthRec.Code != http.StatusUnauthorized {
			t.Fatalf("unauth status = %d, want 401", unauthRec.Code)
		}

		claims := &auth.JWTClaims{
			UserID: 33,
			Email:  "member@narwastu.org",
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
				IssuedAt:  jwt.NewNumericDate(time.Now()),
			},
		}
		tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(userSecret))
		if err != nil {
			t.Fatalf("sign token: %v", err)
		}

		authReq := httptest.NewRequest(http.MethodGet, "/api/me", nil)
		authReq.Header.Set("Authorization", "Bearer "+tok)
		authRec := httptest.NewRecorder()
		e.ServeHTTP(authRec, authReq)
		if authRec.Code != http.StatusOK {
			t.Fatalf("auth status = %d, want 200 (body=%s)", authRec.Code, authRec.Body.String())
		}

		var got map[string]any
		if err := json.Unmarshal(authRec.Body.Bytes(), &got); err != nil {
			t.Fatalf("decode /api/me: %v", err)
		}
		if got["user_id"] != float64(33) || got["email"] != "member@narwastu.org" {
			t.Fatalf("unexpected /api/me payload: %v", got)
		}
	})
}
