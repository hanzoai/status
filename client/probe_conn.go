package client

import (
	"context"
	"net"
	"time"
)

func probeTimeout(cfg *Config) time.Duration {
	if cfg != nil && cfg.Timeout >= time.Millisecond {
		return cfg.Timeout
	}
	return defaultTimeout
}

// DialContext only covers establishment. Keep the same budget through the
// greeting, handshake and response, including an SSH session handed off to
// ExecuteSSHCommand. Closing the raw socket interrupts blocked protocol I/O.
type probeConn struct {
	net.Conn
	stop   func() bool
	cancel context.CancelFunc
}

func (c *probeConn) Close() error {
	c.stop()
	c.cancel()
	return c.Conn.Close()
}

func dialProbe(parent context.Context, dialer *net.Dialer, network, address string, timeout time.Duration) (net.Conn, error) {
	ctx, cancel := context.WithTimeout(parent, timeout)
	conn, err := dialer.DialContext(ctx, network, address)
	if err != nil {
		cancel()
		return nil, err
	}
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	return &probeConn{Conn: conn, stop: stop, cancel: cancel}, nil
}
