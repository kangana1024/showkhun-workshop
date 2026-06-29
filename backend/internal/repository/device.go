package repository

import (
	"context"

	"github.com/kangana1024/showkhun-workshop/backend/internal/model"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// DeviceFilter describes the criteria used to narrow a device listing. All
// fields are optional; zero values are ignored. Using a typed filter (rather
// than accepting a raw map from callers) is a deliberate defence against NoSQL
// injection: only these named, type-checked fields ever reach a query.
type DeviceFilter struct {
	// Status, Type and GroupID match exactly when set.
	Status  *model.DeviceStatus
	Type    *model.DeviceType
	GroupID *bson.ObjectID
	Enabled *bool

	// Tags matches devices carrying all of the listed tags.
	Tags []string

	// Search performs a case-insensitive match against the name and device_id.
	// The value is treated as a literal (quoted) string, never a raw regex.
	Search string
}

// DeviceSort selects the field and direction used to order a device listing.
type DeviceSort struct {
	Field string
	Order SortOrder
}

// DeviceListParams bundles filtering, sorting and pagination for List.
type DeviceListParams struct {
	Filter DeviceFilter
	Sort   DeviceSort
	// Limit and Offset implement offset pagination. Limit must be > 0.
	Limit  int64
	Offset int64
}

// DeviceRepository is the persistence contract for devices. It is the seam the
// service layer is written against and that tests mock.
type DeviceRepository interface {
	// Create inserts a new device, populating its ID. It returns ErrConflict if
	// the device_id is already taken.
	Create(ctx context.Context, d *model.Device) error

	// GetByID fetches a device by its Mongo ObjectID. Returns ErrNotFound if
	// absent.
	GetByID(ctx context.Context, id bson.ObjectID) (*model.Device, error)

	// GetByDeviceID fetches a device by its human-readable device_id. Returns
	// ErrNotFound if absent.
	GetByDeviceID(ctx context.Context, deviceID string) (*model.Device, error)

	// List returns devices matching params along with the total count of
	// matching documents (ignoring pagination) for building page metadata.
	List(ctx context.Context, params DeviceListParams) (devices []model.Device, total int64, err error)

	// Update applies the given field set to the device identified by id. The
	// fields map is built by the service layer from validated input. Returns
	// ErrNotFound if the device does not exist and ErrConflict on a unique
	// constraint violation.
	Update(ctx context.Context, id bson.ObjectID, fields bson.M) (*model.Device, error)

	// Delete removes a device by id. Returns ErrNotFound if absent.
	Delete(ctx context.Context, id bson.ObjectID) error

	// BulkCreate inserts many devices in one round trip. Implementations should
	// use an unordered write so a single conflict does not abort the batch; the
	// returned count reflects the documents actually inserted.
	BulkCreate(ctx context.Context, devices []model.Device) (inserted int, err error)
}
