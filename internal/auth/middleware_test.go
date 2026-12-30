package auth

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	jose "gopkg.in/go-jose/go-jose.v2"
)

var (
	testSigningKeyOnce sync.Once
	testSigningKey     *rsa.PrivateKey
	testSigningKeyErr  error
)

func signingKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	testSigningKeyOnce.Do(func() {
		testSigningKey, testSigningKeyErr = rsa.GenerateKey(rand.Reader, 2048)
	})
	if testSigningKeyErr != nil {
		t.Fatalf("failed to generate RSA key: %v", testSigningKeyErr)
	}
	return testSigningKey
}

type fakeIdentityProvider struct {
	server        *httptest.Server
	key           *rsa.PrivateKey
	kid           string
	mu            sync.Mutex
	discoveryHits int
	discoveryPath string
	failDiscovery bool
}

func newFakeIdentityProvider(t *testing.T) *fakeIdentityProvider {
	t.Helper()

	idp := &fakeIdentityProvider{
		key: signingKey(t),
		kid: "test-key",
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		idp.mu.Lock()
		idp.discoveryHits++
		idp.discoveryPath = r.URL.Path
		fail := idp.failDiscovery
		idp.mu.Unlock()
		if fail {
			http.Error(w, "discovery disabled", http.StatusInternalServerError)
			return
		}
		if r.URL.Path != "/.well-known/openid-configuration" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"issuer":   idp.server.URL,
			"jwks_uri": idp.server.URL + "/jwks",
		})
	})
	mux.HandleFunc("/jwks", func(w http.ResponseWriter, r *http.Request) {
		jwks := jose.JSONWebKeySet{
			Keys: []jose.JSONWebKey{
				{
					Key:       &idp.key.PublicKey,
					KeyID:     idp.kid,
					Algorithm: string(jose.RS256),
					Use:       "sig",
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(jwks)
	})

	idp.server = httptest.NewServer(mux)
	t.Cleanup(idp.server.Close)
	return idp
}

func (f *fakeIdentityProvider) token(t *testing.T, issuer, subject string) string {
	t.Helper()

	payload, err := json.Marshal(map[string]interface{}{
		"iss": issuer,
		"sub": subject,
		"aud": "movie-graph",
		"exp": time.Now().Add(time.Hour).Unix(),
		"iat": time.Now().Add(-time.Minute).Unix(),
	})
	if err != nil {
		t.Fatalf("failed to marshal token claims: %v", err)
	}

	signer, err := jose.NewSigner(
		jose.SigningKey{Algorithm: jose.RS256, Key: f.key},
		(&jose.SignerOptions{}).WithType("JWT").WithHeader("kid", f.kid),
	)
	if err != nil {
		t.Fatalf("failed to create signer: %v", err)
	}

	signed, err := signer.Sign(payload)
	if err != nil {
		t.Fatalf("failed to sign token: %v", err)
	}

	token, err := signed.CompactSerialize()
	if err != nil {
		t.Fatalf("failed to serialize token: %v", err)
	}
	return token
}

func (f *fakeIdentityProvider) discoveryCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.discoveryHits
}

func TestMiddlewareReadsFullIssuerURLFromEnv(t *testing.T) {
	idp := newFakeIdentityProvider(t)
	t.Setenv("AUTH0_ISSUER_URL", idp.server.URL)
	t.Setenv("AUTH0_DOMAIN", strings.TrimPrefix(idp.server.URL, "http://"))
	t.Setenv("AUTH0_AUDIENCE", "movie-graph")

	var gotUserID string
	handler := Middleware()(AuthContextMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUserID, _ = r.Context().Value("userId").(string)
		w.WriteHeader(http.StatusOK)
	})))

	token := idp.token(t, idp.server.URL, "user-from-http-issuer")
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d for token from AUTH0_ISSUER_URL, got %d: %s", http.StatusOK, rec.Code, rec.Body.String())
	}
	if idp.discoveryCount() == 0 {
		t.Fatalf("expected middleware to fetch OIDC discovery from AUTH0_ISSUER_URL")
	}
	if gotUserID != "user-from-http-issuer" {
		t.Fatalf("expected userId %q in context, got %q", "user-from-http-issuer", gotUserID)
	}
}

func TestMiddlewareAuthenticatesTokenFromIssuerAndExposesSubject(t *testing.T) {
	idp := newFakeIdentityProvider(t)
	t.Setenv("AUTH0_ISSUER_URL", idp.server.URL)
	t.Setenv("AUTH0_AUDIENCE", "movie-graph")

	const subject = "auth0|subject-123"
	var gotUserID string
	called := false
	handler := Middleware()(AuthContextMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		gotUserID, _ = r.Context().Value("userId").(string)
		w.WriteHeader(http.StatusOK)
	})))

	token := idp.token(t, idp.server.URL, subject)
	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected authenticated request, got status %d: %s", rec.Code, rec.Body.String())
	}
	if !called {
		t.Fatalf("expected next handler to be called")
	}
	if gotUserID != subject {
		t.Fatalf("expected userId %q in context, got %q", subject, gotUserID)
	}
}

func TestMiddlewareRejectsTokenWithMismatchedIssuer(t *testing.T) {
	idp := newFakeIdentityProvider(t)
	t.Setenv("AUTH0_ISSUER_URL", idp.server.URL)
	t.Setenv("AUTH0_AUDIENCE", "movie-graph")

	called := false
	handler := Middleware()(AuthContextMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})))

	token := idp.token(t, "https://issuer.invalid/", "subject")
	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d for token with mismatched issuer, got %d: %s", http.StatusUnauthorized, rec.Code, rec.Body.String())
	}
	if called {
		t.Fatalf("expected next handler not to be called for mismatched issuer")
	}
}
