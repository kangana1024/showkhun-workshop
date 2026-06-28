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

	// Mongo holds the MongoDB connection settings.
	Mongo MongoConfig

	// Influx holds the InfluxDB connection settings.
	Influx InfluxConfig

	// Ingest holds sensor-ingestion tunables (rate limiting, batch limits).
	Ingest IngestConfig

	// MQTT holds the MQTT broker connection settings.
	MQTT MQTTConfig

	// Alert holds the alerting/notification settings.
	Alert AlertConfig
}

// MongoConfig holds the settings used to connect to MongoDB.
type MongoConfig struct {
	// URI is the standard MongoDB connection string. Credentials live here (via
	// the environment) so they never need to appear in source code.
	URI string

	// Database is the logical database the application uses.
	Database string

	// MaxPoolSize and MinPoolSize bound the connection pool per server.
	MaxPoolSize uint64
	MinPoolSize uint64

	// ConnectTimeout bounds the initial connection (and ping) attempt.
	ConnectTimeout time.Duration

	// ServerSelectionTimeout bounds how long the driver waits for a suitable
	// server before failing an operation.
	ServerSelectionTimeout time.Duration

	// OperationTimeout is the default deadline applied to individual queries.
	OperationTimeout time.Duration
}

// InfluxConfig holds the settings used to connect to InfluxDB 2.x.
type InfluxConfig struct {
	// URL is the InfluxDB HTTP endpoint, e.g. http://localhost:8086.
	URL string

	// Token authenticates against InfluxDB. It is sourced from the environment
	// and never hard-coded.
	Token string

	// Org and Bucket name the target organisation and bucket for writes.
	Org    string
	Bucket string

	// Measurement is the measurement name sensor readings are written under.
	Measurement string

	// WriteTimeout bounds the HTTP request issued for a single write.
	WriteTimeout time.Duration

	// QueryTimeout bounds a single Flux read query.
	QueryTimeout time.Duration

	// MaxQueryRange caps how far back a read query may look. A request asking for
	// a wider range is rejected so a single caller cannot trigger an unbounded,
	// expensive Flux scan.
	MaxQueryRange time.Duration

	// MaxQueryPoints caps the number of rows a read query may return, bounding
	// response size and server-side work.
	MaxQueryPoints int

	// EnsureBuckets toggles the startup routine that creates/aligns the storage
	// buckets and their retention. Disable it when the token lacks the privileges
	// to manage buckets (e.g. a read-only deployment).
	EnsureBuckets bool

	// DownsampleBucket is the (optional) bucket downsampled aggregates are stored
	// in; it is created with a longer retention than the raw bucket.
	DownsampleBucket string

	// RawRetention and DownsampleRetention are the retention periods applied to
	// the raw and downsampled buckets respectively when EnsureBuckets is on.
	RawRetention        time.Duration
	DownsampleRetention time.Duration
}

// IngestConfig holds sensor-ingestion tunables.
type IngestConfig struct {
	// RateLimit is the maximum number of ingestion requests a single device may
	// make within RateWindow before receiving HTTP 429.
	RateLimit int

	// RateWindow is the sliding window over which RateLimit is enforced.
	RateWindow time.Duration

	// MaxBatchSize caps how many readings a single batch request may carry.
	MaxBatchSize int
}

// MQTTConfig holds the settings used to connect to the MQTT broker.
type MQTTConfig struct {
	// Enabled toggles the MQTT subsystem. When false the broker is not dialled
	// (useful for tests and REST-only deployments).
	Enabled bool

	// BrokerURL is the broker endpoint, e.g. tcp://localhost:1883.
	BrokerURL string

	// ClientID identifies this backend to the broker.
	ClientID string

	// Username and Password authenticate against the broker. Sourced from env;
	// empty means anonymous (dev only).
	Username string
	Password string

	// QoS is the quality-of-service level used for subscriptions and publishes.
	QoS byte

	// KeepAlive, ConnectTimeout and MaxReconnectInterval tune connection
	// behaviour and the auto-reconnect backoff ceiling.
	KeepAlive            time.Duration
	ConnectTimeout       time.Duration
	MaxReconnectInterval time.Duration

	// PublishTimeout bounds how long a publish waits for broker acknowledgement.
	PublishTimeout time.Duration
}

