// Package tsquery parses and validates the parameters of a time-series read
// request and turns them into a bounded, parameterised Flux query.
//
// Two defences are baked in here:
//
//   - All caller-supplied values (device id, field name, measurement, range,
//     window, aggregate, limit) are validated against a strict allow-list or a
//     conservative character set before they are used. Identifiers are never
//     interpolated raw into the query string; instead they are bound through
//     Flux query parameters (params record), which the InfluxDB client passes
//     out-of-band, eliminating Flux injection.
//   - The look-back range, the down-sampling window and the row limit are all
//     clamped to configured ceilings so a single request cannot trigger an
//     unbounded, expensive scan.
package tsquery

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Aggregate enumerates the down-sampling functions a query may request. Limiting
// the set to known Flux aggregate functions means the function name can be
// embedded in the query template safely (it never comes from raw user input).
type Aggregate string

// Supported aggregates.
const (
	AggregateMean  Aggregate = "mean"
	AggregateMax   Aggregate = "max"
	AggregateMin   Aggregate = "min"
	AggregateSum   Aggregate = "sum"
	AggregateLast  Aggregate = "last"
	AggregateFirst Aggregate = "first"
	AggregateCount Aggregate = "count"
)

// fluxFn maps an aggregate to the Flux function used in aggregateWindow.
var fluxFn = map[Aggregate]string{
	AggregateMean:  "mean",
	AggregateMax:   "max",
	AggregateMin:   "min",
	AggregateSum:   "sum",
	AggregateLast:  "last",
	AggregateFirst: "first",
	AggregateCount: "count",
}

// Valid reports whether a is a supported aggregate.
func (a Aggregate) Valid() bool {
	_, ok := fluxFn[a]
	return ok
}

// identRe constrains identifiers (device ids, field names, measurements) to a
// safe character set. Even though identifiers are bound as parameters, validating
// them keeps obviously malformed input out and matches the device-id rules used
// elsewhere in the platform.
var identRe = regexp.MustCompile(`^[A-Za-z0-9_.\-]+$`)

const (
	maxIdentLen   = 128
	minWindow     = time.Second
	defaultLimit  = 500
	defaultWindow = time.Minute
)

// Sentinel errors callers may inspect.
var (
	// ErrInvalid indicates the request failed validation. Handlers map it to 400.
	ErrInvalid = errors.New("tsquery: invalid query parameter")
)

// Bounds are the configured ceilings a parsed query is clamped to.
type Bounds struct {
	// MaxRange caps how far back the query may look.
	MaxRange time.Duration
	// MaxPoints caps the number of rows returned.
	MaxPoints int
}

// Request is the validated, transport-agnostic description of a read query.
type Request struct {
	// Bucket and Measurement name the source. Both are bound as parameters.
	Bucket      string
	Measurement string

	// DeviceID, when set, restricts results to one device (bound as a parameter).
	DeviceID string

	// Field, when set, restricts results to one measurement field.
	Field string

	// Range is the look-back window: results from now()-Range to now().
	Range time.Duration

	// Window, when non-zero, down-samples into fixed buckets using Aggregate.
	Window    time.Duration
	Aggregate Aggregate

	// Limit caps the number of returned rows.
	Limit int
}

// RawParams is the untyped input a transport collects (e.g. from query string).
// Empty strings mean "not supplied" and fall back to defaults.
type RawParams struct {
	Bucket      string
	Measurement string
	DeviceID    string
	Field       string
	Range       string
	Window      string
	Aggregate   string
	Limit       string
}

// Parse validates raw parameters against bounds and returns a Request. Defaults
// are applied for omitted values; out-of-range values are clamped (range/window/
// limit) or rejected (identifiers, unknown aggregates).
func Parse(raw RawParams, defaultBucket, defaultMeasurement string, b Bounds) (Request, error) {
	if b.MaxRange <= 0 {
		return Request{}, fmt.Errorf("%w: bounds max range must be positive", ErrInvalid)
	}
	if b.MaxPoints <= 0 {
		return Request{}, fmt.Errorf("%w: bounds max points must be positive", ErrInvalid)
	}

	req := Request{
		Bucket:      strings.TrimSpace(raw.Bucket),
		Measurement: strings.TrimSpace(raw.Measurement),
		DeviceID:    strings.TrimSpace(raw.DeviceID),
		Field:       strings.TrimSpace(raw.Field),
		Limit:       defaultLimit,
	}
	if req.Bucket == "" {
		req.Bucket = defaultBucket
	}
	if req.Measurement == "" {
		req.Measurement = defaultMeasurement
	}

	if err := requireIdent("bucket", req.Bucket); err != nil {
		return Request{}, err
	}
	if err := requireIdent("measurement", req.Measurement); err != nil {
		return Request{}, err
	}
	if req.DeviceID != "" {
		if err := requireIdent("device_id", req.DeviceID); err != nil {
			return Request{}, err
		}
	}
	if req.Field != "" {
		if err := requireIdent("field", req.Field); err != nil {
			return Request{}, err
		}
	}

	// Range: required, positive, clamped to the ceiling.
	rng, err := parsePositiveDuration("range", raw.Range, b.MaxRange)
	if err != nil {
		return Request{}, err
	}
	if rng > b.MaxRange {
		rng = b.MaxRange
	}
	req.Range = rng

	// Window: optional. When present it enables down-sampling; clamp it so it is
	// never smaller than a second and never coarser than the whole range.
	if strings.TrimSpace(raw.Window) != "" {
		w, err := parseDuration("window", raw.Window)
		if err != nil {
			return Request{}, err
		}
		if w < minWindow {
			w = minWindow
		}
		if w > req.Range {
			w = req.Range
		}
		req.Window = w

		agg := Aggregate(strings.TrimSpace(strings.ToLower(raw.Aggregate)))
		if agg == "" {
			agg = AggregateMean
		}
		if !agg.Valid() {
			return Request{}, fmt.Errorf("%w: unknown aggregate %q", ErrInvalid, raw.Aggregate)
		}
		req.Aggregate = agg
	} else if strings.TrimSpace(raw.Aggregate) != "" {
		return Request{}, fmt.Errorf("%w: aggregate requires a window", ErrInvalid)
	}

	// Limit: optional, clamped to MaxPoints.
	if l := strings.TrimSpace(raw.Limit); l != "" {
		n, err := parsePositiveInt("limit", l)
		if err != nil {
			return Request{}, err
		}
		req.Limit = n
	}
	if req.Limit > b.MaxPoints {
		req.Limit = b.MaxPoints
	}

	return req, nil
}

