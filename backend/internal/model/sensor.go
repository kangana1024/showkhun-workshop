package model

import "time"

// SensorReading is a single time-stamped measurement reported by a device. It is
// written to InfluxDB rather than MongoDB, so it carries no BSON tags.
//
// Fields holds the actual measured values (temperature, humidity, ...) as
// numbers; Tags holds low-cardinality string labels used for indexing/filtering
// in InfluxDB. Keeping numeric values out of tags avoids the high-cardinality
// trap that degrades time-series performance.
type SensorReading struct {
	DeviceID  string             `json:"device_id" validate:"required,min=3,max=128,alphanumdash"`
	Fields    map[string]float64 `json:"fields"    validate:"required,min=1,max=64,dive,keys,required,min=1,max=64,endkeys"`
	Tags      map[string]string  `json:"tags"      validate:"omitempty,max=16,dive,keys,required,min=1,max=64,endkeys,max=128"`
	Timestamp *time.Time         `json:"timestamp" validate:"omitempty"`
}

// SensorBatchRequest is the payload for the batch ingestion endpoint.
type SensorBatchRequest struct {
	Readings []SensorReading `json:"readings" validate:"required,min=1,dive"`
}
