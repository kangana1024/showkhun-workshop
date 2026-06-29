// Package database manages the application's MongoDB connection.
//
// It owns a single *mongo.Client (which itself maintains a connection pool) and
// exposes helpers to obtain the working database and to verify reachability for
// health checks.
package database

import (
	"context"
	"fmt"
	"time"

	"github.com/kangana1024/showkhun-workshop/backend/internal/config"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

// Mongo wraps a connected MongoDB client and the working database handle.
type Mongo struct {
	client   *mongo.Client
	database *mongo.Database
	// opTimeout is the default per-operation deadline used for health pings and
	// other internal operations that do not receive a caller deadline.
	opTimeout time.Duration
}

// Connect dials MongoDB using the supplied configuration, configures connection
// pooling and verifies the connection with a ping before returning. The caller
// is responsible for calling Disconnect during shutdown.
func Connect(ctx context.Context, cfg config.MongoConfig) (*Mongo, error) {
	opts := options.Client().
		ApplyURI(cfg.URI).
		SetMaxPoolSize(cfg.MaxPoolSize).
		SetMinPoolSize(cfg.MinPoolSize).
		SetConnectTimeout(cfg.ConnectTimeout).
		SetServerSelectionTimeout(cfg.ServerSelectionTimeout).
		// Apply a default deadline to every operation that does not carry its own
		// context deadline, so a stalled server cannot hang requests forever.
		SetTimeout(cfg.OperationTimeout)

	client, err := mongo.Connect(opts)
	if err != nil {
		return nil, fmt.Errorf("connect mongo: %w", err)
	}

	m := &Mongo{
		client:    client,
		database:  client.Database(cfg.Database),
		opTimeout: cfg.OperationTimeout,
	}

	// Verify the connection is actually usable before handing it back.
	pingCtx, cancel := context.WithTimeout(ctx, cfg.ConnectTimeout)
	defer cancel()
	if err := client.Ping(pingCtx, readpref.Primary()); err != nil {
		// Best-effort cleanup so we do not leak the client on a failed boot.
		_ = client.Disconnect(context.Background())
		return nil, fmt.Errorf("ping mongo: %w", err)
	}

	return m, nil
}

// Database returns the working *mongo.Database handle.
func (m *Mongo) Database() *mongo.Database {
	return m.database
}

// Client returns the underlying *mongo.Client.
func (m *Mongo) Client() *mongo.Client {
	return m.client
}

// Ping checks that MongoDB is reachable. It is safe to call from a health
// handler. The provided context bounds the overall call; an internal timeout is
// applied as a backstop when the context has no deadline.
func (m *Mongo) Ping(ctx context.Context) error {
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, m.opTimeout)
		defer cancel()
	}
	if err := m.client.Ping(ctx, readpref.Primary()); err != nil {
		return fmt.Errorf("ping mongo: %w", err)
	}
	return nil
}

// Disconnect closes all pooled connections. It should be called once during
// graceful shutdown.
func (m *Mongo) Disconnect(ctx context.Context) error {
	if err := m.client.Disconnect(ctx); err != nil {
		return fmt.Errorf("disconnect mongo: %w", err)
	}
	return nil
}
