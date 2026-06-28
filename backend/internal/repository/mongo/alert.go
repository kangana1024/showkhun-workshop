package mongo

import (
	"context"
	"errors"
	"time"

	"github.com/kangana1024/showkhun-workshop/backend/internal/model"
	"github.com/kangana1024/showkhun-workshop/backend/internal/repository"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// AlertRuleRepository is the MongoDB-backed implementation of
// repository.AlertRuleRepository.
type AlertRuleRepository struct {
	coll *mongo.Collection
}

var _ repository.AlertRuleRepository = (*AlertRuleRepository)(nil)

// NewAlertRuleRepository binds a repository to the alert_rules collection.
func NewAlertRuleRepository(db *mongo.Database) *AlertRuleRepository {
	return &AlertRuleRepository{coll: db.Collection(model.AlertRule{}.CollectionName())}
}

// EnsureIndexes creates the indexes the alert_rules collection relies on.
func (r *AlertRuleRepository) EnsureIndexes(ctx context.Context) error {
	models := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "enabled", Value: 1}, {Key: "device_id", Value: 1}},
			Options: options.Index().SetName("enabled_device"),
		},
		{
			Keys:    bson.D{{Key: "type", Value: 1}},
			Options: options.Index().SetName("type"),
		},
	}
	if _, err := r.coll.Indexes().CreateMany(ctx, models); err != nil {
		return mapWriteError(err)
	}
	return nil
}

// Create inserts a new rule, stamping timestamps and populating its ID.
func (r *AlertRuleRepository) Create(ctx context.Context, rule *model.AlertRule) error {
	now := time.Now().UTC()
	rule.CreatedAt = now
	rule.UpdatedAt = now
	res, err := r.coll.InsertOne(ctx, rule)
	if err != nil {
		return mapWriteError(err)
	}
	if oid, ok := res.InsertedID.(bson.ObjectID); ok {
		rule.ID = oid
	}
	return nil
}

// GetByID fetches a rule by ObjectID.
func (r *AlertRuleRepository) GetByID(ctx context.Context, id bson.ObjectID) (*model.AlertRule, error) {
	var rule model.AlertRule
	if err := r.coll.FindOne(ctx, bson.M{"_id": id}).Decode(&rule); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, repository.ErrNotFound
		}
		return nil, err
	}
	return &rule, nil
}

// List returns a filtered, paginated page of rules and the total count.
func (r *AlertRuleRepository) List(ctx context.Context, params repository.AlertRuleListParams) ([]model.AlertRule, int64, error) {
	filter := buildAlertRuleFilter(params.Filter)

	total, err := r.coll.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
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
		SetSort(bson.D{{Key: "created_at", Value: -1}}).
		SetSkip(offset).
		SetLimit(limit)

	cur, err := r.coll.Find(ctx, filter, findOpts)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = cur.Close(ctx) }()

	rules := make([]model.AlertRule, 0, limit)
	if err := cur.All(ctx, &rules); err != nil {
		return nil, 0, err
	}
	return rules, total, nil
}

// ListEnabledForDevice returns enabled rules scoped to deviceID plus enabled
// global rules (those with no device_id).
func (r *AlertRuleRepository) ListEnabledForDevice(ctx context.Context, deviceID string) ([]model.AlertRule, error) {
	filter := bson.M{
		"enabled": true,
		"$or": bson.A{
			bson.M{"device_id": deviceID},
			bson.M{"device_id": bson.M{"$in": bson.A{"", nil}}},
			bson.M{"device_id": bson.M{"$exists": false}},
		},
	}
	cur, err := r.coll.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer func() { _ = cur.Close(ctx) }()

	rules := make([]model.AlertRule, 0, 8)
	if err := cur.All(ctx, &rules); err != nil {
		return nil, err
	}
	return rules, nil
}

// Update applies fields to the rule identified by id and returns the updated doc.
func (r *AlertRuleRepository) Update(ctx context.Context, id bson.ObjectID, fields bson.M) (*model.AlertRule, error) {
	if len(fields) == 0 {
		return r.GetByID(ctx, id)
	}
	fields["updated_at"] = time.Now().UTC()

	opt := options.FindOneAndUpdate().SetReturnDocument(options.After)
	var rule model.AlertRule
	err := r.coll.FindOneAndUpdate(ctx, bson.M{"_id": id}, bson.M{"$set": fields}, opt).Decode(&rule)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, repository.ErrNotFound
		}
		return nil, mapWriteError(err)
	}
	return &rule, nil
}

