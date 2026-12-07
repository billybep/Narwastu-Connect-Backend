package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/oauth2"

	"firebase.google.com/go/v4/auth"
)

const (
	defaultGoogleUserInfoURL  = "https://www.googleapis.com/oauth2/v2/userinfo?access_token="
	defaultGoogleTokenInfoURL = "https://oauth2.googleapis.com/tokeninfo?id_token="
	defaultOutboundTimeout    = 10 * time.Second
)

type AuthService struct {
	repo               *UserRepository
	config             *oauth2.Config
	firebaseAuth       *auth.Client
	httpClient         *http.Client
	googleUserInfoURL  string
	googleTokenInfoURL string
}

func NewAuthService(repo *UserRepository, cfg *oauth2.Config, fb *auth.Client) *AuthService {
	return &AuthService{
		repo:         repo,
		config:       cfg,
		firebaseAuth: fb,
		httpClient:   &http.Client{Timeout: defaultOutboundTimeout},
	}
}

func (s *AuthService) getHTTPClient() *http.Client {
	if s.httpClient != nil {
		return s.httpClient
	}
	return &http.Client{Timeout: defaultOutboundTimeout}
}

func withOutboundTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	if ctx == nil {
		ctx = context.Background()
	}
	if _, hasDeadline := ctx.Deadline(); hasDeadline {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, defaultOutboundTimeout)
}

func NewFirebaseAuth() *auth.Client {
	// langsung return client global hasil InitFirebase()
	if FirebaseAuth == nil {
		panic("FirebaseAuth not initialized. Call InitFirebase() first.")
	}
	return FirebaseAuth
}

// ---- method baru di AuthService ----
func (s *AuthService) HandleFirebaseIDToken(idToken string) (*User, error) {
	return s.HandleFirebaseIDTokenWithContext(context.Background(), idToken)
}

func (s *AuthService) HandleFirebaseIDTokenWithContext(ctx context.Context, idToken string) (*User, error) {
	ctx, cancel := withOutboundTimeout(ctx)
	defer cancel()

	token, err := s.firebaseAuth.VerifyIDToken(ctx, idToken)
	if err != nil {
		return nil, errors.New("invalid firebase id token")
	}

	userRec, err := s.firebaseAuth.GetUser(ctx, token.UID)
	if err != nil {
		return nil, err
	}

	email := userRec.Email
	name := userRec.DisplayName
	avatar := userRec.PhotoURL

	// 🔑 unify: cek berdasarkan email
	var u *User
	if email != "" {
		u, _ = s.repo.FindByEmail(email)
	}

	if u == nil {
		// buat user baru provider = google (unified)
		u = &User{
			Provider:   "google",
			ProviderID: token.UID,
			Email:      email,
			Name:       &name,
			AvatarURL:  &avatar,
		}
		if err := s.repo.Create(u); err != nil {
			return nil, err
		}
	} else {
		// update data
		u.Provider = "google"
		u.ProviderID = token.UID
		if name != "" {
			u.Name = &name
		}
		if avatar != "" {
			u.AvatarURL = &avatar
		}
		_ = s.repo.Save(u)
	}

	return u, nil
}

func (s *AuthService) GenerateJWT(u *User) (string, error) {
	secret := os.Getenv("JWT_SECRET")
	if strings.TrimSpace(secret) == "" {
		return "", errors.New("JWT_SECRET is not configured")
	}

	claims := &JWTClaims{
		UserID: u.ID,
		Email:  u.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			// Bisa tambahkan expired time biar token gak abadi
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret)) // jwtSecret kamu define di service
}

// Exchange code -> token -> userinfo, then upsert
func (s *AuthService) HandleGoogleCallback(code string) (*User, error) {
	return s.HandleGoogleCallbackWithContext(context.Background(), code)
}

func (s *AuthService) HandleGoogleCallbackWithContext(ctx context.Context, code string) (*User, error) {
	ctx, cancel := withOutboundTimeout(ctx)
	defer cancel()

	tok, err := s.config.Exchange(ctx, code)
	if err != nil {
		return nil, err
	}

	baseURL := s.googleUserInfoURL
	if baseURL == "" {
		baseURL = defaultGoogleUserInfoURL
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+url.QueryEscape(tok.AccessToken), nil)
	if err != nil {
		return nil, err
	}

	resp, err := s.getHTTPClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("failed to fetch google userinfo")
	}

	var info GoogleUserInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, err
	}
	if info.ID == "" {
		return nil, errors.New("google user id empty")
	}

	// find or create
	u, err := s.repo.FindByProvider(info.ID, "google")
	if err != nil {
		// create
		email := info.Email
		name := info.Name
		avatar := info.Picture
		u = &User{
			Provider:   "google",
			ProviderID: info.ID,
			Email:      email,
			Name:       &name,
			AvatarURL:  &avatar,
		}
		if err := s.repo.Create(u); err != nil {
			return nil, err
		}
	} else {
		// update minimal fields
		if info.Email != "" {
			u.Email = info.Email
		}
		if info.Name != "" {
			u.Name = &info.Name
		}
		if info.Picture != "" {
			u.AvatarURL = &info.Picture
		}
		_ = s.repo.Save(u)
	}
	return u, nil
}

// HandleGoogleIDToken dipakai untuk login via Flutter (google_sign_in)
func (s *AuthService) HandleGoogleIDToken(idToken string) (*User, error) {
	return s.HandleGoogleIDTokenWithContext(context.Background(), idToken)
}

func (s *AuthService) HandleGoogleIDTokenWithContext(ctx context.Context, idToken string) (*User, error) {
	ctx, cancel := withOutboundTimeout(ctx)
	defer cancel()

	baseURL := s.googleTokenInfoURL
	if baseURL == "" {
		baseURL = defaultGoogleTokenInfoURL
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+url.QueryEscape(idToken), nil)
	if err != nil {
		return nil, err
	}

	resp, err := s.getHTTPClient().Do(req)
	if err != nil {
		return nil, errors.New("invalid google id token")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("invalid google id token")
	}

	var info struct {
		Sub     string `json:"sub"`
		Email   string `json:"email"`
		Name    string `json:"name"`
		Picture string `json:"picture"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, err
	}
	if info.Sub == "" {
		return nil, errors.New("google user sub empty")
	}

	// 🔑 unify: cek by email dulu
	var u *User
	if info.Email != "" {
		u, _ = s.repo.FindByEmail(info.Email)
	}

	if u == nil {
		u = &User{
			Provider:   "google",
			ProviderID: info.Sub,
			Email:      info.Email,
			Name:       &info.Name,
			AvatarURL:  &info.Picture,
		}
		if err := s.repo.Create(u); err != nil {
			return nil, err
		}
	} else {
		u.ProviderID = info.Sub
		if info.Name != "" {
			u.Name = &info.Name
		}
		if info.Picture != "" {
			u.AvatarURL = &info.Picture
		}
		_ = s.repo.Save(u)
	}

	return u, nil
}

func (s *AuthService) DeleteUser(userID uint) error {
	return s.repo.DeleteUser(userID)
}
