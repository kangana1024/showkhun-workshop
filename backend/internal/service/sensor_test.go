package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/kangana1024/showkhun-workshop/backend/internal/model"
	"github.com/kangana1024/showkhun-workshop/backend/internal/repository"

	"github.com/influxdata/influxdb-client-go/v2/api/write"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type mockDeviceLookup struct {
	fn func(ctx context.Context, deviceID string) (*model.Device, error)
}

func (m *mockDeviceLookup) GetByDeviceID(ctx context.Context, deviceID string) (*model.Device, error) {
	return m.fn(ctx, deviceID)
}

type mockWriter struct {
	written []*write.Point
	err     error
}

func (m *mockWriter) WritePoints(_ context.Context, points ...*write.Point) error {
	if m.err != nil {
		return m.err
	}
	m.written = append(m.written, points...)
	return nil
}

type broadcast struct {
	msgType string
	room    string
	payload any
}

type mockBroadcaster struct {
	sent []broadcast
}

func (m *mockBroadcaster) Broadcast(msgType, room string, payload any) {
	m.sent = append(m.sent, broadcast{msgType: msgType, room: room, payload: payload})
}

func enabledDevice(id string) *model.Device {
	gid := bson.NewObjectID()
	return &model.Device{
		DeviceID: id,
		Type:     model.DeviceTypeTemperatureHumidity,
		GroupID:  &gid,
		Enabled:  true,
	}
}

func TestSensorService_Ingest(t *testing.T) {
	tests := []struct {
		name     string
		reading  model.SensorReading
		lookup   *mockDeviceLookup
		writer   *mockWriter
		wantErr  error
		wantTags map[string]string
	}{
		{
			name:    "writes enriched point for enabled device",
			reading: model.SensorReading{DeviceID: "sensor-001", Fields: map[string]float64{"temperature": 25.5}, Tags: map[string]string{"location": "room-a"}},
			lookup:  &mockDeviceLookup{fn: func(_ context.Context, id string) (*model.Device, error) { return enabledDevice(id), nil }},
			writer:  &mockWriter{},
			wantTags: map[string]string{
				"device_id":   "sensor-001",
				"device_type": "temperature_humidity",
				"location":    "room-a",
			},
		},
		{
			name:    "unknown device -> not found",
			reading: model.SensorReading{DeviceID: "ghost", Fields: map[string]float64{"x": 1}},
			lookup:  &mockDeviceLookup{fn: func(_ context.Context, _ string) (*model.Device, error) { return nil, repository.ErrNotFound }},
			writer:  &mockWriter{},
			wantErr: ErrNotFound,
		},
		{
			name:    "disabled device -> rejected",
			reading: model.SensorReading{DeviceID: "off", Fields: map[string]float64{"x": 1}},
			lookup: &mockDeviceLookup{fn: func(_ context.Context, id string) (*model.Device, error) {
				d := enabledDevice(id)
				d.Enabled = false
				return d, nil
			}},
			writer:  &mockWriter{},
			wantErr: ErrDeviceDisabled,
		},
		{
			name:    "writer failure propagates",
			reading: model.SensorReading{DeviceID: "sensor-001", Fields: map[string]float64{"x": 1}},
			lookup:  &mockDeviceLookup{fn: func(_ context.Context, id string) (*model.Device, error) { return enabledDevice(id), nil }},
			writer:  &mockWriter{err: errors.New("influx down")},
			wantErr: nil, // checked separately below
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			bc := &mockBroadcaster{}
			svc := NewSensorService(tc.lookup, tc.writer, bc, nil, "sensor_data")
			err := svc.Ingest(context.Background(), tc.reading)

			if tc.name == "writer failure propagates" {
				if err == nil {
					t.Fatal("expected writer error to propagate")
				}
				return
			}
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("err = %v, want %v", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(tc.writer.written) != 1 {
				t.Fatalf("written points = %d, want 1", len(tc.writer.written))
			}
			gotTags := map[string]string{}
			for _, tag := range tc.writer.written[0].TagList() {
				gotTags[tag.Key] = tag.Value
			}
			for k, want := range tc.wantTags {
				if gotTags[k] != want {
					t.Errorf("tag %q = %q, want %q", k, gotTags[k], want)
				}
			}
			if _, ok := gotTags["group_id"]; !ok {
				t.Error("expected group_id tag to be set from registry")
			}
			// A successful ingest fans out to the device room and (since the
			// fixture device has a group) the group room.
			if len(bc.sent) != 2 {
				t.Fatalf("broadcasts = %d, want 2 (device + group)", len(bc.sent))
			}
			if bc.sent[0].room != "device:"+tc.reading.DeviceID {
				t.Errorf("first broadcast room = %q, want device room", bc.sent[0].room)
			}
		})
	}
}

func TestSensorService_IngestBatch(t *testing.T) {
	t.Run("all written when every device valid", func(t *testing.T) {
		w := &mockWriter{}
		bc := &mockBroadcaster{}
		svc := NewSensorService(
			&mockDeviceLookup{fn: func(_ context.Context, id string) (*model.Device, error) { return enabledDevice(id), nil }},
			w, bc, nil, "sensor_data",
		)
		readings := []model.SensorReading{
			{DeviceID: "a", Fields: map[string]float64{"t": 1}},
			{DeviceID: "b", Fields: map[string]float64{"t": 2}},
		}
		n, err := svc.IngestBatch(context.Background(), readings)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if n != 2 || len(w.written) != 2 {
			t.Fatalf("accepted = %d, written = %d, want 2/2", n, len(w.written))
		}
	})

	t.Run("batch rejected atomically when one device unknown", func(t *testing.T) {
		w := &mockWriter{}
		svc := NewSensorService(
			&mockDeviceLookup{fn: func(_ context.Context, id string) (*model.Device, error) {
				if id == "ghost" {
					return nil, repository.ErrNotFound
				}
				return enabledDevice(id), nil
			}},
			w, nil, nil, "sensor_data",
		)
		readings := []model.SensorReading{
			{DeviceID: "a", Fields: map[string]float64{"t": 1}},
			{DeviceID: "ghost", Fields: map[string]float64{"t": 2}},
		}
		n, err := svc.IngestBatch(context.Background(), readings)
		if !errors.Is(err, ErrNotFound) {
			t.Fatalf("err = %v, want ErrNotFound", err)
		}
		if n != 0 || len(w.written) != 0 {
			t.Fatalf("nothing should be written on rejection, got n=%d written=%d", n, len(w.written))
		}
	})
}

func TestSensorService_TimestampHandling(t *testing.T) {
	w := &mockWriter{}
	svc := NewSensorService(
		&mockDeviceLookup{fn: func(_ context.Context, id string) (*model.Device, error) { return enabledDevice(id), nil }},
		w, nil, nil, "sensor_data",
	)
	ts := time.Date(2026, 3, 26, 10, 30, 0, 0, time.UTC)
	if err := svc.Ingest(context.Background(), model.SensorReading{
		DeviceID:  "a",
		Fields:    map[string]float64{"t": 1},
		Timestamp: &ts,
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := w.written[0].Time(); !got.Equal(ts) {
		t.Errorf("point time = %v, want %v", got, ts)
	}
}
