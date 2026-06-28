package tsquery

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func defaultBounds() Bounds {
	return Bounds{MaxRange: 90 * 24 * time.Hour, MaxPoints: 10000}
}

func TestParse(t *testing.T) {
	b := defaultBounds()

	tests := []struct {
		name    string
		raw     RawParams
		wantErr bool
		check   func(t *testing.T, r Request)
	}{
		{
			name: "defaults applied for empty input",
			raw:  RawParams{Range: "1h"},
			check: func(t *testing.T, r Request) {
				if r.Bucket != "iot_workshop" {
					t.Errorf("bucket = %q, want default", r.Bucket)
				}
				if r.Measurement != "sensor_data" {
					t.Errorf("measurement = %q, want default", r.Measurement)
				}
				if r.Range != time.Hour {
					t.Errorf("range = %s, want 1h", r.Range)
				}
				if r.Limit != defaultLimit {
					t.Errorf("limit = %d, want default %d", r.Limit, defaultLimit)
				}
				if r.Window != 0 {
					t.Errorf("window = %s, want 0 (no downsampling)", r.Window)
				}
			},
		},
		{
			name: "range falls back to max when omitted",
			raw:  RawParams{},
			check: func(t *testing.T, r Request) {
				if r.Range != b.MaxRange {
					t.Errorf("range = %s, want max %s", r.Range, b.MaxRange)
				}
			},
		},
		{
			name: "range clamped to ceiling",
			raw:  RawParams{Range: "9000h"},
			check: func(t *testing.T, r Request) {
				if r.Range != b.MaxRange {
					t.Errorf("range = %s, want clamped to %s", r.Range, b.MaxRange)
				}
			},
		},
		{
			name: "limit clamped to max points",
			raw:  RawParams{Range: "1h", Limit: "999999"},
			check: func(t *testing.T, r Request) {
				if r.Limit != b.MaxPoints {
					t.Errorf("limit = %d, want clamped to %d", r.Limit, b.MaxPoints)
				}
			},
		},
		{
			name: "window enables downsampling with default aggregate",
			raw:  RawParams{Range: "24h", Window: "1h"},
			check: func(t *testing.T, r Request) {
				if r.Window != time.Hour {
					t.Errorf("window = %s, want 1h", r.Window)
				}
				if r.Aggregate != AggregateMean {
					t.Errorf("aggregate = %s, want default mean", r.Aggregate)
				}
			},
		},
		{
			name: "explicit aggregate honoured",
			raw:  RawParams{Range: "24h", Window: "1h", Aggregate: "MAX"},
			check: func(t *testing.T, r Request) {
				if r.Aggregate != AggregateMax {
					t.Errorf("aggregate = %s, want max", r.Aggregate)
				}
			},
		},
		{
			name: "window clamped to floor",
			raw:  RawParams{Range: "24h", Window: "10ms"},
			check: func(t *testing.T, r Request) {
				if r.Window != minWindow {
					t.Errorf("window = %s, want clamped to %s", r.Window, minWindow)
				}
			},
		},
		{
			name: "window clamped to range",
			raw:  RawParams{Range: "1h", Window: "24h"},
			check: func(t *testing.T, r Request) {
				if r.Window != time.Hour {
					t.Errorf("window = %s, want clamped to range 1h", r.Window)
				}
			},
		},
		{
			name: "device id and field accepted",
			raw:  RawParams{Range: "1h", DeviceID: "sensor-temp-001", Field: "temperature"},
			check: func(t *testing.T, r Request) {
				if r.DeviceID != "sensor-temp-001" || r.Field != "temperature" {
					t.Errorf("device/field not preserved: %+v", r)
				}
			},
		},
		{name: "aggregate without window rejected", raw: RawParams{Range: "1h", Aggregate: "mean"}, wantErr: true},
		{name: "unknown aggregate rejected", raw: RawParams{Range: "1h", Window: "1h", Aggregate: "median"}, wantErr: true},
		{name: "negative range rejected", raw: RawParams{Range: "-1h"}, wantErr: true},
		{name: "zero range rejected", raw: RawParams{Range: "0s"}, wantErr: true},
		{name: "bad range syntax rejected", raw: RawParams{Range: "lots"}, wantErr: true},
		{name: "bad limit rejected", raw: RawParams{Range: "1h", Limit: "10x"}, wantErr: true},
		{name: "zero limit rejected", raw: RawParams{Range: "1h", Limit: "0"}, wantErr: true},
		{name: "negative limit rejected", raw: RawParams{Range: "1h", Limit: "-5"}, wantErr: true},
		// Injection / malformed identifier attempts.
		{name: "device id with quote rejected", raw: RawParams{Range: "1h", DeviceID: `a" or "1"=="1`}, wantErr: true},
		{name: "device id with space rejected", raw: RawParams{Range: "1h", DeviceID: "a b"}, wantErr: true},
		{name: "measurement with paren rejected", raw: RawParams{Range: "1h", Measurement: "sensor_data()"}, wantErr: true},
		{name: "field with pipe rejected", raw: RawParams{Range: "1h", Window: "1h", Field: "v|>drop"}, wantErr: true},
		{name: "bucket with slash rejected", raw: RawParams{Range: "1h", Bucket: "../secret"}, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r, err := Parse(tc.raw, "iot_workshop", "sensor_data", b)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got request %+v", r)
				}
				if !errors.Is(err, ErrInvalid) {
					t.Fatalf("error %v is not ErrInvalid", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tc.check != nil {
				tc.check(t, r)
			}
		})
	}
}