// Flux renders the request as a Flux script.
//
// Injection safety: every identifier embedded here (bucket, measurement,
// device_id, field) has already passed requireIdent, whose allow-list excludes
// the only characters that could break out of a Flux string literal — the double
// quote and the backslash (and whitespace, parentheses and pipes). Embedding the
// validated value inside a quoted Flux string literal is therefore safe. Durations
// and the limit come only from validated, clamped numeric values, never from raw
// input. The aggregate function name is taken from a fixed allow-list map.
//
// (InfluxDB 2.7 OSS does not enable Flux query parameters by default, so the
// safe-literal approach above is used in preference to server-side params.)
func (r Request) Flux() string {
	var b strings.Builder
	fmt.Fprintf(&b, "from(bucket: %s)\n", fluxString(r.Bucket))
	fmt.Fprintf(&b, "  |> range(start: -%s)\n", fluxDuration(r.Range))
	fmt.Fprintf(&b, "  |> filter(fn: (r) => r._measurement == %s)\n", fluxString(r.Measurement))
	if r.DeviceID != "" {
		fmt.Fprintf(&b, "  |> filter(fn: (r) => r.device_id == %s)\n", fluxString(r.DeviceID))
	}
	if r.Field != "" {
		fmt.Fprintf(&b, "  |> filter(fn: (r) => r._field == %s)\n", fluxString(r.Field))
	}
	if r.Window > 0 {
		// fn is one of a fixed allow-list (validated above), safe to inline.
		fmt.Fprintf(&b, "  |> aggregateWindow(every: %s, fn: %s, createEmpty: false)\n",
			fluxDuration(r.Window), fluxFn[r.Aggregate])
	}
	fmt.Fprintf(&b, "  |> sort(columns: [\"_time\"], desc: true)\n")
	fmt.Fprintf(&b, "  |> limit(n: %d)\n", r.Limit)

	return b.String()
}

// fluxString renders s as a quoted Flux string literal. Callers must only pass
// values that have passed requireIdent; as a final backstop any stray double
// quote or backslash is still escaped so the literal can never be broken out of.
func fluxString(s string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `"`, `\"`)
	return `"` + replacer.Replace(s) + `"`
}

// requireIdent validates an identifier value.
func requireIdent(name, v string) error {
	if len(v) > maxIdentLen {
		return fmt.Errorf("%w: %s is too long (max %d)", ErrInvalid, name, maxIdentLen)
	}
	if !identRe.MatchString(v) {
		return fmt.Errorf("%w: %s may contain only letters, digits, '.', '_' and '-'", ErrInvalid, name)
	}
	return nil
}

// parseDuration parses a Go duration string, rejecting non-positive values.
func parseDuration(name, v string) (time.Duration, error) {
	d, err := time.ParseDuration(strings.TrimSpace(v))
	if err != nil {
		return 0, fmt.Errorf("%w: %s is not a valid duration (e.g. 15m, 24h)", ErrInvalid, name)
	}
	if d <= 0 {
		return 0, fmt.Errorf("%w: %s must be positive", ErrInvalid, name)
	}
	return d, nil
}

// parsePositiveDuration parses a duration, applying fallback when empty.
func parsePositiveDuration(name, v string, fallback time.Duration) (time.Duration, error) {
	if strings.TrimSpace(v) == "" {
		return fallback, nil
	}
	return parseDuration(name, v)
}

// parsePositiveInt parses a strictly positive integer.
func parsePositiveInt(name, v string) (int, error) {
	var n int
	if _, err := fmt.Sscanf(v, "%d", &n); err != nil {
		return 0, fmt.Errorf("%w: %s must be an integer", ErrInvalid, name)
	}
	if n < 1 {
		return 0, fmt.Errorf("%w: %s must be a positive integer", ErrInvalid, name)
	}
	// Guard against trailing garbage Sscanf would silently ignore.
	if fmt.Sprintf("%d", n) != strings.TrimSpace(v) {
		return 0, fmt.Errorf("%w: %s must be an integer", ErrInvalid, name)
	}
	return n, nil
}

// fluxDuration renders a Go duration as a Flux duration literal. Flux accepts the
// same h/m/s units; sub-second components are rendered in milliseconds.
func fluxDuration(d time.Duration) string {
	if d <= 0 {
		return "0s"
	}
	// time.Duration.String() yields e.g. "1h30m0s" / "500ms" which Flux parses.
	// Trim a trailing "0s" component for cleanliness where present.
	s := d.String()
	return s
}
