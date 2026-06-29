package service

import (
	"testing"
	"time"
)

// newClockedThrottle builds a throttle with an injectable clock for deterministic
// time-based assertions.
func newClockedThrottle(maxAttempts int, window, lockout time.Duration, now func() time.Time) *loginThrottle {
	t := newLoginThrottle(maxAttempts, window, lockout)
	t.now = now
	return t
}

func TestLoginThrottle_LocksAfterMaxAttempts(t *testing.T) {
	base := time.Now()
	clock := base
	th := newClockedThrottle(3, time.Minute, time.Minute, func() time.Time { return clock })

	for i := 0; i < 3; i++ {
		if !th.allowed("k") {
			t.Fatalf("attempt %d should be allowed before lockout", i+1)
		}
		th.recordFailure("k")
	}
	if th.allowed("k") {
		t.Fatal("key should be locked out after reaching max attempts")
	}
}

// TestLoginThrottle_ResetsAfterLockoutExpiry is the regression test for P2-1: a
// configuration with window > lockout must NOT lock the account out permanently.
// After the lockout expires the record is cleared, so a fresh burst is needed to
// re-arm the lockout rather than a single further failure re-locking immediately.
func TestLoginThrottle_ResetsAfterLockoutExpiry(t *testing.T) {
	clock := time.Now()
	now := func() time.Time { return clock }
	// window (10m) deliberately LONGER than lockout (1m) — the buggy case.
	th := newClockedThrottle(3, 10*time.Minute, time.Minute, now)

	// Trip the lockout.
	for i := 0; i < 3; i++ {
		th.recordFailure("k")
	}
	if th.allowed("k") {
		t.Fatal("expected lockout to be active immediately after 3 failures")
	}

	// Advance past the lockout but still well within the (longer) failure window.
	clock = clock.Add(90 * time.Second)

	if !th.allowed("k") {
		t.Fatal("expected the account to be allowed once the lockout expired")
	}

	// The record must have been reset: a SINGLE further failure must not re-lock
	// (which is exactly what the old accumulate-forever bug did when window>lockout).
	th.recordFailure("k")
	if !th.allowed("k") {
		t.Fatal("a single post-expiry failure re-locked the account: record was not reset")
	}

	// Two more failures (total 3 in the fresh window) re-arm the lockout normally.
	th.recordFailure("k")
	th.recordFailure("k")
	if th.allowed("k") {
		t.Fatal("expected lockout to re-arm after a fresh burst of 3 failures")
	}
}

func TestLoginThrottle_SuccessClearsState(t *testing.T) {
	clock := time.Now()
	th := newClockedThrottle(3, time.Minute, time.Minute, func() time.Time { return clock })

	th.recordFailure("k")
	th.recordFailure("k")
	th.recordSuccess("k")
	// After a success the counter is gone: it now takes a full fresh burst to lock.
	for i := 0; i < 2; i++ {
		th.recordFailure("k")
	}
	if !th.allowed("k") {
		t.Fatal("two failures after a success must not lock (counter was cleared)")
	}
}
