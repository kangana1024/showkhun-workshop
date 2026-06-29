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

// UserRepository is the MongoDB-backed implementation of
// repository.UserRepository.
type UserRepository struct {
	coll *mongo.Collection
}

var _ repository.UserRepository = (*UserRepository)(nil)

// NewUserRepository binds a repository to the users collection of db.
func NewUserRepository(db *mongo.Database) *UserRepository {
	return &UserRepository{coll: db.Collection(model.User{}.CollectionName())}
}

// EnsureIndexes creates the unique indexes the users collection relies on. Email
// and username are each unique so duplicate accounts are rejected at the storage
// layer regardless of any race in the service.
func (r *UserRepository) EnsureIndexes(ctx context.Context) error {
	models := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "email", Value: 1}},
			Options: options.Index().SetUnique(true).SetName("uniq_email"),
		},
		{
			Keys:    bson.D{{Key: "username", Value: 1}},
			Options: options.Index().SetUnique(true).SetName("uniq_username"),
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

// Create inserts a new user, stamping timestamps and populating its ID.
func (r *UserRepository) Create(ctx context.Context, u *model.User) error {
	now := time.Now().UTC()
	u.CreatedAt = now
	u.UpdatedAt = now
	res, err := r.coll.InsertOne(ctx, u)
	if err != nil {
		return mapWriteError(err)
	}
	if oid, ok := res.InsertedID.(bson.ObjectID); ok {
		u.ID = oid
	}
	return nil
}

// GetByID fetches a user by ObjectID.
func (r *UserRepository) GetByID(ctx context.Context, id bson.ObjectID) (*model.User, error) {
	return r.findOne(ctx, bson.M{"_id": id})
}

// GetByEmail fetches a user by email.
func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	return r.findOne(ctx, bson.M{"email": email})
}

func (r *UserRepository) findOne(ctx context.Context, filter bson.M) (*model.User, error) {
	var u model.User
	if err := r.coll.FindOne(ctx, filter).Decode(&u); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, repository.ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}

// List returns a filtered, paginated page of users and the total count.
func (r *UserRepository) List(ctx context.Context, params repository.UserListParams) ([]model.User, int64, error) {
	filter := buildUserFilter(params.Filter)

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

	users := make([]model.User, 0, limit)
	if err := cur.All(ctx, &users); err != nil {
		return nil, 0, err
	}
	return users, total, nil
}

// Update applies fields to the user identified by id and returns the updated
// document. updated_at is always refreshed.
func (r *UserRepository) Update(ctx context.Context, id bson.ObjectID, fields bson.M) (*model.User, error) {
	if len(fields) == 0 {
		return r.GetByID(ctx, id)
	}
	fields["updated_at"] = time.Now().UTC()

	opt := options.FindOneAndUpdate().SetReturnDocument(options.After)
	var u model.User
	err := r.coll.FindOneAndUpdate(ctx, bson.M{"_id": id}, bson.M{"$set": fields}, opt).Decode(&u)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, repository.ErrNotFound
		}
		return nil, mapWriteError(err)
	}
	return &u, nil
}

// SetRefreshTokenHash records the hash of the current refresh token's jti,
// replacing any previous value (token rotation).
func (r *UserRepository) SetRefreshTokenHash(ctx context.Context, id bson.ObjectID, hash string) (*model.User, error) {
	return r.Update(ctx, id, bson.M{"refresh_token_hash": hash})
}

// BumpTokenVersion atomically increments token_version and clears the stored
// refresh-token hash, revoking every outstanding refresh token for the account.
// It returns the new token_version.
func (r *UserRepository) BumpTokenVersion(ctx context.Context, id bson.ObjectID) (int, error) {
	update := bson.M{
		"$inc": bson.M{"token_version": 1},
		"$set": bson.M{"refresh_token_hash": "", "updated_at": time.Now().UTC()},
	}
	opt := options.FindOneAndUpdate().SetReturnDocument(options.After)
	var u model.User
	if err := r.coll.FindOneAndUpdate(ctx, bson.M{"_id": id}, update, opt).Decode(&u); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return 0, repository.ErrNotFound
		}
		return 0, mapWriteError(err)
	}
	return u.TokenVersion, nil
}

// Delete removes a user by id.
func (r *UserRepository) Delete(ctx context.Context, id bson.ObjectID) error {
	res, err := r.coll.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return repository.ErrNotFound
	}
	return nil
}

// Count returns the total number of user documents.
func (r *UserRepository) Count(ctx context.Context) (int64, error) {
	return r.coll.CountDocuments(ctx, bson.M{})
}

// buildUserFilter converts a typed filter into a BSON query document. Every
// value is bound through typed fields — the NoSQL-injection guard.
func buildUserFilter(f repository.UserFilter) bson.M {
	query := bson.M{}
	if f.Role != nil {
		query["role"] = *f.Role
	}
	if f.IsActive != nil {
		query["is_active"] = *f.IsActive
	}
	return query
}
