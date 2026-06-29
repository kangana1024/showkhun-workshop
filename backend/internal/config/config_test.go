package config

import (
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	// Ensure no APP_ overrides leak in from the host environment.
	for _, k := range []string{"APP_ENV", "APP_HOST", "APP_PORT", "APP_LOG_LEVEL", "APP_SHUTDOWN_TIMEOUT"} {
		t.Setenv(k, "")
	}
	// Auth is enabled by default and fails closed without a JWT secret, so supply
	// one to exercise the rest of the defaults.
	t.Setenv("APP_AUTH_JWT_SECRET", "test-secret-at-least-32-bytes-long-xx")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}

	if cfg.Port != 3000 {
		t.Errorf("default port = %d, want 3000", cfg.Port)
	}
	if cfg.Env != "development" {
		t.Errorf("default env = %q, want development", cfg.Env)
	}
	if cfg.ShutdownTimeout != 10*time.Second {
		t.Errorf("default shutdown timeout = %s, want 10s", cfg.ShutdownTimeout)
	}
	if cfg.IsProduction() {
		t.Error("IsProduction() = true for development env")
	}
}

func TestLoadFromEnv(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("APP_PORT", "8080")
	t.Setenv("APP_HOST", "127.0.0.1")
	t.Setenv("APP_AUTH_JWT_SECRET", "test-secret-at-least-32-bytes-long-xx")
	// Production rejects a wildcard CORS origin, so supply an explicit allowlist.
	t.Setenv("APP_CORS_ALLOW_ORIGINS", "https://app.example.com")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}

	if got, want := cfg.Address(), "127.0.0.1:8080"; got != want {
		t.Errorf("Address() = %q, want %q", got, want)
	}
	if !cfg.IsProduction() {
		t.Error("IsProduction() = false for production env")
	}
}

func TestValidateRejectsBadPort(t *testing.T) {
	t.Setenv("APP_PORT", "70000")
	t.Setenv("APP_AUTH_JWT_SECRET", "test-secret-at-least-32-bytes-long-xx")

	if _, err := Load(); err == nil {
		t.Fatal("Load() accepted an out-of-range port, want error")
	}
}

// TestAuthFailsClosedWithoutSecret locks in the security guarantee that, with
// auth enabled (the default), startup is refused unless a sufficiently long JWT
// secret is provided — tokens must never be signed with a predictable key.
func TestAuthFailsClosedWithoutSecret(t *testing.T) {
	t.Setenv("APP_AUTH_JWT_SECRET", "")
	if _, err := Load(); err == nil {
		t.Fatal("Load() accepted an empty JWT secret with auth enabled, want error (fail closed)")
	}

	t.Setenv("APP_AUTH_JWT_SECRET", "too-short")
	if _, err := Load(); err == nil {
		t.Fatal("Load() accepted a short JWT secret, want error")
	}
}

// TestAuthDisabledNeedsNoSecret confirms a deployment can explicitly run without
// auth (e.g. earlier workshop steps) and then no secret is required.
func TestAuthDisabledNeedsNoSecret(t *testing.T) {
	t.Setenv("APP_AUTH_ENABLED", "false")
	t.Setenv("APP_AUTH_JWT_SECRET", "")
	if _, err := Load(); err != nil {
		t.Fatalf("Load() with auth disabled returned error: %v", err)
	}
}

// TestCORSWildcardRejectedInProduction locks in the P2-2 guard: a wildcard CORS
// origin is refused in production but accepted in development.
func TestCORSWildcardRejectedInProduction(t *testing.T) {
	t.Setenv("APP_AUTH_JWT_SECRET", "test-secret-at-least-32-bytes-long-xx")

	t.Run("production wildcard rejected", func(t *testing.T) {
		t.Setenv("APP_ENV", "production")
		t.Setenv("APP_CORS_ALLOW_ORIGINS", "*")
		if _, err := Load(); err == nil {
			t.Fatal("Load() accepted CORS \"*\" in production, want error")
		}
	})

	t.Run("production explicit allowlist accepted", func(t *testing.T) {
		t.Setenv("APP_ENV", "production")
		t.Setenv("APP_CORS_ALLOW_ORIGINS", "https://app.example.com")
		if _, err := Load(); err != nil {
			t.Fatalf("Load() rejected an explicit prod allowlist: %v", err)
		}
	})

	t.Run("development wildcard accepted", func(t *testing.T) {
		t.Setenv("APP_ENV", "development")
		t.Setenv("APP_CORS_ALLOW_ORIGINS", "*")
		if _, err := Load(); err != nil {
			t.Fatalf("Load() rejected CORS \"*\" in development: %v", err)
		}
	})
}
