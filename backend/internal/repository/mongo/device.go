// Package mongo provides MongoDB-backed implementations of the repository
// interfaces declared in the parent repository package.
package mongo

import (
	"context"
	"errors"
	"regexp"
	"time"

	"github.com/kangana1024/showkhun-workshop/backend/internal/model"
	"github.com/kangana1024/showkhun-workshop/backend/internal/repository"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// allowedDeviceSortFields whitelists the columns a caller may sort by. Anything
// outside this set falls back to created_at, preventing callers from probing
// arbitrary fields.
var allowedDeviceSortFields = map[string]string{
	"created_at": "created_at",
	"updated_at": "updated_at",
	"name":       "name",
	"device_id":  "device_id",
	"status":     "status",
	"type":       "type",
}

// DeviceRepository is the MongoDB-backed implementation of
// repository.DeviceRepository.
type DeviceRepository struct {
	coll *mongo.Collection
}

// compile-time assertion that the implementation satisfies the interface.
var _ repository.DeviceRepository = (*DeviceRepository)(nil)

// NewDeviceRepository binds a repository to the devices collection of db.
func NewDeviceRepository(db *mongo.Database) *DeviceRepository {
	return &DeviceRepository{coll: db.Collection(model.Device{}.CollectionName())}
}

// EnsureIndexes creates the indexes the device collection relies on. It is
// idempotent and safe to call on every startup.
func (r *DeviceRepository) EnsureIndexes(ctx context.Context) error {
	models := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "device_id", Value: 1}},
			Options: options.Index().SetUnique(true).SetName("uniq_device_id"),
		},
		{
			Keys:    bson.D{{Key: "status", Value: 1}, {Key: "type", Value: 1}},
			Options: options.Index().SetName("status_type"),
		},
		{
			Keys:    bson.D{{Key: "group_id", Value: 1}},
			Options: options.Index().SetName("group_id"),
		},
		{
			Keys:    bson.D{{Key: "tags", Value: 1}},
			Options: options.Index().SetName("tags"),
		},
		{
			Keys:    bson.D{{Key: "created_at", Value: -1}},
			Options: options.Index().SetName("created_at_desc"),
		},
	}
	if _, err := r.coll.Indexes().CreateMany(ctx, models); err != nil {
		return mapWriteError(err)
	}
	return nil
}

// Create inserts a new device, stamping timestamps and populating its ID.
func (r *DeviceRepository) Create(ctx context.Context, d *model.Device) error {
	now := time.Now().UTC()
	d.CreatedAt = now
	d.UpdatedAt = now
	if d.Status == "" {
		d.Status = model.DeviceStatusOffline
	}

	res, err := r.coll.InsertOne(ctx, d)
	if err != nil {
		return mapWriteError(err)
	}
	if oid, ok := res.InsertedID.(bson.ObjectID); ok {
		d.ID = oid
	}
	return nil
}

// GetByID fetches a device by ObjectID.
func (r *DeviceRepository) GetByID(ctx context.Context, id bson.ObjectID) (*model.Device, error) {
	return r.findOne(ctx, bson.M{"_id": id})
}

// GetByDeviceID fetches a device by its human-readable device_id.
func (r *DeviceRepository) GetByDeviceID(ctx context.Context, deviceID string) (*model.Device, error) {
	return r.findOne(ctx, bson.M{"device_id": deviceID})
}

func (r *DeviceRepository) findOne(ctx context.Context, filter bson.M) (*model.Device, error) {
	var d model.Device
	if err := r.coll.FindOne(ctx, filter).Decode(&d); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, repository.ErrNotFound
		}
		return nil, err
	}
	return &d, nil
}

