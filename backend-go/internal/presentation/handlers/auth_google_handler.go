package handlers

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"

	"delala-backend/internal/application/dtos"
	"delala-backend/internal/presentation/common"
)

// Google login endpoints. Flow:
//  1. GET /auth/providers          -> {"google": true|false}
//  2. GET /auth/google/start?next=/account
//     sets state + PKCE verifier + next in httpOnly cookies and redirects
//     the browser to Google's consent screen.
//  3. GET /auth/google/callback?code=...&state=...
//     validates state, exchanges the code server-side, verifies the ID
//     token, links/creates the account, then redirects to the frontend
//     callback page with a short-lived single-use exchange code.
//  4. POST /auth/google/exchange {code} -> normal Delala tokens.
// Access/refresh tokens never appear in a redirect URL.

const (
	googleStateCookie    = "delala_google_state"
	googleVerifierCookie = "delala_google_verifier"
	googleNextCookie     = "delala_google_next"
	googleCookiePath     = "/api/v1/auth/google"
	googleCookieMaxAge   = 600 // 10 minutes to complete consent
)

func (h *AuthHandler) googleConfigured() bool {
	return h.googleClient != nil && h.googleClient.Configured()
}

func (h *AuthHandler) Providers(c *gin.Context) {
	c.JSON(http.StatusOK, dtos.AuthProvidersResponse{Google: h.googleConfigured()})
}

func randomToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// safeNextPath only allows local paths (no open redirects).
func safeNextPath(next string) string {
	if next == "" || !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") {
		return "/"
	}
	if strings.Contains(next, "\\") {
		return "/"
	}
	return next
}

func (h *AuthHandler) setGoogleCookie(c *gin.Context, name, value string, maxAge int) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(name, value, maxAge, googleCookiePath, "", h.secureCookies, true)
}

func (h *AuthHandler) clearGoogleCookies(c *gin.Context) {
	for _, name := range []string{googleStateCookie, googleVerifierCookie, googleNextCookie} {
		h.setGoogleCookie(c, name, "", -1)
	}
}

func (h *AuthHandler) frontendRedirect(c *gin.Context, path string, query url.Values) {
	base := strings.TrimRight(h.frontendURL, "/")
	if base == "" {
		base = "http://localhost:3000"
	}
	target := base + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	c.Redirect(http.StatusFound, target)
}

func (h *AuthHandler) googleErrorRedirect(c *gin.Context, reason string) {
	h.clearGoogleCookies(c)
	q := url.Values{}
	q.Set("error", reason)
	h.frontendRedirect(c, "/login", q)
}

func (h *AuthHandler) GoogleStart(c *gin.Context) {
	if !h.googleConfigured() {
		c.JSON(http.StatusServiceUnavailable, dtos.ErrorResponse{
			Success:   false,
			Message:   "Google login is not configured on this server",
			ErrorCode: common.StringPtr("GOOGLE_NOT_CONFIGURED"),
		})
		return
	}
	state, err := randomToken()
	if err != nil {
		common.RespondError(c, err)
		return
	}
	verifier, err := randomToken()
	if err != nil {
		common.RespondError(c, err)
		return
	}
	challengeSum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(challengeSum[:])

	h.setGoogleCookie(c, googleStateCookie, state, googleCookieMaxAge)
	h.setGoogleCookie(c, googleVerifierCookie, verifier, googleCookieMaxAge)
	h.setGoogleCookie(c, googleNextCookie, safeNextPath(c.Query("next")), googleCookieMaxAge)
	c.Redirect(http.StatusFound, h.googleClient.AuthURL(state, challenge))
}

func (h *AuthHandler) GoogleCallback(c *gin.Context) {
	if !h.googleConfigured() {
		h.googleErrorRedirect(c, "google_not_configured")
		return
	}
	// User cancelled at Google, or Google returned an error.
	if c.Query("error") != "" {
		h.googleErrorRedirect(c, "google_cancelled")
		return
	}
	stateCookie, err := c.Cookie(googleStateCookie)
	if err != nil || stateCookie == "" ||
		subtle.ConstantTimeCompare([]byte(stateCookie), []byte(c.Query("state"))) != 1 {
		h.googleErrorRedirect(c, "google_state_mismatch")
		return
	}
	verifier, err := c.Cookie(googleVerifierCookie)
	if err != nil || verifier == "" || c.Query("code") == "" {
		h.googleErrorRedirect(c, "google_failed")
		return
	}
	next, _ := c.Cookie(googleNextCookie)
	next = safeNextPath(next)

	identity, err := h.googleClient.ExchangeAndVerify(c.Request.Context(), c.Query("code"), verifier)
	if err != nil {
		log.Warn().Err(err).Msg("Google ID token exchange/verification failed")
		h.googleErrorRedirect(c, "google_failed")
		return
	}
	result, err := h.authService.LoginWithGoogle(c.Request.Context(), identity, c.ClientIP(), c.GetHeader("User-Agent"))
	if err != nil {
		log.Warn().Err(err).Msg("Google login rejected")
		h.googleErrorRedirect(c, "google_failed")
		return
	}
	exchangeCode, err := h.authService.CreateGoogleExchangeCode(c.Request.Context(), result.User.ID)
	if err != nil {
		log.Error().Err(err).Msg("Failed to create Google exchange code")
		h.googleErrorRedirect(c, "google_failed")
		return
	}
	h.clearGoogleCookies(c)
	q := url.Values{}
	q.Set("code", exchangeCode)
	q.Set("next", next)
	h.frontendRedirect(c, "/auth/google/callback", q)
}

func (h *AuthHandler) GoogleExchange(c *gin.Context) {
	if !h.googleConfigured() {
		c.JSON(http.StatusServiceUnavailable, dtos.ErrorResponse{
			Success:   false,
			Message:   "Google login is not configured on this server",
			ErrorCode: common.StringPtr("GOOGLE_NOT_CONFIGURED"),
		})
		return
	}
	var req struct {
		Code string `json:"code" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondValidationError(c, err)
		return
	}
	result, err := h.authService.ExchangeGoogleCode(c.Request.Context(), req.Code)
	if err != nil {
		common.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, dtos.AuthResponse{
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
		User:         toUserInfo(result.User),
	})
}
