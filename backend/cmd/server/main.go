// Command server is the entry point for the IoT platform backend API.
//
// It loads configuration from the environment, connects to MongoDB, builds the
// Fiber application, starts serving HTTP traffic and blocks until an interrupt
// signal is received, after which it performs a graceful shutdown that also
// closes the database connection.
package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/kangana1024/showkhun-workshop/backend/internal/config"
	"github.com/kangana1024/showkhun-workshop/backend/internal/database"
	"github.com/kangana1024/showkhun-workshop/backend/internal/handler"
	"github.com/kangana1024/showkhun-workshop/backend/internal/logger"
	mqttx "github.com/kangana1024/showkhun-workshop/backend/internal/mqtt"
	"github.com/kangana1024/showkhun-workshop/backend/internal/notify"
	"github.com/kangana1024/showkhun-workshop/backend/internal/ratelimit"
	repomongo "github.com/kangana1024/showkhun-workshop/backend/internal/repository/mongo"
	"github.com/kangana1024/showkhun-workshop/backend/internal/server"
	"github.com/kangana1024/showkhun-workshop/backend/internal/service"
	"github.com/kangana1024/showkhun-workshop/backend/internal/tsquery"
	"github.com/kangana1024/showkhun-workshop/backend/internal/ws"

	"go.uber.org/zap"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		// The logger is not ready yet, so fall back to the standard error stream.
		panic("failed to load configuration: " + err.Error())
	}

	log, err := logger.New(cfg.LogLevel, cfg.Env)
	if err != nil {
		panic("failed to initialise logger: " + err.Error())
	}
	defer func() {
		// Flushing may fail on some platforms (e.g. stdout on macOS); ignore it.
		_ = log.Sync()
	}()

	// Connect to MongoDB. A failure here is fatal: the API cannot serve requests
	// without its primary datastore.
	mongoCtx, mongoCancel := context.WithTimeout(context.Background(), cfg.Mongo.ConnectTimeout)
	db, err := database.Connect(mongoCtx, cfg.Mongo)
	mongoCancel()
	if err != nil {
		log.Fatal("failed to connect to mongodb", zap.Error(err))
	}
	log.Info("connected to mongodb", zap.String("database", cfg.Mongo.Database))

	// Build the repository layer and create indexes on startup so the schema is
	// ready before traffic arrives.
	deviceRepo := repomongo.NewDeviceRepository(db.Database())
	idxCtx, idxCancel := context.WithTimeout(context.Background(), cfg.Mongo.OperationTimeout)
	if err := deviceRepo.EnsureIndexes(idxCtx); err != nil {
		idxCancel()
		log.Fatal("failed to ensure device indexes", zap.Error(err))
	}
	idxCancel()
	log.Info("device indexes ensured")

	deviceService := service.NewDeviceService(deviceRepo)

	// Alerting repositories: rules and history (the latter with a TTL index).
	alertRuleRepo := repomongo.NewAlertRuleRepository(db.Database())
	alertHistoryRepo := repomongo.NewAlertHistoryRepository(db.Database())
	alertIdxCtx, alertIdxCancel := context.WithTimeout(context.Background(), cfg.Mongo.OperationTimeout)
	if err := alertRuleRepo.EnsureIndexes(alertIdxCtx); err != nil {
		alertIdxCancel()
		log.Fatal("failed to ensure alert rule indexes", zap.Error(err))
	}
	if err := alertHistoryRepo.EnsureIndexes(alertIdxCtx); err != nil {
		alertIdxCancel()
		log.Fatal("failed to ensure alert history indexes", zap.Error(err))
	}
	alertIdxCancel()
	log.Info("alert indexes ensured")

	alertRuleService := service.NewAlertRuleService(alertRuleRepo)

	// InfluxDB client for sensor time-series. Construction performs no network
	// I/O; reachability is reported via the /healthz check.
	influx := database.NewInflux(cfg.Influx)
	log.Info("influxdb client initialised",
		zap.String("url", cfg.Influx.URL),
		zap.String("bucket", cfg.Influx.Bucket),
	)

	// Create/align the storage buckets and their retention on startup. This is
	// best-effort: a missing privilege (e.g. a read-only token) must not stop the
	// API from booting, so a failure is logged and ignored. Disable entirely via
	// APP_INFLUX_ENSURE_BUCKETS=false.
	if cfg.Influx.EnsureBuckets {
		bucketCtx, bucketCancel := context.WithTimeout(context.Background(), cfg.Influx.QueryTimeout)
		if err := influx.EnsureBuckets(bucketCtx, cfg.Influx); err != nil {
			log.Warn("influxdb bucket setup skipped", zap.Error(err))
		} else {
			log.Info("influxdb buckets ensured",
				zap.String("raw_bucket", cfg.Influx.Bucket),
				zap.String("downsample_bucket", cfg.Influx.DownsampleBucket),
			)
		}
		bucketCancel()
	}

	// WebSocket hub fans live sensor data out to subscribed clients. It runs on
	// its own goroutine and is wired into the ingestion service as a broadcaster.
	hub := ws.NewHub(log)
	go hub.Run()

	// Alert engine: evaluates each ingested reading against the configured rules
	// and dispatches notifications. The webhook URL is validated for SSRF safety
	// here; a bad URL aborts startup rather than shipping a dangerous config.
	var alertEngine *service.AlertEngine
	if cfg.Alert.Enabled {
		var notifier notify.Notifier
		if cfg.Alert.WebhookURL != "" {
			wh, err := notify.NewWebhookNotifier(notify.WebhookConfig{
				URL:               cfg.Alert.WebhookURL,
				Timeout:           cfg.Alert.WebhookTimeout,
				AllowPrivateHosts: cfg.Alert.WebhookAllowPrivateHosts,
			})
			if err != nil {
				log.Fatal("invalid alert webhook configuration", zap.Error(err))
			}
			notifier = notify.NewMulti(wh)
			log.Info("alert webhook notifier enabled")
		} else {
			log.Info("alert engine enabled without a webhook notifier (set APP_ALERT_WEBHOOK_URL to enable)")
		}
		alertEngine = service.NewAlertEngine(alertRuleRepo, alertHistoryRepo, notifier, alertLog{log})
	} else {
		log.Info("alert engine disabled by configuration")
	}

	sensorService := service.NewSensorService(deviceRepo, influx, hub, alertEngine, cfg.Influx.Measurement)
	sensorLimiter := ratelimit.New(cfg.Ingest.RateLimit, cfg.Ingest.RateWindow)
	sensorHandler := handler.NewSensorHandler(sensorService, sensorLimiter, cfg.Ingest.MaxBatchSize)

	// Time-series read API: bounded Flux queries over the stored readings.
	readingService := service.NewReadingService(influx, deviceRepo)
	readingHandler := handler.NewReadingHandler(
		readingService,
		tsquery.Bounds{MaxRange: cfg.Influx.MaxQueryRange, MaxPoints: cfg.Influx.MaxQueryPoints},
		cfg.Influx.Bucket,
		cfg.Influx.DownsampleBucket,
		cfg.Influx.Measurement,
	)

	// MQTT: subscribe to device telemetry and feed it through the same ingestion
	// path as the REST API, and publish commands back to devices.
	var mqttClient *mqttx.Client
	if cfg.MQTT.Enabled {
		processor := mqttx.NewTelemetryProcessor(sensorService)
		mqttClient = mqttx.New(cfg.MQTT, log, processor)
		if err := mqttClient.Connect(); err != nil {
			// Auto-reconnect is enabled, so a broker that is briefly down at boot
			// recovers on its own; log and continue rather than crash.
			log.Warn("initial mqtt connect failed; will keep retrying", zap.Error(err))
		}
	} else {
		log.Info("mqtt disabled by configuration")
	}

	deps := server.Dependencies{
		Mongo:          db,
		Influx:         influx,
		DeviceService:  deviceService,
		SensorHandler:  sensorHandler,
		ReadingHandler: readingHandler,
		AlertHandler:   handler.NewAlertHandler(alertRuleService),
		WSHandler:      handler.NewWSHandler(hub, log),
	}
	if mqttClient != nil {
		deps.MQTT = mqttClient
		deps.CommandHandler = handler.NewCommandHandler(deviceService, mqttClient)
	}

	app := server.New(cfg, log, deps)

	// Run the HTTP listener in its own goroutine so the main goroutine can wait
	// for OS signals and orchestrate a graceful shutdown.
	go func() {
		log.Info("starting http server",
			zap.String("addr", cfg.Address()),
			zap.String("env", cfg.Env),
		)
		if err := app.Listen(cfg.Address()); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("http server stopped unexpectedly", zap.Error(err))
		}
	}()

	// Block until we receive a termination signal.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit
	log.Info("shutdown signal received", zap.String("signal", sig.String()))

	ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()

	if err := app.ShutdownWithContext(ctx); err != nil {
		log.Error("graceful shutdown failed", zap.Error(err))
	}

	if mqttClient != nil {
		mqttClient.Disconnect()
	}

	hub.Stop()

	if err := db.Disconnect(ctx); err != nil {
		log.Error("failed to disconnect from mongodb", zap.Error(err))
	}

	influx.Close()

	log.Info("server stopped cleanly")
}

// alertLog adapts a *zap.Logger to the small logging seam the alert engine needs
// (Warn(msg string, fields ...any)), translating alternating key/value pairs into
// zap fields.
type alertLog struct{ log *zap.Logger }

func (a alertLog) Warn(msg string, fields ...any) {
	zf := make([]zap.Field, 0, len(fields)/2)
	for i := 0; i+1 < len(fields); i += 2 {
		key, _ := fields[i].(string)
		zf = append(zf, zap.Any(key, fields[i+1]))
	}
	a.log.Warn(msg, zf...)
}