// List returns a filtered, sorted, paginated page of devices and the total
// count of documents matching the filter.
func (r *DeviceRepository) List(ctx context.Context, params repository.DeviceListParams) ([]model.Device, int64, error) {
	filter := buildDeviceFilter(params.Filter)

	total, err := r.coll.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	sortField := allowedDeviceSortFields[params.Sort.Field]
	if sortField == "" {
		sortField = "created_at"
	}
	order := int(repository.SortDesc)
	if params.Sort.Order == repository.SortAsc {
		order = int(repository.SortAsc)
	}

	limit := params.Limit
	if limit <= 0 {
		limit = 20
	}
	offset := params.Offset
	if offset < 0 {
		offset = 0
	}

	findOpts := options.Find().
		SetSort(bson.D{{Key: sortField, Value: order}}).
		SetSkip(offset).
		SetLimit(limit)

	cur, err := r.coll.Find(ctx, filter, findOpts)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = cur.Close(ctx) }()

	devices := make([]model.Device, 0, limit)
	if err := cur.All(ctx, &devices); err != nil {
		return nil, 0, err
	}
	return devices, total, nil
}

// Update applies fields to the device identified by id and returns the updated
// document. updated_at is always refreshed.
func (r *DeviceRepository) Update(ctx context.Context, id bson.ObjectID, fields bson.M) (*model.Device, error) {
	if len(fields) == 0 {
		// Nothing to change; return the current document.
		return r.GetByID(ctx, id)
	}
	fields["updated_at"] = time.Now().UTC()

	opt := options.FindOneAndUpdate().SetReturnDocument(options.After)
	var d model.Device
	err := r.coll.FindOneAndUpdate(ctx, bson.M{"_id": id}, bson.M{"$set": fields}, opt).Decode(&d)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, repository.ErrNotFound
		}
		return nil, mapWriteError(err)
	}
	return &d, nil
}

// Delete removes a device by id.
func (r *DeviceRepository) Delete(ctx context.Context, id bson.ObjectID) error {
	res, err := r.coll.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return repository.ErrNotFound
	}
	return nil
}

// BulkCreate inserts many devices with an unordered write so a single duplicate
// does not abort the whole batch. The returned count reflects how many were
// actually inserted.
func (r *DeviceRepository) BulkCreate(ctx context.Context, devices []model.Device) (int, error) {
	if len(devices) == 0 {
		return 0, nil
	}
	now := time.Now().UTC()
	docs := make([]any, 0, len(devices))
	for i := range devices {
		d := devices[i]
		d.CreatedAt = now
		d.UpdatedAt = now
		if d.Status == "" {
			d.Status = model.DeviceStatusOffline
		}
		docs = append(docs, d)
	}

	res, err := r.coll.InsertMany(ctx, docs, options.InsertMany().SetOrdered(false))
	if res != nil {
		// On a partial failure InsertMany still reports the documents it managed
		// to insert.
		if err != nil && mongo.IsDuplicateKeyError(err) {
			return len(res.InsertedIDs), repository.ErrConflict
		}
		if err == nil {
			return len(res.InsertedIDs), nil
		}
	}
	if err != nil {
		return 0, mapWriteError(err)
	}
	return 0, nil
}

// buildDeviceFilter converts a typed DeviceFilter into a BSON query document.
// Every value is bound through typed fields, so no caller-supplied string ever
// reaches Mongo as an operator or raw query — this is the NoSQL-injection guard.
func buildDeviceFilter(f repository.DeviceFilter) bson.M {
	query := bson.M{}
	if f.Status != nil {
		query["status"] = *f.Status
	}
	if f.Type != nil {
		query["type"] = *f.Type
	}
	if f.GroupID != nil {
		query["group_id"] = *f.GroupID
	}
	if f.Enabled != nil {
		query["enabled"] = *f.Enabled
	}
	if len(f.Tags) > 0 {
		query["tags"] = bson.M{"$all": f.Tags}
	}
	if f.Search != "" {
		// Escape the user input so it is matched literally, never interpreted as
		// a regular expression.
		safe := regexp.QuoteMeta(f.Search)
		rx := bson.Regex{Pattern: safe, Options: "i"}
		query["$or"] = bson.A{
			bson.M{"name": rx},
			bson.M{"device_id": rx},
		}
	}
	return query
}

// mapWriteError translates driver-level write errors into repository sentinels.
func mapWriteError(err error) error {
	if err == nil {
		return nil
	}
	if mongo.IsDuplicateKeyError(err) {
		return repository.ErrConflict
	}
	return err
}
