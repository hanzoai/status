package client

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

func generateTestRSAKey(t *testing.T) (*rsa.PrivateKey, string) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate RSA key: %v", err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatalf("marshal PKCS8: %v", err)
	}
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
	return key, string(pemBytes)
}

func makeTestIDToken(t *testing.T, key *rsa.PrivateKey, audience string, exp time.Time) string {
	t.Helper()
	tok, err := signRS256JWT(
		map[string]string{"alg": "RS256", "typ": "JWT"},
		map[string]any{
			"iss": "https://accounts.google.com",
			"aud": audience,
			"iat": time.Now().Unix(),
			"exp": exp.Unix(),
		},
		key,
	)
	if err != nil {
		t.Fatalf("sign test ID token: %v", err)
	}
	return tok
}

func TestIAP_ServiceAccountFlow(t *testing.T) {
	key, pemKey := generateTestRSAKey(t)
	const audience = "client-123.apps.googleusercontent.com"
	issuedToken := makeTestIDToken(t, key, audience, time.Now().Add(time.Hour))

	tokenSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatalf("parse form: %v", err)
		}
		if got := r.Form.Get("grant_type"); got != jwtBearerGrantType {
			t.Errorf("unexpected grant_type: %q", got)
		}
		if r.Form.Get("assertion") == "" {
			t.Error("expected non-empty JWT assertion")
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"id_token": issuedToken})
	}))
	defer tokenSrv.Close()

	credPath := filepath.Join(t.TempDir(), "sa.json")
	saJSON, err := json.Marshal(serviceAccountKey{
		Type:         serviceAccountCredType,
		PrivateKeyID: "key-1",
		PrivateKey:   pemKey,
		ClientEmail:  "probe@test.iam.gserviceaccount.com",
		TokenURI:     tokenSrv.URL,
	})
	if err != nil {
		t.Fatalf("marshal SA: %v", err)
	}
	if err := os.WriteFile(credPath, saJSON, 0o600); err != nil {
		t.Fatalf("write SA file: %v", err)
	}
	t.Setenv("GOOGLE_APPLICATION_CREDENTIALS", credPath)

	var gotAuth string
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusOK)
	}))
	defer backend.Close()

	c := configureIAP(&http.Client{Timeout: 5 * time.Second}, IAPConfig{Audience: audience})
	resp, err := c.Get(backend.URL)
	if err != nil {
		t.Fatalf("GET backend: %v", err)
	}
	resp.Body.Close()
	if gotAuth != "Bearer "+issuedToken {
		t.Fatalf("expected Authorization %q, got %q", "Bearer "+issuedToken, gotAuth)
	}
}

func TestIAP_MetadataServerFlow(t *testing.T) {
	key, _ := generateTestRSAKey(t)
	const audience = "meta-client.apps.googleusercontent.com"
	issuedToken := makeTestIDToken(t, key, audience, time.Now().Add(time.Hour))

	metaSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Metadata-Flavor") != "Google" {
			http.Error(w, "missing Metadata-Flavor", http.StatusForbidden)
			return
		}
		if got := r.URL.Query().Get("audience"); got != audience {
			http.Error(w, "wrong audience", http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte(issuedToken))
	}))
	defer metaSrv.Close()

	u, err := url.Parse(metaSrv.URL)
	if err != nil {
		t.Fatalf("parse metadata URL: %v", err)
	}
	t.Setenv("GOOGLE_APPLICATION_CREDENTIALS", "")
	t.Setenv("GCE_METADATA_HOST", u.Host)

	ctx := context.WithValue(context.Background(), oauth2.HTTPClient, metaSrv.Client())
	if !validateIAPToken(ctx, IAPConfig{Audience: audience}) {
		t.Fatal("expected validateIAPToken to succeed against metadata server")
	}
}

func TestValidateIAPJWT_Errors(t *testing.T) {
	key, _ := generateTestRSAKey(t)
	const audience = "expected-aud"

	if _, err := validateIAPJWT("not-a-jwt", audience); err == nil {
		t.Error("expected malformed JWT error")
	}
	expired := makeTestIDToken(t, key, audience, time.Now().Add(-time.Minute))
	if _, err := validateIAPJWT(expired, audience); err == nil || !strings.Contains(err.Error(), "expired") {
		t.Errorf("expected expired error, got %v", err)
	}
	wrongAud := makeTestIDToken(t, key, "other-aud", time.Now().Add(time.Hour))
	if _, err := validateIAPJWT(wrongAud, audience); err == nil || !strings.Contains(err.Error(), "audience") {
		t.Errorf("expected audience mismatch error, got %v", err)
	}
}
