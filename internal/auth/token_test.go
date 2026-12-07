package auth

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
	"golang.org/x/oauth2"
)

func TestValidateJWTSecrets(t *testing.T) {
	tests := []struct {
		name        string
		jwtSecret   string
		adminSecret string
		wantErr     bool
	}{
		{name: "both empty", jwtSecret: "", adminSecret: "", wantErr: true},
		{name: "missing JWT_SECRET", jwtSecret: "   ", adminSecret: "admin-secret", wantErr: true},
		{name: "missing JWT_ADMIN_SECRET", jwtSecret: "user-secret", adminSecret: "", wantErr: true},
		{name: "both set", jwtSecret: "user-secret", adminSecret: "admin-secret", wantErr: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("JWT_SECRET", tc.jwtSecret)
			t.Setenv("JWT_ADMIN_SECRET", tc.adminSecret)

			err := ValidateJWTSecrets()
			if (err != nil) != tc.wantErr {
				t.Fatalf("ValidateJWTSecrets() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestAdminTokenRoundtripAndValidation(t *testing.T) {
	const adminSecret = "super-admin-secret-key"

	t.Run("valid roundtrip", func(t *testing.T) {
		t.Setenv("JWT_ADMIN_SECRET", adminSecret)

		tok, err := GenerateAdminToken(99, "sysadmin@example.com", "system_administrator", time.Hour)
		if err != nil {
			t.Fatalf("GenerateAdminToken error: %v", err)
		}

		claims, err := ParseAdminToken(tok)
		if err != nil {
			t.Fatalf("ParseAdminToken error: %v", err)
		}
		if claims.AdminID != 99 || claims.Email != "sysadmin@example.com" || claims.Role != "system_administrator" {
			t.Fatalf("unexpected claims: %+v", claims)
		}
	})

	t.Run("empty JWT_ADMIN_SECRET rejected", func(t *testing.T) {
		t.Setenv("JWT_ADMIN_SECRET", "")

		if _, err := GenerateAdminToken(1, "a@b.com", "administrator", time.Hour); err == nil {
			t.Fatal("expected error when JWT_ADMIN_SECRET is empty on generate")
		}
		if _, err := ParseAdminToken("some.token.value"); err == nil {
			t.Fatal("expected error when JWT_ADMIN_SECRET is empty on parse")
		}
	})

	t.Run("expired token rejected", func(t *testing.T) {
		t.Setenv("JWT_ADMIN_SECRET", adminSecret)

		tok, err := GenerateAdminToken(1, "a@b.com", "administrator", -time.Minute)
		if err != nil {
			t.Fatalf("GenerateAdminToken error: %v", err)
		}
		if _, err := ParseAdminToken(tok); err == nil {
			t.Fatal("expected expired token to fail")
		}
	})

	t.Run("wrong secret rejected", func(t *testing.T) {
		t.Setenv("JWT_ADMIN_SECRET", adminSecret)
		tok, err := GenerateAdminToken(1, "a@b.com", "administrator", time.Hour)
		if err != nil {
			t.Fatalf("GenerateAdminToken error: %v", err)
		}

		t.Setenv("JWT_ADMIN_SECRET", "different-secret")
		if _, err := ParseAdminToken(tok); err == nil {
			t.Fatal("expected wrong secret to fail")
		}
	})

	t.Run("alg none rejected", func(t *testing.T) {
		t.Setenv("JWT_ADMIN_SECRET", adminSecret)
		tok := jwt.NewWithClaims(jwt.SigningMethodNone, AdminClaims{
			AdminID: 1,
			Email:   "a@b.com",
			Role:    "system_administrator",
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			},
		})
		signed, err := tok.SignedString(jwt.UnsafeAllowNoneSignatureType)
		if err != nil {
			t.Fatalf("sign alg=none: %v", err)
		}
		if _, err := ParseAdminToken(signed); err == nil {
			t.Fatal("expected alg=none token to fail")
		}
	})

	t.Run("RS256 rejected", func(t *testing.T) {
		t.Setenv("JWT_ADMIN_SECRET", adminSecret)
		key, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			t.Fatalf("generate rsa key: %v", err)
		}
		tok := jwt.NewWithClaims(jwt.SigningMethodRS256, AdminClaims{
			AdminID: 1,
			Email:   "a@b.com",
			Role:    "system_administrator",
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			},
		})
		signed, err := tok.SignedString(key)
		if err != nil {
			t.Fatalf("sign RS256: %v", err)
		}
		if _, err := ParseAdminToken(signed); err == nil {
			t.Fatal("expected RS256 token to fail")
		}
	})
}

func TestAuthServiceGenerateJWT(t *testing.T) {
	svc := NewAuthService(nil, nil, nil)
	u := &User{ID: 7, Email: "member@example.com"}

	t.Run("fails when JWT_SECRET is empty", func(t *testing.T) {
		t.Setenv("JWT_SECRET", "")
		if _, err := svc.GenerateJWT(u); err == nil {
			t.Fatal("expected error when JWT_SECRET is empty")
		}
	})

	t.Run("succeeds with HS256 when JWT_SECRET is set", func(t *testing.T) {
		t.Setenv("JWT_SECRET", "user-jwt-secret")
		tokStr, err := svc.GenerateJWT(u)
		if err != nil {
			t.Fatalf("GenerateJWT error: %v", err)
		}

		claims := &JWTClaims{}
		tok, err := jwt.ParseWithClaims(
			tokStr,
			claims,
			func(token *jwt.Token) (interface{}, error) {
				return []byte("user-jwt-secret"), nil
			},
			jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		)
		if err != nil || !tok.Valid {
			t.Fatalf("expected valid HS256 token, got err=%v", err)
		}
		if claims.UserID != 7 || claims.Email != "member@example.com" {
			t.Fatalf("unexpected claims: %+v", claims)
		}
	})
}

func TestAuthHandlerGoogleLoginCookieSecure(t *testing.T) {
	tests := []struct {
		name           string
		appEnv         string
		cookieSecure   string
		forwardedProto string
		wantSecure     bool
	}{
		{
			name:       "local HTTP sets Secure=false",
			wantSecure: false,
		},
		{
			name:           "X-Forwarded-Proto https sets Secure=true",
			forwardedProto: "https",
			wantSecure:     true,
		},
		{
			name:       "APP_ENV production sets Secure=true",
			appEnv:     "production",
			wantSecure: true,
		},
		{
			name:         "COOKIE_SECURE true sets Secure=true",
			cookieSecure: "true",
			wantSecure:   true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("APP_ENV", tc.appEnv)
			t.Setenv("COOKIE_SECURE", tc.cookieSecure)

			svc := NewAuthService(nil, &oauth2.Config{
				ClientID: "test-client",
				Endpoint: oauth2.Endpoint{AuthURL: "https://accounts.google.com/o/oauth2/auth"},
			}, nil)
			h := NewAuthHandler(svc)

			e := echo.New()
			req := httptest.NewRequest(http.MethodGet, "/auth/google/login", nil)
			if tc.forwardedProto != "" {
				req.Header.Set("X-Forwarded-Proto", tc.forwardedProto)
			}
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)

			if err := h.GoogleLogin(c); err != nil {
				t.Fatalf("GoogleLogin error: %v", err)
			}

			var oauthCookie *http.Cookie
			for _, ck := range rec.Result().Cookies() {
				if ck.Name == "oauthstate" {
					oauthCookie = ck
					break
				}
			}
			if oauthCookie == nil {
				t.Fatal("expected oauthstate cookie to be set")
			}
			if !oauthCookie.HttpOnly {
				t.Fatal("expected oauthstate cookie to have HttpOnly=true")
			}
			if oauthCookie.Secure != tc.wantSecure {
				t.Fatalf("cookie.Secure = %v, want %v", oauthCookie.Secure, tc.wantSecure)
			}
		})
	}
}

