package watchdog

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"hanzo.ai/status/config"
	"hanzo.ai/status/config/endpoint"
)

func TestShutdownJoinsHTTPMonitor(t *testing.T) {
	started := make(chan struct{})
	stopped := make(chan struct{})
	target := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		close(started)
		<-r.Context().Done()
		close(stopped)
	}))
	defer target.Close()
	defer target.CloseClientConnections()
	ep := &endpoint.Endpoint{Name: "probe", URL: target.URL, Interval: time.Minute, Conditions: []endpoint.Condition{"[STATUS] == 200"}}
	if err := ep.ValidateAndSetDefaults(); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Endpoints: []*endpoint.Endpoint{ep}}
	Monitor(cfg)
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		Shutdown(cfg)
		t.Fatal("probe never started")
	}
	done := make(chan struct{})
	go func() {
		Shutdown(cfg)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("shutdown waited for the probe timeout")
	}
	select {
	case <-stopped:
	case <-time.After(time.Second):
		t.Fatal("upstream did not receive cancellation")
	}
	Monitor(cfg)
	Shutdown(cfg)
}
