package model

// CreateDeviceRequest is the payload accepted when registering a new device.
//
// Validation tags are consumed by the shared validator (see internal/validate).
// `oneof` keeps the enums in lockstep with the DeviceType/DeviceStatus constants
// without trusting client input.
type CreateDeviceRequest struct {
	DeviceID    string     `json:"device_id"   validate:"required,min=3,max=128,alphanumdash"`
	Name        string     `json:"name"        validate:"required,min=1,max=200"`
	Description string     `json:"description" validate:"max=1000"`
	Type        DeviceType `json:"type"        validate:"required,oneof=temperature_humidity motion relay gateway"`
	GroupID     string     `json:"group_id"    validate:"omitempty,len=24,hexadecimal"`
	Location    *Location  `json:"location"    validate:"omitempty"`
	Tags        []string   `json:"tags"        validate:"omitempty,dive,min=1,max=64"`
	Enabled     *bool      `json:"enabled"`
}

// UpdateDeviceRequest is the payload accepted when updating an existing device.
// All fields are optional; only those present are applied. Pointers distinguish
// "absent" from "set to zero value".
type UpdateDeviceRequest struct {
	Name        *string       `json:"name"        validate:"omitempty,min=1,max=200"`
	Description *string       `json:"description" validate:"omitempty,max=1000"`
	Type        *DeviceType   `json:"type"        validate:"omitempty,oneof=temperature_humidity motion relay gateway"`
	Status      *DeviceStatus `json:"status"      validate:"omitempty,oneof=online offline error maintenance"`
	GroupID     *string       `json:"group_id"    validate:"omitempty,len=24,hexadecimal"`
	Location    *Location     `json:"location"    validate:"omitempty"`
	Tags        *[]string     `json:"tags"        validate:"omitempty,dive,min=1,max=64"`
	Enabled     *bool         `json:"enabled"`
}

// UpdateDeviceStatusRequest is the payload for the status-only update endpoint.
type UpdateDeviceStatusRequest struct {
	Status DeviceStatus `json:"status" validate:"required,oneof=online offline error maintenance"`
}
