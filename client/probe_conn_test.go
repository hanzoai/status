package client_test

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"hanzo.ai/status/client"
	"hanzo.ai/status/config/endpoint"
)

// Accept a real connection without sending a greeting, a handshake or data.
// The monitor must leave before its long timeout, and release the socket.
func TestNonHTTPProbeCancellation(t *testing.T) {
	for _, scheme := range []string{"starttls", "ssh", "ssh-handshake", "tls", "tcp", "ws"} {
		t.Run(scheme, func(t *testing.T) {
			ln, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
			if err != nil {
				t.Fatal(err)
			}
			defer ln.Close()
			cfg := &client.Config{Timeout: time.Minute}
			addr := ln.Addr().String()
			ep := &endpoint.Endpoint{Name: "local", URL: scheme + "://" + addr, Body: "probe", ClientConfig: cfg, Conditions: []endpoint.Condition{"[CONNECTED] == true"}}
			if scheme != "ssh-handshake" {
				if err := ep.ValidateAndSetDefaults(); err != nil {
					t.Fatal(err)
				}
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			done := make(chan bool, 1)
			go func() {
				if scheme == "ssh-handshake" {
					ok, c, _ := client.CanCreateSSHConnectionContext(ctx, addr, "test", "", "", cfg)
					if c != nil {
						_ = c.Close()
					}
					done <- ok
					return
				}
				done <- ep.Probe(ctx, nil).Success
			}()
			_ = ln.SetDeadline(time.Now().Add(2 * time.Second))
			conn, err := ln.Accept()
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			cancel()
			select {
			case ok := <-done:
				if ok {
					t.Fatal("cancelled probe reported success")
				}
			case <-time.After(500 * time.Millisecond):
				t.Fatal("probe did not cancel")
			}
			_ = conn.SetReadDeadline(time.Now().Add(time.Second))
			if _, err := io.Copy(io.Discard, conn); err != nil {
				if ne, ok := err.(net.Error); ok && ne.Timeout() {
					t.Fatal("peer still open")
				}
			}
		})
	}
}

func TestNonHTTPProbeStartTLSBudget(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	done := make(chan error, 1)
	go func() {
		_, _, err := client.CanPerformStartTLS(ln.Addr().String(), &client.Config{Timeout: 100 * time.Millisecond})
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("silent peer reported healthy")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("SMTP greeting exceeded budget")
	}
}

func TestNonHTTPProbeWSAfterUpgrade(t *testing.T) {
	received := make(chan struct{})
	released := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer close(released)
		u := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
		ws, err := u.Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer ws.Close()
		_ = ws.SetReadDeadline(time.Now().Add(3 * time.Second))
		if _, _, err := ws.ReadMessage(); err != nil {
			t.Error(err)
			return
		}
		close(received)
		_, _, _ = ws.ReadMessage()
	}))
	defer srv.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, _, err := client.QueryWebSocketContext(ctx, "ws"+strings.TrimPrefix(srv.URL, "http"), "hello", nil, &client.Config{Timeout: time.Minute})
		done <- err
	}()
	select {
	case <-received:
	case <-time.After(2 * time.Second):
		t.Fatal("missing request")
	}
	cancel()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("unexpected success")
		}
	case <-time.After(time.Second):
		t.Fatal("read stayed blocked")
	}
	select {
	case <-released:
	case <-time.After(time.Second):
		t.Fatal("connection leaked")
	}
}

func TestNonHTTPProbePacketCancellation(t *testing.T) {
	for _, kind := range []string{"udp", "dns"} {
		t.Run(kind, func(t *testing.T) {
			ln, err := net.ListenPacket("udp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer ln.Close()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			done := make(chan bool, 1)
			go func() {
				if kind == "dns" {
					ok, _, _, _ := client.QueryDNSContext(ctx, "A", "example.invalid.", ln.LocalAddr().String())
					done <- ok
				} else {
					ok, _ := client.CanCreateNetworkConnectionContext(ctx, "udp", ln.LocalAddr().String(), "probe", &client.Config{})
					done <- ok
				}
			}()
			_ = ln.SetReadDeadline(time.Now().Add(time.Second))
			if _, _, err := ln.ReadFrom(make([]byte, 512)); err != nil {
				t.Fatal(err)
			}
			cancel()
			select {
			case ok := <-done:
				if ok {
					t.Fatal("unexpected response")
				}
			case <-time.After(500 * time.Millisecond):
				t.Fatal("packet read did not cancel")
			}
		})
	}
}
