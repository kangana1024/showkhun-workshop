// Command server is the entry point for the IoT platform backend API.
//
// It loads configuration from the environment, builds the Fiber application,
// starts serving HTTP traffic and blocks until an interrupt signal is received,
// after which it performs a graceful shutdown.
package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/kangana1024/showkhun-workshop/backend/internal/config"
	"github.com/kangana1024/showkhun-workshop/backend/internal/logger"
	"github.com/kangana1024/showkhun-workshop/backend/internal/server"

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

	app := server.New(cfg, log)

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
		os.Exit(1)
	}

	log.Info("server stopped cleanly")
}
