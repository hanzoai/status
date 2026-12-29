package api

import (
	"time"

	"github.com/TwiN/gocache/v2"
)

const (
	cacheTTL = 10 * time.Second
)

func newStatusCache() *gocache.Cache {
	return gocache.NewCache().WithMaxSize(100).WithEvictionPolicy(gocache.FirstInFirstOut)
}
