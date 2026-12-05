package api

import (
	"io"
	"net/http"
	"testing"

	"github.com/zap-proto/zip"
	"hanzo.ai/status/security"
)

func TestConfigHandler_ServeHTTP(t *testing.T) {
	securityConfig := &security.Config{
		OIDC: &security.OIDCConfig{
			IssuerURL:       "https://sso.gatus.io/",
			RedirectURL:     "http://localhost:80/authorization-code/callback",
			Scopes:          []string{"openid"},
			AllowedSubjects: []string{"user1@example.com"},
		},
	}
	handler := ConfigHandler{securityConfig: securityConfig}
	// Create a fake router. We're doing this because I need the gate to be initialized.
	app := zip.New(zip.Config{})
	app.Raw(http.MethodGet, "/v1/status/config", handler.GetConfig)
	protected := app.Group("")
	err := securityConfig.ApplySecurityMiddleware(protected)
	if err != nil {
		t.Error("expected err to be nil, but was", err)
	}
	protected.Raw(http.MethodGet, "/v1/status/endpoints/statuses", func(c *zip.Ctx) error {
		return c.String(http.StatusOK, "[]")
	})
	// Test the config handler
	request, _ := http.NewRequest("GET", "/v1/status/config", http.NoBody)
	response, err := app.Fiber().Test(request)
	if err != nil {
		t.Error("expected err to be nil, but was", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Error("expected code to be 200, but was", response.StatusCode)
	}
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Error("expected err to be nil, but was", err)
	}
	if string(body) != `{"announcements":[],"authenticated":false,"oidc":true}` {
		t.Error("expected body to be `{\"announcements\":[],\"authenticated\":false,\"oidc\":true}`, but was", string(body))
	}
}
