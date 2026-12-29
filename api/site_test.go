package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"hanzo.ai/status/config"
	"hanzo.ai/status/config/endpoint"
	"hanzo.ai/status/config/ui"
	"hanzo.ai/status/storage"
	"hanzo.ai/status/storage/store"
	"hanzo.ai/status/watchdog"
	static "hanzo.ai/status/web"
)

func TestMultiBrandSitesRoutingAndFiltering(t *testing.T) {
	defer store.Get().Clear()

	hanzoUI := &ui.Config{Brand: "hanzo", Title: "Hanzo Status", Description: "Hanzo ecosystem health"}
	luxUI := &ui.Config{Brand: "lux", Title: "Lux Status", Description: "Lux network health"}
	zooUI := &ui.Config{Brand: "zoo", Title: "Zoo Status", Description: "Zoo network health"}
	for _, u := range []*ui.Config{hanzoUI, luxUI, zooUI} {
		if err := u.ValidateAndSetDefaults(); err != nil {
			t.Fatal(err)
		}
	}

	cfg := &config.Config{
		Storage: &storage.Config{MaximumNumberOfResults: 20},
		UI:      hanzoUI,
		Sites: []*config.Site{
			{Hosts: []string{"status.lux.network", "luxstat.us"}, Groups: []string{"Lux Mainnet", "Lux Web"}, UI: luxUI},
			{Hosts: []string{"status.zoo.network", "status.zoo.ngo"}, Groups: []string{"Zoo Mainnet", "Zoo Web"}, UI: zooUI},
		},
		Endpoints: []*endpoint.Endpoint{
			{Name: "api.hanzo.ai", Group: "Core API"},
			{Name: "C-Chain RPC", Group: "Lux Mainnet"},
			{Name: "Zoo RPC", Group: "Zoo Mainnet"},
		},
	}
	if err := config.ValidateSitesConfig(cfg); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	for _, ep := range cfg.Endpoints {
		watchdog.UpdateEndpointStatus(ep, &endpoint.Result{Success: true, Duration: time.Millisecond, Timestamp: now})
	}

	srv := New(cfg)
	getWithHost := func(host, path string) []byte {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, path, http.NoBody)
		req.Host = host
		req.Header.Set("X-Forwarded-Host", host)
		resp, err := srv.Router().Fiber().Test(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s (Host=%s) status=%d", path, host, resp.StatusCode)
		}
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		return body
	}

	// 1. Default Hanzo overview shows Hanzo brand + ALL 3 endpoints (Hanzo + Lux + Zoo)
	hanzoHTML := string(getWithHost("status.hanzo.ai", "/"))
	if !strings.Contains(hanzoHTML, "Hanzo Status") || !strings.Contains(hanzoHTML, "/brands/hanzo/favicon.svg") {
		t.Fatalf("status.hanzo.ai did not render Hanzo brand")
	}
	var hanzoEps []*endpoint.Status
	if err := json.Unmarshal(getWithHost("status.hanzo.ai", "/v1/status/endpoints/statuses"), &hanzoEps); err != nil {
		t.Fatal(err)
	}
	if len(hanzoEps) != 3 {
		t.Fatalf("status.hanzo.ai expected 3 endpoints (full overview), got %d", len(hanzoEps))
	}

	// 2. status.lux.network shows Lux brand, Lux favicon/manifest, and ONLY Lux endpoints
	luxHTML := string(getWithHost("status.lux.network", "/"))
	if !strings.Contains(luxHTML, "Lux Status") || !strings.Contains(luxHTML, "/brands/lux/favicon.svg") {
		t.Fatalf("status.lux.network did not render Lux brand")
	}
	wantLuxIcon, err := static.FileSystem.ReadFile(static.RootPath + "/brands/lux/favicon.svg")
	if err != nil {
		t.Fatal(err)
	}
	if got := getWithHost("status.lux.network", "/favicon.svg"); !bytes.Equal(got, wantLuxIcon) {
		t.Fatalf("status.lux.network /favicon.svg did not match Lux brand asset")
	}
	var luxManifest manifest
	if err := json.Unmarshal(getWithHost("status.lux.network", "/manifest.json"), &luxManifest); err != nil {
		t.Fatal(err)
	}
	if luxManifest.Name != "Lux Status" {
		t.Fatalf("status.lux.network manifest name=%q, want Lux Status", luxManifest.Name)
	}
	var luxEps []*endpoint.Status
	if err := json.Unmarshal(getWithHost("status.lux.network", "/v1/status/endpoints/statuses"), &luxEps); err != nil {
		t.Fatal(err)
	}
	if len(luxEps) != 1 || luxEps[0].Group != "Lux Mainnet" {
		t.Fatalf("status.lux.network expected only Lux Mainnet, got %+v", luxEps)
	}

	// 3. status.zoo.network shows Zoo brand, Zoo manifest, and ONLY Zoo endpoints
	zooHTML := string(getWithHost("status.zoo.network", "/"))
	if !strings.Contains(zooHTML, "Zoo Status") || !strings.Contains(zooHTML, "/brands/zoo/favicon.svg") {
		t.Fatalf("status.zoo.network did not render Zoo brand")
	}
	var zooEps []*endpoint.Status
	if err := json.Unmarshal(getWithHost("status.zoo.network", "/v1/status/endpoints/statuses"), &zooEps); err != nil {
		t.Fatal(err)
	}
	if len(zooEps) != 1 || zooEps[0].Group != "Zoo Mainnet" {
		t.Fatalf("status.zoo.network expected only Zoo Mainnet, got %+v", zooEps)
	}

	// A group removed during reload must disappear even within the cache TTL.
	cfg.Sites[1].Groups = []string{"Zoo Web"}
	srv = New(cfg)
	if err := json.Unmarshal(getWithHost("status.zoo.network", "/v1/status/endpoints/statuses"), &zooEps); err != nil || len(zooEps) != 0 {
		t.Fatalf("old groups visible after reload: %v %+v", err, zooEps)
	}
}
