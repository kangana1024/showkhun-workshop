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

// Broadcaster fans a successfully-ingested reading out to live subscribers. It
// is the seam to the WebSocket hub; it is optional (may be nil) so the service
// works fine without WebSocket wiring.
type Broadcaster interface {
	Broadcast(msgType, room string, payload any)
}

// AlertEvaluator evaluates a persisted reading against the alerting rules. It is
// the seam to the alert engine; optional (may be nil). It must not block the
// ingestion path or return errors — alerting is a best-effort side channel.
type AlertEvaluator interface {
	Evaluate(ctx context.Context, deviceID string, fields map[string]float64, now time.Time)
}

// LiveReading is the payload broadcast to WebSocket subscribers after a reading
// is persisted. It is a transport-friendly projection of the stored data.
type LiveReading struct {
	DeviceID  string             `json:"device_id"`
	GroupID   string             `json:"group_id,omitempty"`
	Fields    map[string]float64 `json:"fields"`
	Tags      map[string]string  `json:"tags,omitempty"`
	Timestamp time.Time          `json:"timestamp"`
}

// deviceLookup is the read-only slice of the device repository the ingestion
// service uses to validate incoming readings against the registry.
type deviceLookup interface {
	GetByDeviceID(ctx context.Context, deviceID string) (*model.Device, error)
}

// SensorService validates sensor readings and writes them to the time-series
// store. It enriches every point with registry-derived tags (type, group) so
// downstream queries can filter without joining back to MongoDB, and fans each
// persisted reading out to live WebSocket subscribers.
type SensorService struct {
	devices     deviceLookup
	writer      PointWriter
	broadcaster Broadcaster
	alerts      AlertEvaluator
	measurement string
}

// NewSensorService constructs a SensorService. broadcaster and alerts may be nil.
func NewSensorService(devices deviceLookup, writer PointWriter, broadcaster Broadcaster, alerts AlertEvaluator, measurement string) *SensorService {
	if measurement == "" {
		measurement = "sensor_data"
	}
	return &SensorService{devices: devices, writer: writer, broadcaster: broadcaster, alerts: alerts, measurement: measurement}
}

// prepared holds an Influx point together with the live projection used to fan
// the reading out after a successful write.
type prepared struct {
	point *write.Point
	live  LiveReading
}

// Ingest validates a single reading and writes it. It returns ErrNotFound if the
// device is unknown and ErrDeviceDisabled if it is disabled.
func (s *SensorService) Ingest(ctx context.Context, r model.SensorReading) error {
	p, err := s.prepare(ctx, r)
	if err != nil {
		return err
	}
	if err := s.writer.WritePoints(ctx, p.point); err != nil {
		return err
	}
	s.fanOut(p.live)
	s.evaluateAlerts(ctx, p.live)
	return nil
}

// IngestBatch validates and writes many readings in a single Influx write. All
// readings are validated against the registry before any point is written, so a
// batch referencing an unknown or disabled device is rejected atomically.
func (s *SensorService) IngestBatch(ctx context.Context, readings []model.SensorReading) (int, error) {
	prepped := make([]prepared, 0, len(readings))
	points := make([]*write.Point, 0, len(readings))
	for i := range readings {
		p, err := s.prepare(ctx, readings[i])
		if err != nil {
			return 0, fmt.Errorf("reading %d (%s): %w", i, readings[i].DeviceID, err)
		}
		prepped = append(prepped, p)
		points = append(points, p.point)
	}
	if err := s.writer.WritePoints(ctx, points...); err != nil {
		return 0, err
	}
	for _, p := range prepped {
		s.fanOut(p.live)
		s.evaluateAlerts(ctx, p.live)
	}
	return len(points), nil
}

// evaluateAlerts runs the alert engine over a persisted reading. It is a no-op
// when no evaluator is wired. Alerting must never affect the ingestion result,
// so the evaluator itself swallows and logs its errors.
func (s *SensorService) evaluateAlerts(ctx context.Context, live LiveReading) {
	if s.alerts == nil {
		return
	}
	s.alerts.Evaluate(ctx, live.DeviceID, live.Fields, live.Timestamp)
}

// fanOut broadcasts a persisted reading to the device room (and group room, if
// the device belongs to a group). It is a no-op when no broadcaster is wired.
func (s *SensorService) fanOut(live LiveReading) {
	if s.broadcaster == nil {
		return
	}
	s.broadcaster.Broadcast("sensor_data", "device:"+live.DeviceID, live)
	if live.GroupID != "" {
		s.broadcaster.Broadcast("sensor_data", "group:"+live.GroupID, live)
	}
}

// prepare validates a reading against the registry and converts it into an
// InfluxDB point (enriched with registry tags) plus a live projection.
func (s *SensorService) prepare(ctx context.Context, r model.SensorReading) (prepared, error) {
	dev, err := s.devices.GetByDeviceID(ctx, r.DeviceID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return prepared{}, ErrNotFound
		}
		return prepared{}, err
	}
	if !dev.Enabled {
		return prepared{}, ErrDeviceDisabled
	}

	ts := time.Now().UTC()
	if r.Timestamp != nil {
		ts = r.Timestamp.UTC()
	}

	pt := write.NewPointWithMeasurement(s.measurement)
	// Registry-derived, low-cardinality tags.
	pt.AddTag("device_id", dev.DeviceID)
	pt.AddTag("device_type", string(dev.Type))
	groupID := ""
	if dev.GroupID != nil {
		groupID = dev.GroupID.Hex()
		pt.AddTag("group_id", groupID)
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

	return prepared{
		point: pt,
		live: LiveReading{
			DeviceID:  dev.DeviceID,
			GroupID:   groupID,
			Fields:    r.Fields,
			Tags:      r.Tags,
			Timestamp: ts,
		},
	}, nil
}
