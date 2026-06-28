package service

import (
	"context"

	"github.com/kangana1024/showkhun-workshop/backend/internal/database"
	"github.com/kangana1024/showkhun-workshop/backend/internal/tsquery"
)

// PointReader is the subset of the InfluxDB wrapper the read service needs.
type PointReader interface {
	Query(ctx context.Context, org string, req tsquery.Request) ([]database.ReadingRow, error)
	Org() string
}

// ReadingService answers time-series read queries against InfluxDB. It validates
// that a device exists before running a device-scoped query so callers cannot
// probe arbitrary device ids, and delegates all range/limit bounding to the
// already-validated tsquery.Request.
type ReadingService struct {
	reader  PointReader
	devices deviceLookup
}

// NewReadingService constructs a ReadingService. devices may be nil for the
// generic (non device-scoped) query path.
func NewReadingService(reader PointReader, devices deviceLookup) *ReadingService {
	return &ReadingService{reader: reader, devices: devices}
}

// DeviceReadings returns readings for a single registered device. It returns
// ErrNotFound if the device is unknown so a caller cannot enumerate device ids
// through this endpoint.
func (s *ReadingService) DeviceReadings(ctx context.Context, deviceID string, req tsquery.Request) ([]database.ReadingRow, error) {
	if s.devices != nil {
		if _, err := s.devices.GetByDeviceID(ctx, deviceID); err != nil {
			return nil, mapRepoError(err)
		}
	}
	req.DeviceID = deviceID
	return s.query(ctx, req)
}

// Query runs a generic, already-validated read query.
func (s *ReadingService) Query(ctx context.Context, req tsquery.Request) ([]database.ReadingRow, error) {
	return s.query(ctx, req)
}

func (s *ReadingService) query(ctx context.Context, req tsquery.Request) ([]database.ReadingRow, error) {
	rows, err := s.reader.Query(ctx, s.reader.Org(), req)
	if err != nil {
		return nil, err
	}
	return rows, nil
}
