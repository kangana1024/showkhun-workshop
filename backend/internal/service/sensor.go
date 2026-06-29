package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/kangana1024/showkhun-workshop/backend/internal/model"
	"github.com/kangana1024/showkhun-workshop/backend/internal/repository"

	"github.com/influxdata/influxdb-client-go/v2/api/write"
)

// ErrDeviceDisabled indicates a reading was rejected because the target device
// is registered but disabled.
var ErrDeviceDisabled = errors.New("service: device is disabled")

// PointWriter is the subset of the InfluxDB wrapper the ingestion service needs.
// Defining it here keeps the service free of a hard dependency on the database
// package and makes it trivially mockable.
type PointWriter interface {
	WritePoints(ctx context.Context, points ...*write.Point) error
}

// deviceLookup is the read-only slice of the device repository the ingestion
// service uses to validate incoming readings against the registry.
type deviceLookup interface {
	GetByDeviceID(ctx context.Context, deviceID string) (*model.Device, error)
}

// SensorService validates sensor readings and writes them to the time-series
// store. It enriches every point with registry-derived tags (type, group) so
// downstream queries can filter without joining back to MongoDB.
type SensorService struct {
	devices     deviceLookup
	writer      PointWriter
	measurement string
}

// NewSensorService constructs a SensorService.
func NewSensorService(devices deviceLookup, writer PointWriter, measurement string) *SensorService {
	if measurement == "" {
		measurement = "sensor_data"
	}
	return &SensorService{devices: devices, writer: writer, measurement: measurement}
}

// Ingest validates a single reading and writes it. It returns ErrNotFound if the
// device is unknown and ErrDeviceDisabled if it is disabled.
func (s *SensorService) Ingest(ctx context.Context, r model.SensorReading) error {
	pt, err := s.buildPoint(ctx, r)
	if err != nil {
		return err
	}
	return s.writer.WritePoints(ctx, pt)
}

// IngestBatch validates and writes many readings in a single Influx write. All
// readings are validated against the registry before any point is written, so a
// batch referencing an unknown or disabled device is rejected atomically.
func (s *SensorService) IngestBatch(ctx context.Context, readings []model.SensorReading) (int, error) {
	points := make([]*write.Point, 0, len(readings))
	for i := range readings {
		pt, err := s.buildPoint(ctx, readings[i])
		if err != nil {
			return 0, fmt.Errorf("reading %d (%s): %w", i, readings[i].DeviceID, err)
		}
		points = append(points, pt)
	}
	if err := s.writer.WritePoints(ctx, points...); err != nil {
		return 0, err
	}
	return len(points), nil
}

// buildPoint validates a reading against the registry and converts it into an
// InfluxDB point enriched with registry tags.
func (s *SensorService) buildPoint(ctx context.Context, r model.SensorReading) (*write.Point, error) {
	dev, err := s.devices.GetByDeviceID(ctx, r.DeviceID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if !dev.Enabled {
		return nil, ErrDeviceDisabled
	}

	ts := time.Now().UTC()
	if r.Timestamp != nil {
		ts = r.Timestamp.UTC()
	}

	pt := write.NewPointWithMeasurement(s.measurement)
	// Registry-derived, low-cardinality tags.
	pt.AddTag("device_id", dev.DeviceID)
	pt.AddTag("device_type", string(dev.Type))
	if dev.GroupID != nil {
		pt.AddTag("group_id", dev.GroupID.Hex())
	}
	// Caller-supplied tags (already validated for size/shape).
	for k, v := range r.Tags {
		pt.AddTag(k, v)
	}
	// Numeric fields.
	for k, v := range r.Fields {
		pt.AddField(k, v)
	}
	pt.SetTime(ts)
	return pt, nil
}