// Delete removes a rule by id.
func (r *AlertRuleRepository) Delete(ctx context.Context, id bson.ObjectID) error {
	res, err := r.coll.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return repository.ErrNotFound
	}
	return nil
}

// buildAlertRuleFilter converts a typed filter into a BSON query document. Every
// value is bound through typed fields, so no caller string reaches Mongo as an
// operator — the NoSQL-injection guard.
func buildAlertRuleFilter(f repository.AlertRuleFilter) bson.M {
	query := bson.M{}
	if f.Enabled != nil {
		query["enabled"] = *f.Enabled
	}
	if f.Type != nil {
		query["type"] = *f.Type
	}
	if f.DeviceID != "" {
		query["device_id"] = f.DeviceID
	}
	return query
}

// AlertHistoryRepository is the MongoDB-backed implementation of
// repository.AlertHistoryRepository.
type AlertHistoryRepository struct {
	coll *mongo.Collection
}

var _ repository.AlertHistoryRepository = (*AlertHistoryRepository)(nil)

// NewAlertHistoryRepository binds a repository to the alert_history collection.
func NewAlertHistoryRepository(db *mongo.Database) *AlertHistoryRepository {
	return &AlertHistoryRepository{coll: db.Collection(model.AlertHistory{}.CollectionName())}
}

// EnsureIndexes creates the indexes the alert_history collection relies on,
// including the TTL index that purges expired alerts. The TTL index uses
// expireAfterSeconds=0 so each document is removed once its expires_at passes.
func (r *AlertHistoryRepository) EnsureIndexes(ctx context.Context) error {
	models := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "expires_at", Value: 1}},
			Options: options.Index().SetName("ttl_expires_at").SetExpireAfterSeconds(0),
		},
		{
			Keys:    bson.D{{Key: "rule_id", Value: 1}, {Key: "device_id", Value: 1}, {Key: "triggered_at", Value: -1}},
			Options: options.Index().SetName("rule_device_time"),
		},
		{
			Keys:    bson.D{{Key: "device_id", Value: 1}, {Key: "triggered_at", Value: -1}},
			Options: options.Index().SetName("device_time"),
		},
	}
	if _, err := r.coll.Indexes().CreateMany(ctx, models); err != nil {
		return mapWriteError(err)
	}
	return nil
}

// Insert records a single alert firing.
func (r *AlertHistoryRepository) Insert(ctx context.Context, h *model.AlertHistory) error {
	res, err := r.coll.InsertOne(ctx, h)
	if err != nil {
		return mapWriteError(err)
	}
	if oid, ok := res.InsertedID.(bson.ObjectID); ok {
		h.ID = oid
	}
	return nil
}

// LastTriggeredAt returns when the rule last fired for the device.
func (r *AlertHistoryRepository) LastTriggeredAt(ctx context.Context, ruleID bson.ObjectID, deviceID string) (time.Time, error) {
	opt := options.FindOne().
		SetSort(bson.D{{Key: "triggered_at", Value: -1}}).
		SetProjection(bson.M{"triggered_at": 1})

	var doc struct {
		TriggeredAt time.Time `bson:"triggered_at"`
	}
	err := r.coll.FindOne(ctx, bson.M{"rule_id": ruleID, "device_id": deviceID}, opt).Decode(&doc)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return time.Time{}, nil
		}
		return time.Time{}, err
	}
	return doc.TriggeredAt, nil
}

// List returns a filtered, paginated page of history and the total count.
func (r *AlertHistoryRepository) List(ctx context.Context, params repository.AlertHistoryListParams) ([]model.AlertHistory, int64, error) {
	filter := buildAlertHistoryFilter(params.Filter)

	total, err := r.coll.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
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
		SetSort(bson.D{{Key: "triggered_at", Value: -1}}).
		SetSkip(offset).
		SetLimit(limit)

	cur, err := r.coll.Find(ctx, filter, findOpts)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = cur.Close(ctx) }()

	history := make([]model.AlertHistory, 0, limit)
	if err := cur.All(ctx, &history); err != nil {
		return nil, 0, err
	}
	return history, total, nil
}

// buildAlertHistoryFilter converts a typed filter into a BSON query document.
func buildAlertHistoryFilter(f repository.AlertHistoryFilter) bson.M {
	query := bson.M{}
	if f.RuleID != nil {
		query["rule_id"] = *f.RuleID
	}
	if f.DeviceID != "" {
		query["device_id"] = f.DeviceID
	}
	if f.Severity != nil {
		query["severity"] = *f.Severity
	}
	return query
}
