package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// DeviceGroup organises devices into a named, optionally nested, collection.
type DeviceGroup struct {
	ID          bson.ObjectID `bson:"_id,omitempty"         json:"id"`
	Name        string        `bson:"name"                  json:"name"`
	Description string        `bson:"description,omitempty" json:"description,omitempty"`
	// ParentID references an enclosing group, enabling a hierarchy.
	ParentID  *bson.ObjectID `bson:"parent_id,omitempty" json:"parent_id,omitempty"`
	OwnerID   bson.ObjectID  `bson:"owner_id,omitempty"  json:"owner_id,omitempty"`
	Color     string         `bson:"color,omitempty"     json:"color,omitempty"`
	Icon      string         `bson:"icon,omitempty"      json:"icon,omitempty"`
	CreatedAt time.Time      `bson:"created_at"          json:"created_at"`
	UpdatedAt time.Time      `bson:"updated_at"          json:"updated_at"`
}

// CollectionName returns the MongoDB collection device groups are stored in.
func (DeviceGroup) CollectionName() string { return "device_groups" }
