package mqtt

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/kangana1024/showkhun-workshop/backend/internal/model"
)

type mockIngester struct {
	last model.SensorReading
	err  error
	hits int
}

func (m *mockIngester) Ingest(_ context.Context, r model.SensorReading) error {
	m.hits++
	m.last = r
	return m.err
}

func TestTelemetryProcessor_HandleTelemetry(t *testing.T) {
	tests := []struct {
		name        string
		deviceID    string
		payload     string
		ingestErr   error
		wantHits    int
		wantErr     bool
		assertField string
	}{
		{
			name:        "valid payload is ingested with device id from topic",
			deviceID:    "sensor-001",
			payload:     `{"fields":{"temperature":25.5},"tags":{"location":"room-a"}}`,
			wantHits:    1,
			assertField: "temperature",
		},
		{
			name:     "valid payload with rfc3339 timestamp",
			deviceID: "sensor-002",
			payload:  `{"fields":{"humidity":60},"timestamp":"2026-03-26T10:30:00Z"}`,
			wantHits: 1,
		},
		{
			name:     "malformed json is rejected before ingest",
			deviceID: "sensor-001",
			payload:  `{"fields":}`,
			wantHits: 0,
			wantErr:  true,
		},
		{
			name:     "empty fields fails validation",
			deviceID: "sensor-001",
			payload:  `{"fields":{}}`,
			wantHits: 0,
			wantErr:  true,
		},
		{
			name:     "bad timestamp rejected",
			deviceID: "sensor-001",
			payload:  `{"fields":{"x":1},"timestamp":"not-a-time"}`,
			wantHits: 0,
			wantErr:  true,
		},
		{
			name:      "ingest error propagates",
			deviceID:  "sensor-001",
			payload:   `{"fields":{"x":1}}`,
			ingestErr: errors.New("influx down"),
			wantHits:  1,
			wantErr:   true,
		},
		{
			name:     "oversized payload rejected",
			deviceID: "sensor-001",
			payload:  `{"fields":{"x":1},"note":"` + strings.Repeat("a", maxTelemetryPayload) + `"}`,
			wantHits: 0,
			wantErr:  true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ing := &mockIngester{err: tc.ingestErr}
			p := NewTelemetryProcessor(ing)
			err := p.HandleTelemetry(context.Background(), tc.deviceID, []byte(tc.payload))

			if tc.wantErr && err == nil {
				t.Fatal("expected error, got nil")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if ing.hits != tc.wantHits {
				t.Fatalf("ingest hits = %d, want %d", ing.hits, tc.wantHits)
			}
			if ing.hits > 0 {
				if ing.last.DeviceID != tc.deviceID {
					t.Errorf("device id = %q, want %q (must come from topic)", ing.last.DeviceID, tc.deviceID)
				}
				if tc.assertField != "" {
					if _, ok := ing.last.Fields[tc.assertField]; !ok {
						t.Errorf("expected field %q in reading", tc.assertField)
					}
				}
			}
		})
	}
}

func TestDeviceIDFromTelemetryTopic(t *testing.T) {
	tests := []struct {
		topic  string
		want   string
		wantOK bool
	}{
		{"devices/sensor-001/telemetry", "sensor-001", true},
		{"devices//telemetry", "", false},
		{"devices/sensor-001/command", "", false},
		{"devices/sensor-001", "", false},
		{"foo/sensor-001/telemetry", "", false},
		{"devices/sensor-001/telemetry/extra", "", false},
	}
	for _, tc := range tests {
		t.Run(tc.topic, func(t *testing.T) {
			got, ok := deviceIDFromTelemetryTopic(tc.topic)
			if got != tc.want || ok != tc.wantOK {
				t.Errorf("deviceIDFromTelemetryTopic(%q) = (%q,%v), want (%q,%v)",
					tc.topic, got, ok, tc.want, tc.wantOK)
			}
		})
	}
}
