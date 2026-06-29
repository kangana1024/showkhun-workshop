// Package model defines the domain entities persisted in MongoDB along with the
// request payloads used to create and update them. Persistence concerns (BSON
// tags) and transport concerns (JSON tags, validation) live together here so
// the shape of the data is described in one place.
package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// DeviceStatus enumerates the lifecycle states a device can be in.
type DeviceStatus string

// Device status values.
const (
	DeviceStatusOnline      DeviceStatus = "online"
	DeviceStatusOffline     DeviceStatus = "offline"
	DeviceStatusError       DeviceStatus = "error"
	DeviceStatusMaintenance DeviceStatus = "maintenance"
)

// Valid reports whether s is a recognised device status.
func (s DeviceStatus) Valid() bool {
	switch s {
	case DeviceStatusOnline, DeviceStatusOffline, DeviceStatusError, DeviceStatusMaintenance:
		return true
	default:
		return false
	}
}

// DeviceType enumerates the supported categories of device.
type DeviceType string

// Device type values.
const (
	DeviceTypeTemperatureHumidity DeviceType = "temperature_humidity"
	DeviceTypeMotion              DeviceType = "motion"
	DeviceTypeRelay               DeviceType = "relay"
	DeviceTypeGateway             DeviceType = "gateway"
)

// Valid reports whether t is a recognised device type.
func (t DeviceType) Valid() bool {
	switch t {
	case DeviceTypeTemperatureHumidity, DeviceTypeMotion, DeviceTypeRelay, DeviceTypeGateway:
		return true
	default:
		return false
	}
}

// Location describes where a device is physically installed.
type Location struct {
	Building  string  `bson:"building,omitempty"  json:"building,omitempty"`
	Floor     int     `bson:"floor,omitempty"     json:"floor,omitempty"`
	Room      string  `bson:"room,omitempty"      json:"room,omitempty"`
	Latitude  float64 `bson:"latitude,omitempty"  json:"latitude,omitempty"`
	Longitude float64 `bson:"longitude,omitempty" json:"longitude,omitempty"`
}

// Device is the registry record for a single physical or virtual device.
type Device struct {
	ID          bson.ObjectID  `bson:"_id,omitempty"         json:"id"`
	DeviceID    string         `bson:"device_id"             json:"device_id"`
	Name        string         `bson:"name"                  json:"name"`
	Description string         `bson:"description,omitempty" json:"description,omitempty"`
	Type        DeviceType     `bson:"type"                  json:"type"`
	Status      DeviceStatus   `bson:"status"                json:"status"`
	GroupID     *bson.ObjectID `bson:"group_id,omitempty"    json:"group_id,omitempty"`
	OwnerID     bson.ObjectID  `bson:"owner_id,omitempty"    json:"owner_id,omitempty"`
	Location    *Location      `bson:"location,omitempty"    json:"location,omitempty"`
	Tags        []string       `bson:"tags,omitempty"        json:"tags,omitempty"`
	Enabled     bool           `bson:"enabled"               json:"enabled"`
	// Token authenticates the device for ingestion. It is never serialised to
	// API responses.
	Token      string     `bson:"token,omitempty"        json:"-"`
	LastSeenAt *time.Time `bson:"last_seen_at,omitempty" json:"last_seen_at,omitempty"`
	CreatedAt  time.Time  `bson:"created_at"             json:"created_at"`
	UpdatedAt  time.Time  `bson:"updated_at"             json:"updated_at"`
}

// CollectionName returns the MongoDB collection devices are stored in.
func (Device) CollectionName() string { return "devices" }

// IsOnline reports whether the device's current status is online.
func (d *Device) IsOnline() bool { return d.Status == DeviceStatusOnline }
