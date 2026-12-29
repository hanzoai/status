package controller

import (
	"crypto/tls"
	"errors"
	"net"
	"reflect"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/valyala/fasthttp"
	"hanzo.ai/status/api"
	"hanzo.ai/status/config"
	"hanzo.ai/status/metrics"
	"hanzo.ai/status/watchdog"
)

// The store, metrics and watchdog are process-wide.
var running atomic.Bool

// Server owns one listener. Reload and Close are serialized by its caller.
type Server struct {
	listener net.Listener
	http     *fasthttp.Server
	done     chan struct{}
	err      error

	mu      sync.RWMutex
	handler fasthttp.RequestHandler
	cert    *tls.Certificate
	cfg     *config.Config
}

func loadCertificate(cfg *config.Config) (*tls.Certificate, error) {
	if !cfg.Web.HasTLS() {
		return nil, nil
	}
	cert, err := tls.LoadX509KeyPair(cfg.Web.TLS.CertificateFile, cfg.Web.TLS.PrivateKeyFile)
	return &cert, err
}

// Start binds before starting the monitors, so a failed bind cannot start a second prober.
func Start(cfg *config.Config) (*Server, error) {
	if cfg == nil || cfg.Web == nil {
		return nil, errors.New("missing status web configuration")
	}
	cert, err := loadCertificate(cfg)
	if err != nil {
		return nil, err
	}
	ln, err := net.Listen("tcp", net.JoinHostPort(cfg.Web.Address, strconv.Itoa(cfg.Web.Port)))
	if err != nil {
		return nil, err
	}
	if !running.CompareAndSwap(false, true) {
		_ = ln.Close()
		return nil, errors.New("status server is already running")
	}
	app := api.New(cfg).Router().Fiber()
	s := &Server{cfg: cfg, cert: cert, done: make(chan struct{}), handler: app.Handler(), http: app.Server()}
	if cert != nil {
		ln = tls.NewListener(ln, &tls.Config{
			MinVersion: tls.VersionTLS13,
			GetCertificate: func(*tls.ClientHelloInfo) (*tls.Certificate, error) {
				s.mu.RLock()
				defer s.mu.RUnlock()
				return s.cert, nil
			},
		})
	}
	s.listener = ln
	// Unfinished headers can otherwise hold shutdown for the entire body budget.
	s.http.ReadTimeout = 3 * time.Second
	s.http.HeaderReceived = func(*fasthttp.RequestHeader) fasthttp.RequestConfig {
		return fasthttp.RequestConfig{ReadTimeout: 15 * time.Second}
	}
	s.http.WriteTimeout = 15 * time.Second
	s.http.IdleTimeout = 3 * time.Second
	s.http.Handler = func(ctx *fasthttp.RequestCtx) {
		s.mu.RLock()
		defer s.mu.RUnlock()
		s.handler(ctx)
	}
	metrics.InitializePrometheusMetrics(cfg, nil)
	watchdog.Monitor(cfg)
	go func() {
		s.err = s.http.Serve(ln)
		close(s.done)
	}()
	return s, nil
}

func (s *Server) Done() <-chan struct{} { return s.done }

// Reload keeps the socket and store open. No request may outlive the state it reads.
func (s *Server) Reload(next *config.Config, reconcile func(*config.Config)) error {
	old := s.cfg
	if old == nil || next == nil || next.Web == nil || reconcile == nil {
		return errors.New("reload requires an active server, validated config and storage reconciliation")
	}
	if old.Web.Address != next.Web.Address || old.Web.Port != next.Web.Port ||
		old.Web.ReadBufferSize != next.Web.ReadBufferSize || old.Web.HasTLS() != next.Web.HasTLS() ||
		!reflect.DeepEqual(old.Storage, next.Storage) {
		return errors.New("listener and storage changes require a staged replacement")
	}
	cert, err := loadCertificate(next)
	if err != nil {
		return err
	}
	handler := api.New(next).Router().Fiber().Handler()
	watchdog.Shutdown(old)
	s.mu.Lock()
	reconcile(next)
	metrics.InitializePrometheusMetrics(next, nil)
	s.handler, s.cert, s.cfg = handler, cert, next
	s.mu.Unlock()
	watchdog.Monitor(next)
	if old.Tunneling != nil {
		_ = old.Tunneling.Close()
	}
	return nil
}

func (s *Server) Close() error {
	if s.cfg == nil {
		return nil
	}
	watchdog.Shutdown(s.cfg)
	err := s.http.Shutdown()
	// Shutdown can return before Serve registers its listener on immediate cancellation.
	_ = s.listener.Close()
	<-s.done
	metrics.UnregisterPrometheusMetrics()
	if s.cfg.Tunneling != nil {
		_ = s.cfg.Tunneling.Close()
	}
	s.cfg = nil
	running.Store(false)
	return errors.Join(err, s.err)
}
