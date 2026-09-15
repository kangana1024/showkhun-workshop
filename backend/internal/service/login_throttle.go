package service

import (
	"sync"
	"time"
)

// loginThrottle implements a simple per-key (per-account) login throttle: after
// maxAttempts consecutive failures within window the key is locked out for
// lockout. A success clears the counter. State is in-memory, which is sufficient
// for a single-instance workshop deployment; a multi-instance deployment would
// back this with a shared store (e.g. Redis).
type loginThrottle struct {
	mu          sync.Mutex
	attempts    map[string]*attemptRecord
	maxAttempts int
	window      time.Duration
	lockout     time.Duration
	now         func() time.Time
}

type attemptRecord struct {
	count       int
	firstFail   time.Time
	lockedUntil time.Time
}

func newLoginThrottle(maxAttempts int, window, lockout time.Duration) *loginThrottle {
	return &loginThrottle{
		attempts:    make(map[string]*attemptRecord),
		maxAttempts: maxAttempts,
		window:      window,
		lockout:     lockout,
		now:         time.Now,
	}
}

// allowed reports whether a login attempt for key may proceed (i.e. it is not
// currently locked out). A record whose lockout has already expired is cleared
// here so the account starts from a clean slate rather than carrying stale
// counters forward.
func (t *loginThrottle) allowed(key string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	rec := t.attempts[key]
	if rec == nil {
		return true
	}
	now := t.now()
	if rec.lockedUntil.After(now) {
		return false
	}
	if !rec.lockedUntil.IsZero() && !rec.lockedUntil.After(now) {
		// Lockout served and expired: forget the record entirely.
		delete(t.attempts, key)
	}
	return true
}

// recordFailure registers a failed attempt for key, arming a lockout once the
// threshold is reached within the window.
func (t *loginThrottle) recordFailure(key string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := t.now()
	rec := t.attempts[key]
	// Start a fresh window when there is no record, the failure window has elapsed,
	// OR a prior lockout has expired. The lockout-expiry case is important: without
	// it, a record whose window is longer than its lockout would keep accumulating
	// failures past the expired lockout and re-arm (or never clear) the lockout,
	// causing a configuration with window > lockout to lock an account out
	// permanently. Resetting on expiry gives the user a clean slate after serving
	// the lockout.
	if rec == nil || now.Sub(rec.firstFail) > t.window ||
		(!rec.lockedUntil.IsZero() && !rec.lockedUntil.After(now)) {
		t.attempts[key] = &attemptRecord{count: 1, firstFail: now}
		return
	}
	rec.count++
	if rec.count >= t.maxAttempts {
		rec.lockedUntil = now.Add(t.lockout)
	}
}

// recordSuccess clears any failure state for key.
func (t *loginThrottle) recordSuccess(key string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.attempts, key)
}
