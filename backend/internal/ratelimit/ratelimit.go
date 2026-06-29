// Package ratelimit provides a small, dependency-free per-key rate limiter based
// on the token-bucket algorithm. It is used to throttle sensor ingestion on a
// per-device basis so a single misbehaving device cannot overwhelm the platform.
package ratelimit

import (
	"sync"
	"time"
)

// Limiter is a concurrency-safe collection of per-key token buckets. Each key
// (e.g. a device id) gets its own bucket that refills continuously at rate
// tokens per window.
type Limiter struct {
	mu      sync.Mutex
	buckets map[string]*bucket

	// capacity is the burst size: the maximum tokens a bucket can hold.
	capacity float64
	// refillPerSec is how many tokens are added to a bucket each second.
	refillPerSec float64
	// idleTTL is how long an untouched bucket is kept before being reclaimed.
	idleTTL time.Duration

	now func() time.Time // injectable clock for testing
}

type bucket struct {
	tokens   float64
	lastSeen time.Time
}

// New creates a Limiter allowing up to limit requests per window for each key,
// with a burst capacity equal to limit.
func New(limit int, window time.Duration) *Limiter {
	if limit < 1 {
		limit = 1
	}
	if window <= 0 {
		window = time.Minute
	}
	return &Limiter{
		buckets:      make(map[string]*bucket),
		capacity:     float64(limit),
		refillPerSec: float64(limit) / window.Seconds(),
		idleTTL:      10 * window,
		now:          time.Now,
	}
}

// Allow reports whether a request for key may proceed, consuming one token if so.
func (l *Limiter) Allow(key string) bool {
	now := l.now()

	l.mu.Lock()
	defer l.mu.Unlock()

	b, ok := l.buckets[key]
	if !ok {
		// New key starts with a full bucket, minus the token it is consuming.
		l.buckets[key] = &bucket{tokens: l.capacity - 1, lastSeen: now}
		l.maybeCleanup(now)
		return true
	}

	// Refill based on elapsed time, capped at capacity.
	elapsed := now.Sub(b.lastSeen).Seconds()
	b.tokens = min(l.capacity, b.tokens+elapsed*l.refillPerSec)
	b.lastSeen = now

	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// maybeCleanup opportunistically evicts buckets that have been idle longer than
// idleTTL. It is called while the lock is held and only scans when the map has
// grown, keeping amortised cost low.
func (l *Limiter) maybeCleanup(now time.Time) {
	const cleanupThreshold = 1024
	if len(l.buckets) < cleanupThreshold {
		return
	}
	for k, b := range l.buckets {
		if now.Sub(b.lastSeen) > l.idleTTL {
			delete(l.buckets, k)
		}
	}
}
