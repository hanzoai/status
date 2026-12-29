package watchdog

import (
	"context"
	"sync"
	"time"

	"golang.org/x/sync/semaphore"
	"hanzo.ai/status/config"
)

const (
	// UnlimitedConcurrencyWeight is the semaphore weight used when concurrency is set to 0 (unlimited).
	// This provides a practical upper limit while allowing very high concurrency for large deployments.
	UnlimitedConcurrencyWeight = 10000
)

var (
	// monitoringSemaphore is used to limit the number of endpoints/suites that can be evaluated concurrently.
	// Without this, conditions using response time may become inaccurate.
	monitoringSemaphore *semaphore.Weighted

	ctx        context.Context
	cancelFunc context.CancelFunc
	workers    sync.WaitGroup
)

// Monitor loops over each endpoint and starts a goroutine to monitor each endpoint separately
func Monitor(cfg *config.Config) {
	ctx, cancelFunc = context.WithCancel(context.Background())
	// Initialize semaphore based on concurrency configuration
	if cfg.Concurrency == 0 {
		// Unlimited concurrency - use a very high limit
		monitoringSemaphore = semaphore.NewWeighted(UnlimitedConcurrencyWeight)
	} else {
		// Limited concurrency based on configuration
		monitoringSemaphore = semaphore.NewWeighted(int64(cfg.Concurrency))
	}
	extraLabels := cfg.GetUniqueExtraMetricLabels()
	workers.Go(func() { launch(cfg, extraLabels, ctx) })
}

func launch(cfg *config.Config, extraLabels []string, ctx context.Context) {
	ticker := time.NewTicker(222 * time.Millisecond)
	defer ticker.Stop()
	for _, endpoint := range cfg.Endpoints {
		if endpoint.IsEnabled() {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				workers.Go(func() { monitorEndpoint(endpoint, cfg, extraLabels, ctx) })
			}
		}
	}
	for _, externalEndpoint := range cfg.ExternalEndpoints {
		// Check if the external endpoint is enabled and is using heartbeat
		// If the external endpoint does not use heartbeat, then it does not need to be monitored periodically, because
		// alerting is checked every time an external endpoint is pushed to Gatus, unlike normal endpoints.
		if externalEndpoint.IsEnabled() && externalEndpoint.Heartbeat.Interval > 0 {
			workers.Go(func() { monitorExternalEndpointHeartbeat(externalEndpoint, cfg, extraLabels, ctx) })
		}
	}
	for _, suite := range cfg.Suites {
		if suite.IsEnabled() {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				workers.Go(func() { monitorSuite(suite, cfg, extraLabels, ctx) })
			}
		}
	}
}

// Shutdown stops monitoring all endpoints
func Shutdown(cfg *config.Config) {
	if cancelFunc == nil {
		return
	}
	cancelFunc()
	workers.Wait()
	cancelFunc = nil
	for _, ep := range cfg.Endpoints {
		ep.Close()
	}
	for _, s := range cfg.Suites {
		for _, ep := range s.Endpoints {
			ep.Close()
		}
	}
}
