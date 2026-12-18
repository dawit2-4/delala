package google

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"delala-backend/internal/infrastructure/config"
)

// mockGoogle stands up fake token + JWKS endpoints signing ID tokens with
// a throwaway RSA key, so verification is exercised without credentials.
type mockGoogle struct {
	key    *rsa.PrivateKey
	claims map[string]interface{}
	server *httptest.Server
}

func newMockGoogle(t *testing.T, claims map[string]interface{}) *mockGoogle {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	m := &mockGoogle{key: key, claims: claims}
	mux := http.NewServeMux()
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, r.ParseForm())
		assert.Equal(t, "authorization_code", r.Form.Get("grant_type"))
		assert.Equal(t, "test-code", r.Form.Get("code"))
		assert.Equal(t, "test-verifier", r.Form.Get("code_verifier"))
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"id_token": m.sign(t)})
	})
	mux.HandleFunc("/certs", func(w http.ResponseWriter, r *http.Request) {
		n := base64.RawURLEncoding.EncodeToString(key.PublicKey.N.Bytes())
		e := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.PublicKey.E)).Bytes())
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"keys": []map[string]string{{"kid": "test-kid", "kty": "RSA", "n": n, "e": e}},
		})
	})
	m.server = httptest.NewServer(mux)
	t.Cleanup(m.server.Close)
	return m
}

func (m *mockGoogle) sign(t *testing.T) string {
	t.Helper()
	header, _ := json.Marshal(map[string]string{"alg": "RS256", "kid": "test-kid", "typ": "JWT"})
	payload, _ := json.Marshal(m.claims)
	unsigned := base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(payload)
	digest := sha256.Sum256([]byte(unsigned))
	sig, err := rsa.SignPKCS1v15(rand.Reader, m.key, crypto.SHA256, digest[:])
	require.NoError(t, err)
	return unsigned + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func (m *mockGoogle) client() *Client {
	c := NewClient(config.GoogleConfig{
		ClientID: "test-client-id", ClientSecret: "test-secret",
		RedirectURL: "http://localhost:8080/api/v1/auth/google/callback",
	})
	c.TokenEndpoint = m.server.URL + "/token"
	c.JWKSEndpoint = m.server.URL + "/certs"
	return c
}

func validClaims() map[string]interface{} {
	return map[string]interface{}{
		"iss": "https://accounts.google.com", "aud": "test-client-id",
		"sub": "google-sub-123", "email": "user@example.com",
		"email_verified": true, "name": "Test User",
		"exp": time.Now().Add(time.Hour).Unix(),
	}
}

func TestExchangeAndVerify_ValidToken(t *testing.T) {
	m := newMockGoogle(t, validClaims())
	identity, err := m.client().ExchangeAndVerify(context.Background(), "test-code", "test-verifier")
	require.NoError(t, err)
	assert.Equal(t, "google-sub-123", identity.Subject)
	assert.Equal(t, "user@example.com", identity.Email)
	assert.True(t, identity.EmailVerified)
	assert.Equal(t, "Test User", identity.FullName)
}

func TestExchangeAndVerify_Rejections(t *testing.T) {
	cases := map[string]func(map[string]interface{}){
		"wrong audience": func(c map[string]interface{}) { c["aud"] = "someone-else" },
		"wrong issuer":   func(c map[string]interface{}) { c["iss"] = "https://evil.example.com" },
		"expired":        func(c map[string]interface{}) { c["exp"] = time.Now().Add(-time.Hour).Unix() },
		"missing sub":    func(c map[string]interface{}) { delete(c, "sub") },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			claims := validClaims()
			mutate(claims)
			m := newMockGoogle(t, claims)
			_, err := m.client().ExchangeAndVerify(context.Background(), "test-code", "test-verifier")
			require.Error(t, err)
		})
	}
}

func TestExchangeAndVerify_TamperedSignatureRejected(t *testing.T) {
	m := newMockGoogle(t, validClaims())
	// Sign with a different key than the JWKS advertises.
	other, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	realKey := m.key
	m.key = other
	token := m.sign(t)
	m.key = realKey
	// Serve the tampered token directly through verifyIDToken.
	_, err = m.client().verifyIDToken(context.Background(), token)
	require.Error(t, err)
	fmt.Println("tamper check:", err)
}

func TestClient_NotConfigured(t *testing.T) {
	c := NewClient(config.GoogleConfig{})
	assert.False(t, c.Configured())
	_, err := c.ExchangeAndVerify(context.Background(), "code", "verifier")
	require.Error(t, err)
}

func TestAuthURL(t *testing.T) {
	c := NewClient(config.GoogleConfig{ClientID: "cid", ClientSecret: "s", RedirectURL: "http://localhost:8080/cb"})
	u := c.AuthURL("state-123", "challenge-abc")
	assert.Contains(t, u, "accounts.google.com")
	assert.Contains(t, u, "state=state-123")
	assert.Contains(t, u, "code_challenge=challenge-abc")
	assert.Contains(t, u, "code_challenge_method=S256")
	assert.Contains(t, u, "scope=openid+email+profile")
}
