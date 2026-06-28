package mqtt

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/kangana1024/showkhun-workshop/backend/internal/model"
	"github.com/kangana1024/showkhun-workshop/backend/internal/validate"
)

// maxTelemetryPayload bounds the size of a telemetry payload the backend will
// parse, guarding against memory exhaustion from a malicious or buggy device.
const maxTelemetryPayload = 64 * 1024 // 64 KiB

// Ingester is the subset of the sensor service the telemetry processor needs. It
// is the shared ingestion path also used by the REST API, so MQTT and HTTP
// telemetry are validated and persisted identically.
type Ingester interface {
	Ingest(ctx context.Context, r model.SensorReading) error
}

// TelemetryProcessor decodes MQTT telemetry payloads into sensor readings and
// feeds them to the ingestion service.
type TelemetryProcessor struct {
	ingester Ingester
}

// NewTelemetryProcessor constructs a TelemetryProcessor.
func NewTelemetryProcessor(ingester Ingester) *TelemetryProcessor {
	return &TelemetryProcessor{ingester: ingester}
}

// telemetryPayload is the on-the-wire JSON shape of a telemetry message. The
// device id is authoritatively taken from the topic, not the payload, so a
// device cannot report data on another device's behalf.
type telemetryPayload struct {
	Fields    map[string]float64 `json:"fields"`
	Tags      map[string]string  `json:"tags"`
	Timestamp *string            `json:"timestamp"`
}

// HandleTelemetry implements MessageProcessor. It parses payload, builds a
// validated SensorReading bound to deviceID (from the topic) and ingests it.
func (p *TelemetryProcessor) HandleTelemetry(ctx context.Context, deviceID string, payload []byte) error {
	if len(payload) > maxTelemetryPayload {
		return fmt.Errorf("telemetry payload too large: %d bytes", len(payload))
	}

	var tp telemetryPayload
	if err := json.Unmarshal(payload, &tp); err != nil {
		return fmt.Errorf("decode telemetry: %w", err)
	}

	reading := model.SensorReading{
		DeviceID: deviceID,
		Fields:   tp.Fields,
		Tags:     tp.Tags,
	}
	if tp.Timestamp != nil {
		ts, err := parseTimestamp(*tp.Timestamp)
		if err != nil {
			return fmt.Errorf("parse timestamp: %w", err)
		}
		reading.Timestamp = &ts
	}

	// Same validation the REST handler applies.
	if err := validate.Struct(reading); err != nil {
		return fmt.Errorf("invalid telemetry: %w", err)
	}

	return p.ingester.Ingest(ctx, reading)
}

// parseTimestamp accepts an RFC3339 timestamp string.
func parseTimestamp(s string) (time.Time, error) {
	return time.Parse(time.RFC3339, s)
}