func TestParse_BadBounds(t *testing.T) {
	if _, err := Parse(RawParams{Range: "1h"}, "b", "m", Bounds{MaxRange: 0, MaxPoints: 10}); err == nil {
		t.Error("expected error for non-positive MaxRange")
	}
	if _, err := Parse(RawParams{Range: "1h"}, "b", "m", Bounds{MaxRange: time.Hour, MaxPoints: 0}); err == nil {
		t.Error("expected error for non-positive MaxPoints")
	}
}

func TestRequest_Flux(t *testing.T) {
	r, err := Parse(
		RawParams{Range: "24h", Window: "1h", Aggregate: "max", DeviceID: "sensor-001", Field: "temperature"},
		"iot_workshop", "sensor_data", defaultBounds(),
	)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	flux := r.Flux()

	// Validated identifiers are embedded as quoted Flux string literals.
	for _, want := range []string{
		`from(bucket: "iot_workshop")`,
		`r._measurement == "sensor_data"`,
		`r.device_id == "sensor-001"`,
		`r._field == "temperature"`,
		"fn: max",
		"every: 1h",
		"range(start: -24h",
		"limit(n: 500)",
	} {
		if !strings.Contains(flux, want) {
			t.Errorf("flux missing %q:\n%s", want, flux)
		}
	}
}

func TestRequest_Flux_NoWindowOmitsAggregate(t *testing.T) {
	r, err := Parse(RawParams{Range: "1h"}, "b", "m", defaultBounds())
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	flux := r.Flux()
	if strings.Contains(flux, "aggregateWindow") {
		t.Errorf("no window requested but aggregateWindow present:\n%s", flux)
	}
	if strings.Contains(flux, "device_id") {
		t.Errorf("no device filter requested but present:\n%s", flux)
	}
}

// TestFluxString_Escaping verifies the final-backstop escaping in fluxString:
// even if a value with a quote or backslash reached it (it should not, given
// requireIdent), the literal cannot be broken out of.
func TestFluxString_Escaping(t *testing.T) {
	cases := map[string]string{
		"plain":     `"plain"`,
		`a"b`:       `"a\"b"`,
		`a\b`:       `"a\\b"`,
		`"; drop()`: `"\"; drop()"`,
	}
	for in, want := range cases {
		if got := fluxString(in); got != want {
			t.Errorf("fluxString(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestAggregate_Valid(t *testing.T) {
	for _, a := range []Aggregate{AggregateMean, AggregateMax, AggregateMin, AggregateSum, AggregateLast, AggregateFirst, AggregateCount} {
		if !a.Valid() {
			t.Errorf("%s should be valid", a)
		}
	}
	if Aggregate("median").Valid() {
		t.Error("median should be invalid")
	}
}
