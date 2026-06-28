package ratelimit

import (
	"testing"
	"time"
)

func TestLimiter_AllowsUpToLimitThenBlocks(t *testing.T) {
	l := New(3, time.Minute)
	now := time.Now()
	l.now = func() time.Time { return now }

	for i := 0; i < 3; i++ {
		if !l.Allow("dev-1") {
			t.Fatalf("request %d should be allowed", i+1)
		}
	}
	if l.Allow("dev-1") {
		t.Fatal("4th request should be blocked")
	}
}

func TestLimiter_KeysAreIndependent(t *testing.T) {
	l := New(1, time.Minute)
	now := time.Now()
	l.now = func() time.Time { return now }

	if !l.Allow("dev-1") {
		t.Fatal("dev-1 first request should be allowed")
	}
	if l.Allow("dev-1") {
		t.Fatal("dev-1 second request should be blocked")
	}
	if !l.Allow("dev-2") {
		t.Fatal("dev-2 has its own bucket and should be allowed")
	}
}

func TestLimiter_RefillsOverTime(t *testing.T) {
	l := New(60, time.Minute) // 1 token per second
	now := time.Now()
	l.now = func() time.Time { return now }

	// Drain the bucket.
	for i := 0; i < 60; i++ {
		if !l.Allow("dev-1") {
			t.Fatalf("request %d should be allowed while draining", i+1)
		}
	}
	if l.Allow("dev-1") {
		t.Fatal("bucket should be empty")
	}

	// Advance 2 seconds -> ~2 tokens refilled.
	now = now.Add(2 * time.Second)
	if !l.Allow("dev-1") {
		t.Fatal("token should have refilled after 1s")
	}
	if !l.Allow("dev-1") {
		t.Fatal("second token should have refilled after 2s")
	}
	if l.Allow("dev-1") {
		t.Fatal("only ~2 tokens should have refilled")
	}
}

func TestLimiter_DefaultsGuardAgainstBadInput(t *testing.T) {
	l := New(0, -1) // invalid -> defaults to limit 1, window 1m
	if !l.Allow("x") {
		t.Fatal("first request should be allowed")
	}
	if l.Allow("x") {
		t.Fatal("second request should be blocked with limit 1")
	}
}
