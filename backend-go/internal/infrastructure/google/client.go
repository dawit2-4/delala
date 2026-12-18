// Package google implements the server side of "Login with Google":
// OAuth 2.0 authorization-code flow with PKCE, and ID-token verification
// against Google's published JWKS. Endpoints are fields so tests can point
// them at local mock servers; production uses Google's real URLs.
package google

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"delala-backend/internal/application/ports"
	"delala-backend/internal/infrastructure/config"
)

const (
	defaultAuthURL  = "https://accounts.google.com/o/oauth2/v2/auth"
	defaultTokenURL = "https://oauth2.googleapis.com/token" // #nosec G101 -- public endpoint, not a credential
	defaultJWKSURL  = "https://www.googleapis.com/oauth2/v3/certs"
)

// Client talks to Google's OAuth endpoints. A client built from an
// unconfigured GoogleConfig reports Configured() == false and refuses to
// run the flow; the rest of the app keeps working without Google.
type Client struct {
	cfg           config.GoogleConfig
	AuthEndpoint  string
	TokenEndpoint string
	JWKSEndpoint  string
	HTTPClient    *http.Client

	mu   sync.Mutex
	keys map[string]*rsa.PublicKey
}

func NewClient(cfg config.GoogleConfig) *Client {
	return &Client{
		cfg:           cfg,
		AuthEndpoint:  defaultAuthURL,
		TokenEndpoint: defaultTokenURL,
		JWKSEndpoint:  defaultJWKSURL,
		HTTPClient:    &http.Client{Timeout: 15 * time.Second},
		keys:          map[string]*rsa.PublicKey{},
	}
}

func (c *Client) Configured() bool { return c.cfg.Configured() }

// AuthURL builds the Google consent URL. Only identity scopes are
// requested; Delala never asks for Gmail/Drive/etc. access.
func (c *Client) AuthURL(state, codeChallenge string) string {
	q := url.Values{}
	q.Set("client_id", c.cfg.ClientID)
	q.Set("redirect_uri", c.cfg.RedirectURL)
	q.Set("response_type", "code")
	q.Set("scope", "openid email profile")
	q.Set("state", state)
	q.Set("code_challenge", codeChallenge)
	q.Set("code_challenge_method", "S256")
	q.Set("prompt", "select_account")
	return c.AuthEndpoint + "?" + q.Encode()
}

type tokenResponse struct {
	IDToken string `json:"id_token"`
}

// ExchangeAndVerify swaps the authorization code (with the PKCE verifier)
// for tokens server-side, then verifies the ID token: RS256 signature
// against Google's JWKS, issuer, audience == our client ID, and expiry.
// Email verification is reported, not enforced here — the auth service
// rejects unverified emails before any linking/creation.
func (c *Client) ExchangeAndVerify(ctx context.Context, code, codeVerifier string) (*ports.GoogleIdentity, error) {
	if !c.Configured() {
		return nil, fmt.Errorf("google login is not configured")
	}
	form := url.Values{}
	form.Set("code", code)
	form.Set("client_id", c.cfg.ClientID)
	form.Set("client_secret", c.cfg.ClientSecret)
	form.Set("redirect_uri", c.cfg.RedirectURL)
	form.Set("grant_type", "authorization_code")
	form.Set("code_verifier", codeVerifier)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.TokenEndpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("google token exchange failed: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("google token exchange rejected (status %d)", resp.StatusCode)
	}
	var tokens tokenResponse
	if err := json.Unmarshal(body, &tokens); err != nil || tokens.IDToken == "" {
		return nil, fmt.Errorf("google token response had no ID token")
	}
	return c.verifyIDToken(ctx, tokens.IDToken)
}

type idTokenClaims struct {
	Issuer        string `json:"iss"`
	Audience      string `json:"aud"`
	Subject       string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
	ExpiresAt     int64  `json:"exp"`
}

func (c *Client) verifyIDToken(ctx context.Context, raw string) (*ports.GoogleIdentity, error) {
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("malformed ID token")
	}
	var header struct {
		Alg string `json:"alg"`
		Kid string `json:"kid"`
	}
	headerJSON, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil || json.Unmarshal(headerJSON, &header) != nil {
		return nil, fmt.Errorf("malformed ID token header")
	}
	if header.Alg != "RS256" || header.Kid == "" {
		return nil, fmt.Errorf("unexpected ID token signing algorithm")
	}
	key, err := c.publicKey(ctx, header.Kid)
	if err != nil {
		return nil, err
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return nil, fmt.Errorf("malformed ID token signature")
	}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if err := rsa.VerifyPKCS1v15(key, crypto.SHA256, digest[:], signature); err != nil {
		return nil, fmt.Errorf("ID token signature verification failed")
	}
	claimsJSON, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("malformed ID token claims")
	}
	var claims idTokenClaims
	if err := json.Unmarshal(claimsJSON, &claims); err != nil {
		return nil, fmt.Errorf("malformed ID token claims")
	}
	if claims.Issuer != "https://accounts.google.com" && claims.Issuer != "accounts.google.com" {
		return nil, fmt.Errorf("unexpected ID token issuer")
	}
	if claims.Audience != c.cfg.ClientID {
		return nil, fmt.Errorf("ID token was not issued for this application")
	}
	if claims.ExpiresAt <= time.Now().Unix() {
		return nil, fmt.Errorf("ID token has expired")
	}
	if claims.Subject == "" || claims.Email == "" {
		return nil, fmt.Errorf("ID token missing subject or email")
	}
	return &ports.GoogleIdentity{
		Subject:       claims.Subject,
		Email:         claims.Email,
		EmailVerified: claims.EmailVerified,
		FullName:      claims.Name,
	}, nil
}

// publicKey returns Google's RSA key for kid, caching keys and refetching
// the JWKS once on an unknown kid (key rotation).
func (c *Client) publicKey(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	c.mu.Lock()
	key, ok := c.keys[kid]
	c.mu.Unlock()
	if ok {
		return key, nil
	}
	if err := c.fetchJWKS(ctx); err != nil {
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	key, ok = c.keys[kid]
	if !ok {
		return nil, fmt.Errorf("unknown ID token signing key")
	}
	return key, nil
}

func (c *Client) fetchJWKS(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.JWKSEndpoint, nil)
	if err != nil {
		return err
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to fetch Google signing keys: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to fetch Google signing keys (status %d)", resp.StatusCode)
	}
	var jwks struct {
		Keys []struct {
			Kid string `json:"kid"`
			Kty string `json:"kty"`
			N   string `json:"n"`
			E   string `json:"e"`
		} `json:"keys"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&jwks); err != nil {
		return fmt.Errorf("malformed Google signing keys: %w", err)
	}
	keys := map[string]*rsa.PublicKey{}
	for _, k := range jwks.Keys {
		if k.Kty != "RSA" || k.Kid == "" {
			continue
		}
		nBytes, err := base64.RawURLEncoding.DecodeString(k.N)
		if err != nil {
			continue
		}
		eBytes, err := base64.RawURLEncoding.DecodeString(k.E)
		if err != nil || len(eBytes) == 0 || len(eBytes) > 4 {
			continue
		}
		e := 0
		for _, b := range eBytes {
			e = e<<8 | int(b)
		}
		keys[k.Kid] = &rsa.PublicKey{N: new(big.Int).SetBytes(nBytes), E: e}
	}
	if len(keys) == 0 {
		return fmt.Errorf("no usable Google signing keys")
	}
	c.mu.Lock()
	c.keys = keys
	c.mu.Unlock()
	return nil
}

var _ ports.GoogleOAuthClient = (*Client)(nil)
