package controller

import (
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"hanzo.ai/status/config"
	"hanzo.ai/status/config/ui"
	"hanzo.ai/status/config/web"
	"hanzo.ai/status/storage"
)

func localConfig(title string) *config.Config {
	return &config.Config{
		Web:     &web.Config{Address: "127.0.0.1"},
		UI:      &ui.Config{Title: title},
		Storage: &storage.Config{Type: storage.TypeMemory},
	}
}

func TestHotReload(t *testing.T) {
	s, err := Start(localConfig("Before"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	}()
	client := &http.Client{Timeout: 2 * time.Second}
	addr := s.listener.Addr().String()
	base := "http://" + addr
	request := func(path, want string) {
		t.Helper()
		response, err := client.Get(base + path)
		if err != nil {
			t.Error(err)
			return
		}
		defer response.Body.Close()
		body, err := io.ReadAll(response.Body)
		if err != nil || response.StatusCode != 200 || !strings.Contains(string(body), want) {
			t.Errorf("GET %s status %d, expected %q, err %v", path, response.StatusCode, want, err)
		}
	}
	request("/", "Before")
	if _, err := Start(localConfig("Duplicate")); err == nil {
		t.Fatal("another listener took over the global watchdog")
	}
	reconciled := 0
	reconcile := func(*config.Config) { reconciled++ }
	wrong := localConfig("Invalid")
	wrong.Storage.Type = storage.TypePostgres
	if err := s.Reload(wrong, reconcile); err == nil || reconciled != 0 {
		t.Fatal("incompatible store activated")
	}
	conflict := localConfig("Conflict")
	conflict.Web.Port = s.listener.Addr().(*net.TCPAddr).Port
	if _, err := Start(conflict); err == nil {
		t.Fatal("second listener unexpectedly bound")
	}
	request("/", "Before")
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 25 {
				request("/health", "UP")
			}
		})
	}
	for range 10 {
		if err := s.Reload(localConfig("After"), reconcile); err != nil {
			t.Error(err)
			break
		}
	}
	wg.Wait()
	request("/", "After")
	if reconciled != 10 || s.listener.Addr().String() != addr {
		t.Fatalf("unexpected handoff, reconciles %d address %s", reconciled, s.listener.Addr())
	}
}

func TestImmediateClose(t *testing.T) {
	s, err := Start(localConfig("close"))
	if err != nil {
		t.Fatal(err)
	}
	addr := s.listener.Addr().String()
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	ln.Close()
}
