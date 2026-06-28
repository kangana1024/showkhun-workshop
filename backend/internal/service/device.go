package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/kangana1024/showkhun-workshop/backend/internal/model"
	"github.com/kangana1024/showkhun-workshop/backend/internal/repository"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// DeviceService implements device-related business logic on top of a
// repository.DeviceRepository.
type DeviceService struct {
	repo repository.DeviceRepository
}

// NewDeviceService constructs a DeviceService bound to the given repository.
func NewDeviceService(repo repository.DeviceRepository) *DeviceService {
	return &DeviceService{repo: repo}
}

// ListParams is the transport-agnostic input to List. The handler translates
// query parameters into this struct after validating them.
type ListParams struct {
	Status    *model.DeviceStatus
	Type      *model.DeviceType
	GroupID   string
	Enabled   *bool
	Tags      []string
	Search    string
	SortField string
	SortOrder repository.SortOrder
	Limit     int64
	Offset    int64
}

// Create registers a new device from a validated request.
func (s *DeviceService) Create(ctx context.Context, req model.CreateDeviceRequest) (*model.Device, error) {
	d := &model.Device{
		DeviceID:    req.DeviceID,
		Name:        req.Name,
		Description: req.Description,
		Type:        req.Type,
		Status:      model.DeviceStatusOffline,
		Location:    req.Location,
		Tags:        req.Tags,
		Enabled:     true,
	}
	if req.Enabled != nil {
		d.Enabled = *req.Enabled
	}
	if req.GroupID != "" {
		gid, err := bson.ObjectIDFromHex(req.GroupID)
		if err != nil {
			return nil, fmt.Errorf("%w: group_id is not a valid id", ErrInvalidInput)
		}
		d.GroupID = &gid
	}

	// Issue an ingestion token the device uses to authenticate later.
	token, err := newDeviceToken()
	if err != nil {
		return nil, err
	}
	d.Token = token

	if err := s.repo.Create(ctx, d); err != nil {
		return nil, mapRepoError(err)
	}
	return d, nil
}

// GetByID returns a single device by its ObjectID hex string.
func (s *DeviceService) GetByID(ctx context.Context, id string) (*model.Device, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("%w: id is not a valid id", ErrInvalidInput)
	}
	d, err := s.repo.GetByID(ctx, oid)
	if err != nil {
		return nil, mapRepoError(err)
	}
	return d, nil
}

// List returns a page of devices matching params plus the total match count.
func (s *DeviceService) List(ctx context.Context, p ListParams) ([]model.Device, int64, error) {
	filter := repository.DeviceFilter{
		Status:  p.Status,
		Type:    p.Type,
		Enabled: p.Enabled,
		Tags:    p.Tags,
		Search:  p.Search,
	}
	if p.GroupID != "" {
		gid, err := bson.ObjectIDFromHex(p.GroupID)
		if err != nil {
			return nil, 0, fmt.Errorf("%w: group_id is not a valid id", ErrInvalidInput)
		}
		filter.GroupID = &gid
	}

	devices, total, err := s.repo.List(ctx, repository.DeviceListParams{
		Filter: filter,
		Sort:   repository.DeviceSort{Field: p.SortField, Order: p.SortOrder},
		Limit:  p.Limit,
		Offset: p.Offset,
	})
	if err != nil {
		return nil, 0, mapRepoError(err)
	}
	return devices, total, nil
}

// Update applies a validated update request to an existing device and returns
// the updated document.
func (s *DeviceService) Update(ctx context.Context, id string, req model.UpdateDeviceRequest) (*model.Device, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("%w: id is not a valid id", ErrInvalidInput)
	}

	fields := bson.M{}
	if req.Name != nil {
		fields["name"] = *req.Name
	}
	if req.Description != nil {
		fields["description"] = *req.Description
	}
	if req.Type != nil {
		fields["type"] = *req.Type
	}
	if req.Status != nil {
		fields["status"] = *req.Status
	}
	if req.GroupID != nil {
		if *req.GroupID == "" {
			fields["group_id"] = nil
		} else {
			gid, err := bson.ObjectIDFromHex(*req.GroupID)
			if err != nil {
				return nil, fmt.Errorf("%w: group_id is not a valid id", ErrInvalidInput)
			}
			fields["group_id"] = gid
		}
	}
	if req.Location != nil {
		fields["location"] = req.Location
	}
	if req.Tags != nil {
		fields["tags"] = *req.Tags
	}
	if req.Enabled != nil {
		fields["enabled"] = *req.Enabled
	}

	d, err := s.repo.Update(ctx, oid, fields)
	if err != nil {
		return nil, mapRepoError(err)
	}
	return d, nil
}

// UpdateStatus is a focused helper for the device status endpoint.
func (s *DeviceService) UpdateStatus(ctx context.Context, id string, status model.DeviceStatus) (*model.Device, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("%w: id is not a valid id", ErrInvalidInput)
	}
	d, err := s.repo.Update(ctx, oid, bson.M{"status": status})
	if err != nil {
		return nil, mapRepoError(err)
	}
	return d, nil
}

// Delete removes a device by its ObjectID hex string.
func (s *DeviceService) Delete(ctx context.Context, id string) error {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("%w: id is not a valid id", ErrInvalidInput)
	}
	if err := s.repo.Delete(ctx, oid); err != nil {
		return mapRepoError(err)
	}
	return nil
}

// BulkCreate registers many devices at once and returns the number inserted.
// A duplicate device_id within the batch is tolerated: the conflicting document
// is skipped rather than aborting the whole operation.
func (s *DeviceService) BulkCreate(ctx context.Context, reqs []model.CreateDeviceRequest) (int, error) {
	devices := make([]model.Device, 0, len(reqs))
	for _, req := range reqs {
		d := model.Device{
			DeviceID:    req.DeviceID,
			Name:        req.Name,
			Description: req.Description,
			Type:        req.Type,
			Status:      model.DeviceStatusOffline,
			Location:    req.Location,
			Tags:        req.Tags,
			Enabled:     true,
		}
		if req.Enabled != nil {
			d.Enabled = *req.Enabled
		}
		if req.GroupID != "" {
			gid, err := bson.ObjectIDFromHex(req.GroupID)
			if err != nil {
				return 0, fmt.Errorf("%w: group_id %q is not a valid id", ErrInvalidInput, req.GroupID)
			}
			d.GroupID = &gid
		}
		token, err := newDeviceToken()
		if err != nil {
			return 0, err
		}
		d.Token = token
		devices = append(devices, d)
	}

	inserted, err := s.repo.BulkCreate(ctx, devices)
	if err != nil {
		// A partial conflict is not fatal — report how many landed.
		if errors.Is(err, repository.ErrConflict) {
			return inserted, ErrConflict
		}
		return inserted, mapRepoError(err)
	}
	return inserted, nil
}

// newDeviceToken returns a cryptographically random 32-byte hex token.
func newDeviceToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate device token: %w", err)
	}
	return hex.EncodeToString(b), nil
}

// mapRepoError translates repository sentinels into service sentinels so the
// transport layer depends only on the service package.
func mapRepoError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, repository.ErrNotFound):
		return ErrNotFound
	case errors.Is(err, repository.ErrConflict):
		return ErrConflict
	default:
		return err
	}
}
