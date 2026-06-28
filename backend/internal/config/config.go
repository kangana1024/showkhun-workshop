// Package config loads runtime configuration for the backend from environment
// variables (and an optional .env file) using Viper.
package config

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config holds all runtime settings for the application. Values are populated
// from environment variables prefixed with APP_ (see Load).
type Config struct {
	// Env is the deployment environment: "development", "staging" or "production".
	Env string

	// Host and Port define the address the HTTP server binds to.
	Host string
	Port int

	// LogLevel controls zap's minimum log level (debug, info, warn, error).
	LogLevel string

	// CORSAllowOrigins is a comma-separated list of origins allowed by CORS.
	CORSAllowOrigins string

	// ReadTimeout and WriteTimeout bound how long Fiber waits on a single request.
	ReadTimeout  time.Duration
	WriteTimeout time.Duration

	// ShutdownTimeout bounds how long graceful shutdown is allowed to take.
	ShutdownTimeout time.Duration
}

// Load reads configuration from the environment, applying sensible defaults so
// the server can boot with zero configuration during local development.
func Load() (*Config, error) {
	v := viper.New()

	// Bind to environment variables: APP_PORT, APP_HOST, APP_ENV, etc.
	v.SetEnvPrefix("APP")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// Optionally read a .env file from the working directory if present. A
	// missing file is not an error; environment variables still take effect.
	v.SetConfigName(".env")
	v.SetConfigType("env")
	v.AddConfigPath(".")
	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("read config file: %w", err)
		}
	}

	// Defaults.
	v.SetDefault("ENV", "development")
	v.SetDefault("HOST", "0.0.0.0")
	v.SetDefault("PORT", 3000)
	v.SetDefault("LOG_LEVEL", "info")
	v.SetDefault("CORS_ALLOW_ORIGINS", "*")
	v.SetDefault("READ_TIMEOUT", "15s")
	v.SetDefault("WRITE_TIMEOUT", "15s")
	v.SetDefault("SHUTDOWN_TIMEOUT", "10s")

	cfg := &Config{
		Env:              v.GetString("ENV"),
		Host:             v.GetString("HOST"),
		Port:             v.GetInt("PORT"),
		LogLevel:         v.GetString("LOG_LEVEL"),
		CORSAllowOrigins: v.GetString("CORS_ALLOW_ORIGINS"),
		ReadTimeout:      v.GetDuration("READ_TIMEOUT"),
		WriteTimeout:     v.GetDuration("WRITE_TIMEOUT"),
		ShutdownTimeout:  v.GetDuration("SHUTDOWN_TIMEOUT"),
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// Address returns the host:port string Fiber should listen on.
func (c *Config) Address() string {
	return net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
}

// IsProduction reports whether the application is running in production mode.
func (c *Config) IsProduction() bool {
	return strings.EqualFold(c.Env, "production")
}

func (c *Config) validate() error {
	if c.Port < 1 || c.Port > 65535 {
		return fmt.Errorf("invalid port %d: must be between 1 and 65535", c.Port)
	}
	if c.ShutdownTimeout <= 0 {
		return fmt.Errorf("shutdown timeout must be positive, got %s", c.ShutdownTimeout)
	}
	return nil
}