func TestDeleteMyAccountSafeContextCheck(t *testing.T) {
	h := NewAuthHandler(NewAuthService(nil, nil, nil))
	e := echo.New()

	t.Run("missing userID returns 401 without panic", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/api/auth/delete", nil)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)

		if err := h.DeleteMyAccount(c); err != nil {
			t.Fatalf("DeleteMyAccount returned err: %v", err)
		}
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec.Code)
		}
	})

	t.Run("wrong userID type returns 401 without panic", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/api/auth/delete", nil)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)
		c.Set("userID", "not-a-uint")

		if err := h.DeleteMyAccount(c); err != nil {
			t.Fatalf("DeleteMyAccount returned err: %v", err)
		}
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec.Code)
		}
	})
}

func TestHandleGoogleIDTokenContextTimeout(t *testing.T) {
	slowServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(300 * time.Millisecond):
			w.WriteHeader(http.StatusOK)
		case <-r.Context().Done():
			return
		}
	}))
	defer slowServer.Close()

	svc := NewAuthService(nil, nil, nil)
	svc.googleTokenInfoURL = slowServer.URL + "?id_token="

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()

	start := time.Now()
	if _, err := svc.HandleGoogleIDTokenWithContext(ctx, "dummy-token"); err == nil {
		t.Fatal("expected error when outbound call exceeds context timeout")
	}
	if elapsed := time.Since(start); elapsed > 200*time.Millisecond {
		t.Fatalf("expected fast cancellation (<200ms), took %v", elapsed)
	}
}
