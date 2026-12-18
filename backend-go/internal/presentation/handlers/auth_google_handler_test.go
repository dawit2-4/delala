package handlers_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"delala-backend/internal/application/ports"
	"delala-backend/internal/domain/entities"
	"delala-backend/internal/domain/enums"
	"delala-backend/internal/presentation/handlers"
)

type fakeGoogleClient struct{ configured bool }

func (f fakeGoogleClient) Configured() bool { return f.configured }
func (f fakeGoogleClient) AuthURL(state, challenge string) string {
	return "https://accounts.google.com/o/oauth2/v2/auth?state=" + state + "&code_challenge=" + challenge
}
func (f fakeGoogleClient) ExchangeAndVerify(ctx context.Context, code, verifier string) (*ports.GoogleIdentity, error) {
	return &ports.GoogleIdentity{
		Subject: "sub-1", Email: "user@example.com", EmailVerified: true, FullName: "Google User",
	}, nil
}

type googleFakeAuth struct {
	ports.AuthService
	userID uuid.UUID
}

func (f googleFakeAuth) LoginWithGoogle(ctx context.Context, identity *ports.GoogleIdentity, ip, ua string) (*ports.AuthResult, error) {
	return &ports.AuthResult{User: &entities.User{
		ID: f.userID, FullName: identity.FullName, Role: enums.UserRoleCustomer,
		IsActive: true, EmailVerified: true, CreatedAt: time.Now(),
	}}, nil
}
func (f googleFakeAuth) CreateGoogleExchangeCode(ctx context.Context, userID uuid.UUID) (string, error) {
	return "exchange-code-123", nil
}
func (f googleFakeAuth) ExchangeGoogleCode(ctx context.Context, code string) (*ports.AuthResult, error) {
	return &ports.AuthResult{
		AccessToken: "access", RefreshToken: "refresh",
		User: &entities.User{ID: f.userID, FullName: "Google User", Role: enums.UserRoleCustomer, IsActive: true, CreatedAt: time.Now()},
	}, nil
}

func googleTestRouter(configured bool) *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := handlers.NewAuthHandler(
		googleFakeAuth{userID: uuid.New()},
		handlers.AuthHandlerOptions{
			GoogleClient: fakeGoogleClient{configured: configured},
			FrontendURL:  "http://localhost:3000",
		},
	)
	r := gin.New()
	r.GET("/api/v1/auth/providers", h.Providers)
	r.GET("/api/v1/auth/google/start", h.GoogleStart)
	r.GET("/api/v1/auth/google/callback", h.GoogleCallback)
	r.POST("/api/v1/auth/google/exchange", h.GoogleExchange)
	return r
}

func TestGoogleProvidersAndNotConfigured(t *testing.T) {
	r := googleTestRouter(false)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/auth/providers", nil))
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"google":false`)

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/auth/google/start", nil))
	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
	assert.Contains(t, w.Body.String(), "GOOGLE_NOT_CONFIGURED")
}

func TestGoogleStartRedirectsWithCookies(t *testing.T) {
	r := googleTestRouter(true)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/auth/google/start?next=/account", nil))
	require.Equal(t, http.StatusFound, w.Code)
	assert.Contains(t, w.Header().Get("Location"), "accounts.google.com")
	cookies := strings.Join(w.Header().Values("Set-Cookie"), ";")
	assert.Contains(t, cookies, "delala_google_state=")
	assert.Contains(t, cookies, "delala_google_verifier=")
	assert.Contains(t, cookies, "HttpOnly")
}

func TestGoogleCallbackStateMismatchRedirectsToLogin(t *testing.T) {
	r := googleTestRouter(true)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/google/callback?code=x&state=wrong", nil)
	req.AddCookie(&http.Cookie{Name: "delala_google_state", Value: "expected-state"})
	req.AddCookie(&http.Cookie{Name: "delala_google_verifier", Value: "verifier"})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusFound, w.Code)
	assert.Contains(t, w.Header().Get("Location"), "http://localhost:3000/login?error=google_state_mismatch")
}

func TestGoogleCallbackSuccessRedirectsWithExchangeCodeOnly(t *testing.T) {
	r := googleTestRouter(true)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/google/callback?code=auth-code&state=state-1", nil)
	req.AddCookie(&http.Cookie{Name: "delala_google_state", Value: "state-1"})
	req.AddCookie(&http.Cookie{Name: "delala_google_verifier", Value: "verifier"})
	req.AddCookie(&http.Cookie{Name: "delala_google_next", Value: "/account"})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusFound, w.Code)
	location := w.Header().Get("Location")
	assert.Contains(t, location, "http://localhost:3000/auth/google/callback?code=exchange-code-123")
	assert.Contains(t, location, "next=%2Faccount")
	assert.NotContains(t, location, "access")
	assert.NotContains(t, location, "refresh")
}

func TestGoogleCallbackCancelled(t *testing.T) {
	r := googleTestRouter(true)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/auth/google/callback?error=access_denied", nil))
	require.Equal(t, http.StatusFound, w.Code)
	assert.Contains(t, w.Header().Get("Location"), "error=google_cancelled")
}