// AlertConfig holds the alerting and notification settings.
type AlertConfig struct {
	// Enabled toggles the alert engine. When false, readings are not evaluated.
	Enabled bool

	// WebhookURL is the Slack-compatible incoming-webhook endpoint alerts are
	// posted to. It is operator-configured (never request-supplied) and is
	// validated for SSRF safety at startup. Empty disables the webhook notifier.
	WebhookURL string

	// WebhookTimeout bounds a single webhook delivery attempt.
	WebhookTimeout time.Duration

	// WebhookAllowPrivateHosts permits the webhook URL to resolve to private or
	// loopback addresses. Off by default; enable only for trusted internal
	// endpoints during local development.
	WebhookAllowPrivateHosts bool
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

	// MongoDB. The default URI targets the local docker-compose stack; the
	// credentials match infra/.env.example and must be overridden in real
	// deployments via APP_MONGO_URI.
	v.SetDefault("MONGO_URI", "mongodb://root:rootpassword@localhost:27017/?authSource=admin")
	v.SetDefault("MONGO_DATABASE", "iot_workshop")
	v.SetDefault("MONGO_MAX_POOL_SIZE", 100)
	v.SetDefault("MONGO_MIN_POOL_SIZE", 5)
	v.SetDefault("MONGO_CONNECT_TIMEOUT", "10s")
	v.SetDefault("MONGO_SERVER_SELECTION_TIMEOUT", "5s")
	v.SetDefault("MONGO_OPERATION_TIMEOUT", "10s")

	// InfluxDB. Defaults target the local docker-compose stack; the token must be
	// supplied via APP_INFLUX_TOKEN (matches infra/.env.example) in real use.
	v.SetDefault("INFLUX_URL", "http://localhost:8086")
	v.SetDefault("INFLUX_TOKEN", "dev-influx-token-change-me")
	v.SetDefault("INFLUX_ORG", "showkhun")
	v.SetDefault("INFLUX_BUCKET", "iot_workshop")
	v.SetDefault("INFLUX_MEASUREMENT", "sensor_data")
	v.SetDefault("INFLUX_WRITE_TIMEOUT", "5s")
	v.SetDefault("INFLUX_QUERY_TIMEOUT", "15s")
	// Range/retention durations use Go duration syntax (no "d" suffix), so days
	// are expressed in hours: 90d=2160h, 30d=720h, 365d=8760h.
	v.SetDefault("INFLUX_MAX_QUERY_RANGE", "2160h")
	v.SetDefault("INFLUX_MAX_QUERY_POINTS", 10000)
	v.SetDefault("INFLUX_ENSURE_BUCKETS", true)
	v.SetDefault("INFLUX_DOWNSAMPLE_BUCKET", "iot_workshop_downsampled")
	v.SetDefault("INFLUX_RAW_RETENTION", "720h")
	v.SetDefault("INFLUX_DOWNSAMPLE_RETENTION", "8760h")

	// Ingestion tunables.
	v.SetDefault("INGEST_RATE_LIMIT", 120)
	v.SetDefault("INGEST_RATE_WINDOW", "1m")
	v.SetDefault("INGEST_MAX_BATCH_SIZE", 500)

	// MQTT. Defaults target the local Mosquitto from docker-compose (anonymous,
	// dev only). Supply credentials via APP_MQTT_USERNAME/PASSWORD in real use.
	v.SetDefault("MQTT_ENABLED", true)
	v.SetDefault("MQTT_BROKER_URL", "tcp://localhost:1883")
	v.SetDefault("MQTT_CLIENT_ID", "showkhun-backend")
	v.SetDefault("MQTT_USERNAME", "")
	v.SetDefault("MQTT_PASSWORD", "")
	v.SetDefault("MQTT_QOS", 1)
	v.SetDefault("MQTT_KEEP_ALIVE", "30s")
	v.SetDefault("MQTT_CONNECT_TIMEOUT", "10s")
	v.SetDefault("MQTT_MAX_RECONNECT_INTERVAL", "2m")
	v.SetDefault("MQTT_PUBLISH_TIMEOUT", "5s")

	// Alerting. The webhook URL is empty by default (no notifier); supply a
	// Slack-compatible incoming webhook via APP_ALERT_WEBHOOK_URL to enable it.
	v.SetDefault("ALERT_ENABLED", true)
	v.SetDefault("ALERT_WEBHOOK_URL", "")
	v.SetDefault("ALERT_WEBHOOK_TIMEOUT", "5s")
	v.SetDefault("ALERT_WEBHOOK_ALLOW_PRIVATE_HOSTS", false)

	cfg := &Config{
		Env:              v.GetString("ENV"),
		Host:             v.GetString("HOST"),
		Port:             v.GetInt("PORT"),
		LogLevel:         v.GetString("LOG_LEVEL"),
		CORSAllowOrigins: v.GetString("CORS_ALLOW_ORIGINS"),
		ReadTimeout:      v.GetDuration("READ_TIMEOUT"),
		WriteTimeout:     v.GetDuration("WRITE_TIMEOUT"),
		ShutdownTimeout:  v.GetDuration("SHUTDOWN_TIMEOUT"),
		Mongo: MongoConfig{
			URI:                    v.GetString("MONGO_URI"),
			Database:               v.GetString("MONGO_DATABASE"),
			MaxPoolSize:            v.GetUint64("MONGO_MAX_POOL_SIZE"),
			MinPoolSize:            v.GetUint64("MONGO_MIN_POOL_SIZE"),
			ConnectTimeout:         v.GetDuration("MONGO_CONNECT_TIMEOUT"),
			ServerSelectionTimeout: v.GetDuration("MONGO_SERVER_SELECTION_TIMEOUT"),
			OperationTimeout:       v.GetDuration("MONGO_OPERATION_TIMEOUT"),
		},
		Influx: InfluxConfig{
			URL:                 v.GetString("INFLUX_URL"),
			Token:               v.GetString("INFLUX_TOKEN"),
			Org:                 v.GetString("INFLUX_ORG"),
			Bucket:              v.GetString("INFLUX_BUCKET"),
			Measurement:         v.GetString("INFLUX_MEASUREMENT"),
			WriteTimeout:        v.GetDuration("INFLUX_WRITE_TIMEOUT"),
			QueryTimeout:        v.GetDuration("INFLUX_QUERY_TIMEOUT"),
			MaxQueryRange:       v.GetDuration("INFLUX_MAX_QUERY_RANGE"),
			MaxQueryPoints:      v.GetInt("INFLUX_MAX_QUERY_POINTS"),
			EnsureBuckets:       v.GetBool("INFLUX_ENSURE_BUCKETS"),
			DownsampleBucket:    v.GetString("INFLUX_DOWNSAMPLE_BUCKET"),
			RawRetention:        v.GetDuration("INFLUX_RAW_RETENTION"),
			DownsampleRetention: v.GetDuration("INFLUX_DOWNSAMPLE_RETENTION"),
		},
		Ingest: IngestConfig{
			RateLimit:    v.GetInt("INGEST_RATE_LIMIT"),
			RateWindow:   v.GetDuration("INGEST_RATE_WINDOW"),
			MaxBatchSize: v.GetInt("INGEST_MAX_BATCH_SIZE"),
		},
		MQTT: MQTTConfig{
			Enabled:              v.GetBool("MQTT_ENABLED"),
			BrokerURL:            v.GetString("MQTT_BROKER_URL"),
			ClientID:             v.GetString("MQTT_CLIENT_ID"),
			Username:             v.GetString("MQTT_USERNAME"),
			Password:             v.GetString("MQTT_PASSWORD"),
			QoS:                  byte(v.GetInt("MQTT_QOS")),
			KeepAlive:            v.GetDuration("MQTT_KEEP_ALIVE"),
			ConnectTimeout:       v.GetDuration("MQTT_CONNECT_TIMEOUT"),
			MaxReconnectInterval: v.GetDuration("MQTT_MAX_RECONNECT_INTERVAL"),
			PublishTimeout:       v.GetDuration("MQTT_PUBLISH_TIMEOUT"),
		},
		Alert: AlertConfig{
			Enabled:                  v.GetBool("ALERT_ENABLED"),
			WebhookURL:               v.GetString("ALERT_WEBHOOK_URL"),
			WebhookTimeout:           v.GetDuration("ALERT_WEBHOOK_TIMEOUT"),
			WebhookAllowPrivateHosts: v.GetBool("ALERT_WEBHOOK_ALLOW_PRIVATE_HOSTS"),
		},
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
	if strings.TrimSpace(c.Mongo.URI) == "" {
		return fmt.Errorf("mongo URI must not be empty")
	}
	if strings.TrimSpace(c.Mongo.Database) == "" {
		return fmt.Errorf("mongo database must not be empty")
	}
	if c.Mongo.MaxPoolSize > 0 && c.Mongo.MinPoolSize > c.Mongo.MaxPoolSize {
		return fmt.Errorf("mongo min pool size %d must not exceed max pool size %d",
			c.Mongo.MinPoolSize, c.Mongo.MaxPoolSize)
	}
	if strings.TrimSpace(c.Influx.URL) == "" {
		return fmt.Errorf("influx URL must not be empty")
	}
	if strings.TrimSpace(c.Influx.Bucket) == "" {
		return fmt.Errorf("influx bucket must not be empty")
	}
	if c.Influx.QueryTimeout <= 0 {
		return fmt.Errorf("influx query timeout must be positive, got %s", c.Influx.QueryTimeout)
	}
	if c.Influx.MaxQueryRange <= 0 {
		return fmt.Errorf("influx max query range must be positive, got %s", c.Influx.MaxQueryRange)
	}
	if c.Influx.MaxQueryPoints < 1 {
		return fmt.Errorf("influx max query points must be positive, got %d", c.Influx.MaxQueryPoints)
	}
	if c.Ingest.RateLimit < 1 {
		return fmt.Errorf("ingest rate limit must be positive, got %d", c.Ingest.RateLimit)
	}
	if c.Ingest.RateWindow <= 0 {
		return fmt.Errorf("ingest rate window must be positive, got %s", c.Ingest.RateWindow)
	}
	if c.Ingest.MaxBatchSize < 1 {
		return fmt.Errorf("ingest max batch size must be positive, got %d", c.Ingest.MaxBatchSize)
	}
	if c.MQTT.Enabled {
		if strings.TrimSpace(c.MQTT.BrokerURL) == "" {
			return fmt.Errorf("mqtt broker URL must not be empty when MQTT is enabled")
		}
		if c.MQTT.QoS > 2 {
			return fmt.Errorf("mqtt QoS must be 0, 1 or 2, got %d", c.MQTT.QoS)
		}
	}
	return nil
}
