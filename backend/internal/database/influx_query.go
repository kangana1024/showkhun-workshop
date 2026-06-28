package database

import (
	"context"
	"fmt"
	"time"

	"github.com/kangana1024/showkhun-workshop/backend/internal/tsquery"
)

// queryRowCap is a hard backstop on the number of rows we will buffer from a
// single query, independent of the per-request limit. It protects the process
// even if a query somehow returns more rows than requested.
const queryRowCap = 50000

// ReadingRow is a single row of a time-series read result. It is a flat,
// transport-friendly projection of a Flux record.
type ReadingRow struct {
	Time  time.Time      `json:"time"`
	Field string         `json:"field"`
	Value any            `json:"value"`
	Tags  map[string]any `json:"tags,omitempty"`
}

// Query executes a validated, parameterised Flux read and returns the rows.
//
// The query body and its bound parameters come from tsquery.Request.Flux(),
// which never interpolates caller input into the script. A timeout is always
// applied so a slow or pathological query cannot pin a connection.
func (i *Influx) Query(ctx context.Context, org string, req tsquery.Request) ([]ReadingRow, error) {
	if i.queryTimeout > 0 {
		if _, ok := ctx.Deadline(); !ok {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, i.queryTimeout)
			defer cancel()
		}
	}

	flux := req.Flux()
	qa := i.client.QueryAPI(org)
	result, err := qa.Query(ctx, flux)
	if err != nil {
		return nil, fmt.Errorf("influx query: %w", err)
	}
	defer func() { _ = result.Close() }()

	rows := make([]ReadingRow, 0, 64)
	for result.Next() {
		rec := result.Record()
		row := ReadingRow{
			Time:  rec.Time(),
			Field: rec.Field(),
			Value: rec.Value(),
		}
		// Surface non-internal columns (tags like device_id, device_type, ...)
		// without leaking Flux bookkeeping fields.
		for k, v := range rec.Values() {
			switch k {
			case "_time", "_value", "_field", "_measurement", "_start", "_stop", "result", "table":
				continue
			}
			if row.Tags == nil {
				row.Tags = make(map[string]any)
			}
			row.Tags[k] = v
		}
		rows = append(rows, row)
		if len(rows) >= queryRowCap {
			break
		}
	}
	if err := result.Err(); err != nil {
		return nil, fmt.Errorf("influx query stream: %w", err)
	}
	return rows, nil
}
