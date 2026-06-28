package database

import (
	"context"
	"fmt"
	"time"

	"github.com/kangana1024/showkhun-workshop/backend/internal/config"

	influxdb2 "github.com/influxdata/influxdb-client-go/v2"
	"github.com/influxdata/influxdb-client-go/v2/api"
	"github.com/influxdata/influxdb-client-go/v2/api/write"
)

// Influx wraps the InfluxDB client and a blocking write API bound to the
// configured org/bucket. WriteAPIBlocking is used (rather than the buffered,
// fire-and-forget WriteAPI) so write failures surface synchronously to the
// caller and can be reported in the HTTP response.
type Influx struct {
	client       influxdb2.Client
	writeAPI     api.WriteAPIBlocking
	timeout      time.Duration
	queryTimeout time.Duration
	org          string
}

// NewInflux constructs an Influx wrapper. It does not perform any network I/O;
// reachability is verified separately via Ping (used by the health check).
func NewInflux(cfg config.InfluxConfig) *Influx {
	opts := influxdb2.DefaultOptions().
		// Bound each write's HTTP request. The option is expressed in seconds.
		SetHTTPRequestTimeout(uint(cfg.WriteTimeout / time.Second)).
		SetApplicationName("showkhun-iot-platform")

	client := influxdb2.NewClientWithOptions(cfg.URL, cfg.Token, opts)
	return &Influx{
		client:       client,
		writeAPI:     client.WriteAPIBlocking(cfg.Org, cfg.Bucket),
		timeout:      cfg.WriteTimeout,
		queryTimeout: cfg.QueryTimeout,
		org:          cfg.Org,
	}
}

// Org returns the organisation the client is bound to.
func (i *Influx) Org() string { return i.org }

// WritePoints writes the given points synchronously.
func (i *Influx) WritePoints(ctx context.Context, points ...*write.Point) error {
	if len(points) == 0 {
		return nil
	}
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, i.timeout)
		defer cancel()
	}
	if err := i.writeAPI.WritePoint(ctx, points...); err != nil {
		return fmt.Errorf("write influx points: %w", err)
	}
	return nil
}

// Ping checks that InfluxDB is reachable. It satisfies health.Checker.
func (i *Influx) Ping(ctx context.Context) error {
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, i.timeout)
		defer cancel()
	}
	ok, err := i.client.Ping(ctx)
	if err != nil {
		return fmt.Errorf("ping influx: %w", err)
	}
	if !ok {
		return fmt.Errorf("ping influx: server reported not ready")
	}
	return nil
}

// Close releases the underlying HTTP client.
func (i *Influx) Close() {
	i.client.Close()
}
