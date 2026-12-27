package client

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"golang.org/x/oauth2"
)

const (
	defaultGoogleTokenURL   = "https://oauth2.googleapis.com/token"
	defaultMetadataHost     = "metadata.google.internal"
	jwtBearerGrantType      = "urn:ietf:params:oauth:grant-type:jwt-bearer"
	serviceAccountCredType  = "service_account"
	maxIAPTokenResponseSize = 1 << 20
)

type serviceAccountKey struct {
	Type         string `json:"type"`
	PrivateKeyID string `json:"private_key_id"`
	PrivateKey   string `json:"private_key"`
	ClientEmail  string `json:"client_email"`
	TokenURI     string `json:"token_uri"`
}

type iapTokenSource struct {
	ctx        context.Context
	httpClient *http.Client
	audience   string
	sa         *serviceAccountKey
	saKey      *rsa.PrivateKey
}

func newIAPTokenSource(ctx context.Context, audience string) (oauth2.TokenSource, error) {
	if audience == "" {
		return nil, errors.New("iap: audience must not be empty")
	}
	httpClient := http.DefaultClient
	if hc, ok := ctx.Value(oauth2.HTTPClient).(*http.Client); ok && hc != nil {
		httpClient = hc
	}
	src := &iapTokenSource{
		ctx:        ctx,
		httpClient: httpClient,
		audience:   audience,
	}
	if credPath := os.Getenv("GOOGLE_APPLICATION_CREDENTIALS"); credPath != "" {
		sa, key, err := loadServiceAccount(credPath)
		if err != nil {
			return nil, err
		}
		src.sa = sa
		src.saKey = key
	}
	return oauth2.ReuseTokenSource(nil, src), nil
}

func loadServiceAccount(path string) (*serviceAccountKey, *rsa.PrivateKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, fmt.Errorf("iap: read credentials file: %w", err)
	}
	var sa serviceAccountKey
	if err := json.Unmarshal(data, &sa); err != nil {
		return nil, nil, fmt.Errorf("iap: parse credentials file: %w", err)
	}
	if sa.Type != "" && sa.Type != serviceAccountCredType {
		return nil, nil, fmt.Errorf("iap: unsupported credential type %q", sa.Type)
	}
	if sa.ClientEmail == "" || sa.PrivateKey == "" {
		return nil, nil, errors.New("iap: service account missing client_email or private_key")
	}
	if sa.TokenURI == "" {
		sa.TokenURI = defaultGoogleTokenURL
	}
	key, err := parseRSAPrivateKey(sa.PrivateKey)
	if err != nil {
		return nil, nil, err
	}
	return &sa, key, nil
}

func parseRSAPrivateKey(pemStr string) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(pemStr))
	if block == nil {
		return nil, errors.New("iap: invalid PEM private key")
	}
	if parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
		rsaKey, ok := parsed.(*rsa.PrivateKey)
		if !ok {
			return nil, errors.New("iap: private key is not RSA")
		}
		return rsaKey, nil
	}
	rsaKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("iap: parse RSA private key: %w", err)
	}
	return rsaKey, nil
}

func (s *iapTokenSource) Token() (*oauth2.Token, error) {
	var (
		raw string
		err error
	)
	if s.sa != nil {
		raw, err = s.fetchServiceAccountIDToken()
	} else {
		raw, err = s.fetchMetadataIDToken()
	}
	if err != nil {
		return nil, err
	}
	exp, err := validateIAPJWT(raw, s.audience)
	if err != nil {
		return nil, err
	}
	return &oauth2.Token{
		AccessToken: raw,
		TokenType:   "Bearer",
		Expiry:      exp,
	}, nil
}

func (s *iapTokenSource) fetchServiceAccountIDToken() (string, error) {
	now := time.Now().Unix()
	header := map[string]string{
		"alg": "RS256",
		"typ": "JWT",
	}
	if s.sa.PrivateKeyID != "" {
		header["kid"] = s.sa.PrivateKeyID
	}
	claims := map[string]any{
		"iss":             s.sa.ClientEmail,
		"sub":             s.sa.ClientEmail,
		"aud":             s.sa.TokenURI,
		"target_audience": s.audience,
		"iat":             now,
		"exp":             now + 3600,
	}
	assertion, err := signRS256JWT(header, claims, s.saKey)
	if err != nil {
		return "", err
	}
	form := url.Values{
		"grant_type": {jwtBearerGrantType},
		"assertion":  {assertion},
	}
	req, err := http.NewRequestWithContext(s.ctx, http.MethodPost, s.sa.TokenURI, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxIAPTokenResponseSize))
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("iap: token exchange status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var tokenResp struct {
		IDToken string `json:"id_token"`
	}
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return "", fmt.Errorf("iap: decode token response: %w", err)
	}
	if tokenResp.IDToken == "" {
		return "", errors.New("iap: token response missing id_token")
	}
	return tokenResp.IDToken, nil
}

func (s *iapTokenSource) fetchMetadataIDToken() (string, error) {
	host := os.Getenv("GCE_METADATA_HOST")
	if host == "" {
		host = defaultMetadataHost
	}
	u := fmt.Sprintf("http://%s/computeMetadata/v1/instance/service-accounts/default/identity?audience=%s&format=full",
		host, url.QueryEscape(s.audience))
	req, err := http.NewRequestWithContext(s.ctx, http.MethodGet, u, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Metadata-Flavor", "Google")
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxIAPTokenResponseSize))
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("iap: metadata server status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	token := strings.TrimSpace(string(body))
	if token == "" {
		return "", errors.New("iap: metadata server returned empty token")
	}
	return token, nil
}

func signRS256JWT(header map[string]string, claims map[string]any, key *rsa.PrivateKey) (string, error) {
	hJSON, err := json.Marshal(header)
	if err != nil {
		return "", err
	}
	cJSON, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	signingInput := base64.RawURLEncoding.EncodeToString(hJSON) + "." + base64.RawURLEncoding.EncodeToString(cJSON)
	sum := sha256.Sum256([]byte(signingInput))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		return "", err
	}
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(sig), nil
}

// validateIAPJWT verifies structural integrity, audience, and expiration of a JWT ID token.
func validateIAPJWT(rawToken, expectedAudience string) (time.Time, error) {
	parts := strings.Split(rawToken, ".")
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		return time.Time{}, errors.New("iap: malformed JWT")
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return time.Time{}, fmt.Errorf("iap: decode JWT payload: %w", err)
	}
	var claims struct {
		Aud json.RawMessage `json:"aud"`
		Exp int64           `json:"exp"`
	}
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return time.Time{}, fmt.Errorf("iap: parse JWT claims: %w", err)
	}
	if claims.Exp == 0 {
		return time.Time{}, errors.New("iap: JWT missing exp claim")
	}
	exp := time.Unix(claims.Exp, 0)
	if !time.Now().Before(exp) {
		return time.Time{}, errors.New("iap: JWT expired")
	}
	if expectedAudience != "" && !jwtAudienceMatches(claims.Aud, expectedAudience) {
		return time.Time{}, fmt.Errorf("iap: JWT audience mismatch")
	}
	return exp, nil
}

func jwtAudienceMatches(raw json.RawMessage, expected string) bool {
	if len(raw) == 0 {
		return false
	}
	var single string
	if err := json.Unmarshal(raw, &single); err == nil {
		return single == expected
	}
	var multi []string
	if err := json.Unmarshal(raw, &multi); err == nil {
		for _, a := range multi {
			if a == expected {
				return true
			}
		}
	}
	return false
}
