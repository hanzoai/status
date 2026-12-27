package config

import (
	"fmt"
	"net"
	"strings"

	"hanzo.ai/status/config/ui"
)

// Site binds one or more HTTP Hostnames to a brand-specific UI configuration and
// optional group allowlist, allowing a single status server to serve multiple
// branded pages (e.g. status.hanzo.ai, status.lux.network, status.zoo.network)
// from one shared prober and store with zero duplicated checks.
type Site struct {
	Hosts  []string   `yaml:"hosts,omitempty"`
	Groups []string   `yaml:"groups,omitempty"`
	UI     *ui.Config `yaml:"ui,omitempty"`
}

// ValidateAndSetDefaults normalizes Hosts and validates the Site UI config.
func (s *Site) ValidateAndSetDefaults(maxResults int) error {
	if len(s.Hosts) == 0 {
		return fmt.Errorf("site must declare at least one host")
	}
	for i, h := range s.Hosts {
		norm := NormalizeHost(h)
		if norm == "" {
			return fmt.Errorf("site contains empty host")
		}
		s.Hosts[i] = norm
	}
	if s.UI == nil {
		s.UI = ui.GetDefaultConfig()
	}
	if err := s.UI.ValidateAndSetDefaults(); err != nil {
		return fmt.Errorf("site %s ui: %w", s.Hosts[0], err)
	}
	s.UI.MaximumNumberOfResults = maxResults
	return nil
}

// AllowsGroup reports whether an endpoint in group is visible on this site.
// An empty Groups allowlist shows every monitored endpoint.
func (s *Site) AllowsGroup(group string) bool {
	if s == nil || len(s.Groups) == 0 {
		return true
	}
	for _, g := range s.Groups {
		if strings.EqualFold(strings.TrimSpace(g), strings.TrimSpace(group)) {
			return true
		}
	}
	return false
}

// Key returns a stable cache namespace key for this site.
func (s *Site) Key() string {
	if s == nil || len(s.Hosts) == 0 {
		return "default"
	}
	return s.Hosts[0]
}

// NormalizeHost strips scheme/port/comma-list noise and lowercases a Host header.
func NormalizeHost(raw string) string {
	if idx := strings.IndexByte(raw, ','); idx >= 0 {
		raw = raw[:idx]
	}
	h := strings.TrimSpace(raw)
	if h == "" {
		return ""
	}
	if hostOnly, _, err := net.SplitHostPort(h); err == nil {
		h = hostOnly
	}
	return strings.ToLower(strings.TrimSuffix(h, "."))
}

// SiteForHost returns the first configured Site matching host, or nil.
func (c *Config) SiteForHost(host string) *Site {
	if c == nil || len(c.Sites) == 0 {
		return nil
	}
	norm := NormalizeHost(host)
	if norm == "" {
		return nil
	}
	for _, site := range c.Sites {
		for _, h := range site.Hosts {
			if NormalizeHost(h) == norm {
				return site
			}
		}
	}
	return nil
}

// UIForHost returns the matched Site UI config or falls back to the root UI.
func (c *Config) UIForHost(host string) *ui.Config {
	if site := c.SiteForHost(host); site != nil && site.UI != nil {
		return site.UI
	}
	return c.UI
}

// ValidateSitesConfig validates every virtual-host Site in config.
func ValidateSitesConfig(config *Config) error {
	if len(config.Sites) == 0 {
		return nil
	}
	maxResults := 20
	if config.Storage != nil && config.Storage.MaximumNumberOfResults > 0 {
		maxResults = config.Storage.MaximumNumberOfResults
	}
	seen := make(map[string]bool)
	for _, site := range config.Sites {
		if site == nil {
			return fmt.Errorf("nil site entry")
		}
		if err := site.ValidateAndSetDefaults(maxResults); err != nil {
			return err
		}
		for _, h := range site.Hosts {
			if seen[h] {
				return fmt.Errorf("duplicate site host %q", h)
			}
			seen[h] = true
		}
	}
	return nil
}
