package service

import (
	"context"
	"errors"
	"testing"

	"github.com/kangana1024/showkhun-workshop/backend/internal/model"
	"github.com/kangana1024/showkhun-workshop/backend/internal/repository"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// mockDeviceRepo is a hand-rolled mock of repository.DeviceRepository. Each
// method delegates to a function field so individual tests can program exactly
// the behaviour they need without pulling in a mocking framework.
type mockDeviceRepo struct {
	createFn        func(ctx context.Context, d *model.Device) error
	getByIDFn       func(ctx context.Context, id bson.ObjectID) (*model.Device, error)
	getByDeviceIDFn func(ctx context.Context, deviceID string) (*model.Device, error)
	listFn          func(ctx context.Context, p repository.DeviceListParams) ([]model.Device, int64, error)
	updateFn        func(ctx context.Context, id bson.ObjectID, fields bson.M) (*model.Device, error)
	deleteFn        func(ctx context.Context, id bson.ObjectID) error
	bulkCreateFn    func(ctx context.Context, devices []model.Device) (int, error)
}

func (m *mockDeviceRepo) Create(ctx context.Context, d *model.Device) error {
	return m.createFn(ctx, d)
}
func (m *mockDeviceRepo) GetByID(ctx context.Context, id bson.ObjectID) (*model.Device, error) {
	return m.getByIDFn(ctx, id)
}
func (m *mockDeviceRepo) GetByDeviceID(ctx context.Context, deviceID string) (*model.Device, error) {
	return m.getByDeviceIDFn(ctx, deviceID)
}
func (m *mockDeviceRepo) List(ctx context.Context, p repository.DeviceListParams) ([]model.Device, int64, error) {
	return m.listFn(ctx, p)
}
func (m *mockDeviceRepo) Update(ctx context.Context, id bson.ObjectID, fields bson.M) (*model.Device, error) {
	return m.updateFn(ctx, id, fields)
}
func (m *mockDeviceRepo) Delete(ctx context.Context, id bson.ObjectID) error {
	return m.deleteFn(ctx, id)
}
func (m *mockDeviceRepo) BulkCreate(ctx context.Context, devices []model.Device) (int, error) {
	return m.bulkCreateFn(ctx, devices)
}

func boolPtr(b bool) *bool { return &b }

func TestDeviceService_Create(t *testing.T) {
	validHexID := bson.NewObjectID().Hex()

	tests := []struct {
		name       string
		req        model.CreateDeviceRequest
		repo       *mockDeviceRepo
		wantErr    error
		assertFunc func(t *testing.T, d *model.Device)
	}{
		{
			name: "success defaults enabled and offline status with token",
			req: model.CreateDeviceRequest{
				DeviceID: "sensor-001",
				Name:     "Sensor 1",
				Type:     model.DeviceTypeTemperatureHumidity,
			},
			repo: &mockDeviceRepo{
				createFn: func(_ context.Context, d *model.Device) error {
					d.ID = bson.NewObjectID()
					return nil
				},
			},
			assertFunc: func(t *testing.T, d *model.Device) {
				if !d.Enabled {
					t.Error("expected device to default to enabled")
				}
				if d.Status != model.DeviceStatusOffline {
					t.Errorf("status = %q, want offline", d.Status)
				}
				if len(d.Token) != 64 { // 32 random bytes hex-encoded
					t.Errorf("token length = %d, want 64", len(d.Token))
				}
			},
		},
		{
			name: "respects explicit enabled=false",
			req: model.CreateDeviceRequest{
				DeviceID: "sensor-002",
				Name:     "Sensor 2",
				Type:     model.DeviceTypeRelay,
				Enabled:  boolPtr(false),
			},
			repo: &mockDeviceRepo{
				createFn: func(_ context.Context, _ *model.Device) error { return nil },
			},
			assertFunc: func(t *testing.T, d *model.Device) {
				if d.Enabled {
					t.Error("expected device to be disabled")
				}
			},
		},
		{
			name: "parses valid group id",
			req: model.CreateDeviceRequest{
				DeviceID: "sensor-003",
				Name:     "Sensor 3",
				Type:     model.DeviceTypeGateway,
				GroupID:  validHexID,
			},
			repo: &mockDeviceRepo{
				createFn: func(_ context.Context, _ *model.Device) error { return nil },
			},
			assertFunc: func(t *testing.T, d *model.Device) {
				if d.GroupID == nil || d.GroupID.Hex() != validHexID {
					t.Errorf("group id = %v, want %s", d.GroupID, validHexID)
				}
			},
		},
		{
			name: "rejects malformed group id",
			req: model.CreateDeviceRequest{
				DeviceID: "sensor-004",
				Name:     "Sensor 4",
				Type:     model.DeviceTypeMotion,
				GroupID:  "not-a-valid-objectid",
			},
			repo:    &mockDeviceRepo{},
			wantErr: ErrInvalidInput,
		},
		{
			name: "maps duplicate device id to conflict",
			req: model.CreateDeviceRequest{
				DeviceID: "sensor-005",
				Name:     "Sensor 5",
				Type:     model.DeviceTypeMotion,
			},
			repo: &mockDeviceRepo{
				createFn: func(_ context.Context, _ *model.Device) error {
					return repository.ErrConflict
				},
			},
			wantErr: ErrConflict,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := NewDeviceService(tc.repo)
			d, err := svc.Create(context.Background(), tc.req)

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("err = %v, want %v", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tc.assertFunc != nil {
				tc.assertFunc(t, d)
			}
		})
	}
}

func TestDeviceService_GetByID(t *testing.T) {
	existing := bson.NewObjectID()

	tests := []struct {
		name    string
		id      string
		repo    *mockDeviceRepo
		wantErr error
	}{
		{
			name: "found",
			id:   existing.Hex(),
			repo: &mockDeviceRepo{
				getByIDFn: func(_ context.Context, id bson.ObjectID) (*model.Device, error) {
					return &model.Device{ID: id, DeviceID: "sensor-001"}, nil
				},
			},
		},
		{
			name:    "invalid id format",
			id:      "xyz",
			repo:    &mockDeviceRepo{},
			wantErr: ErrInvalidInput,
		},
		{
			name: "not found maps through",
			id:   bson.NewObjectID().Hex(),
			repo: &mockDeviceRepo{
				getByIDFn: func(_ context.Context, _ bson.ObjectID) (*model.Device, error) {
					return nil, repository.ErrNotFound
				},
			},
			wantErr: ErrNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := NewDeviceService(tc.repo)
			_, err := svc.GetByID(context.Background(), tc.id)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("err = %v, want %v", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestDeviceService_Update(t *testing.T) {
	id := bson.NewObjectID()
	newName := "Renamed"
	emptyGroup := ""
	validGroup := bson.NewObjectID().Hex()
	badGroup := "nope"

	tests := []struct {
		name               string
		id                 string
		req                model.UpdateDeviceRequest
		repo               *mockDeviceRepo
		wantErr            error
		wantFieldsContains []string
	}{
		{
			name: "sets only provided fields",
			id:   id.Hex(),
			req:  model.UpdateDeviceRequest{Name: &newName},
			repo: &mockDeviceRepo{
				updateFn: func(_ context.Context, _ bson.ObjectID, fields bson.M) (*model.Device, error) {
					if _, ok := fields["name"]; !ok {
						t.Error("expected name in update fields")
					}
					if _, ok := fields["status"]; ok {
						t.Error("did not expect status in update fields")
					}
					return &model.Device{ID: id, Name: newName}, nil
				},
			},
			wantFieldsContains: []string{"name"},
		},
		{
			name: "clears group when empty string given",
			id:   id.Hex(),
			req:  model.UpdateDeviceRequest{GroupID: &emptyGroup},
			repo: &mockDeviceRepo{
				updateFn: func(_ context.Context, _ bson.ObjectID, fields bson.M) (*model.Device, error) {
					v, ok := fields["group_id"]
					if !ok || v != nil {
						t.Errorf("group_id = %v (ok=%v), want nil", v, ok)
					}
					return &model.Device{ID: id}, nil
				},
			},
		},
		{
			name: "parses valid group id",
			id:   id.Hex(),
			req:  model.UpdateDeviceRequest{GroupID: &validGroup},
			repo: &mockDeviceRepo{
				updateFn: func(_ context.Context, _ bson.ObjectID, fields bson.M) (*model.Device, error) {
					if _, ok := fields["group_id"].(bson.ObjectID); !ok {
						t.Errorf("group_id type = %T, want bson.ObjectID", fields["group_id"])
					}
					return &model.Device{ID: id}, nil
				},
			},
		},
		{
			name:    "rejects malformed group id",
			id:      id.Hex(),
			req:     model.UpdateDeviceRequest{GroupID: &badGroup},
			repo:    &mockDeviceRepo{},
			wantErr: ErrInvalidInput,
		},
		{
			name:    "rejects malformed device id",
			id:      "bad",
			req:     model.UpdateDeviceRequest{Name: &newName},
			repo:    &mockDeviceRepo{},
			wantErr: ErrInvalidInput,
		},
		{
			name: "not found maps through",
			id:   id.Hex(),
			req:  model.UpdateDeviceRequest{Name: &newName},
			repo: &mockDeviceRepo{
				updateFn: func(_ context.Context, _ bson.ObjectID, _ bson.M) (*model.Device, error) {
					return nil, repository.ErrNotFound
				},
			},
			wantErr: ErrNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := NewDeviceService(tc.repo)
			_, err := svc.Update(context.Background(), tc.id, tc.req)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("err = %v, want %v", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestDeviceService_List(t *testing.T) {
	status := model.DeviceStatusOnline

	tests := []struct {
		name      string
		params    ListParams
		repo      *mockDeviceRepo
		wantTotal int64
		wantErr   error
	}{
		{
			name:   "passes typed filter to repo",
			params: ListParams{Status: &status, Limit: 10, Offset: 0, SortField: "name", SortOrder: repository.SortAsc},
			repo: &mockDeviceRepo{
				listFn: func(_ context.Context, p repository.DeviceListParams) ([]model.Device, int64, error) {
					if p.Filter.Status == nil || *p.Filter.Status != model.DeviceStatusOnline {
						t.Errorf("filter status = %v, want online", p.Filter.Status)
					}
					if p.Limit != 10 {
						t.Errorf("limit = %d, want 10", p.Limit)
					}
					return []model.Device{{DeviceID: "a"}, {DeviceID: "b"}}, 2, nil
				},
			},
			wantTotal: 2,
		},
		{
			name:    "rejects malformed group id filter",
			params:  ListParams{GroupID: "bad", Limit: 10},
			repo:    &mockDeviceRepo{},
			wantErr: ErrInvalidInput,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := NewDeviceService(tc.repo)
			_, total, err := svc.List(context.Background(), tc.params)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("err = %v, want %v", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if total != tc.wantTotal {
				t.Errorf("total = %d, want %d", total, tc.wantTotal)
			}
		})
	}
}

func TestDeviceService_Delete(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		repo    *mockDeviceRepo
		wantErr error
	}{
		{
			name: "success",
			id:   bson.NewObjectID().Hex(),
			repo: &mockDeviceRepo{
				deleteFn: func(_ context.Context, _ bson.ObjectID) error { return nil },
			},
		},
		{
			name:    "invalid id",
			id:      "bad",
			repo:    &mockDeviceRepo{},
			wantErr: ErrInvalidInput,
		},
		{
			name: "not found",
			id:   bson.NewObjectID().Hex(),
			repo: &mockDeviceRepo{
				deleteFn: func(_ context.Context, _ bson.ObjectID) error { return repository.ErrNotFound },
			},
			wantErr: ErrNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := NewDeviceService(tc.repo)
			err := svc.Delete(context.Background(), tc.id)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("err = %v, want %v", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestDeviceService_BulkCreate(t *testing.T) {
	reqs := []model.CreateDeviceRequest{
		{DeviceID: "a", Name: "A", Type: model.DeviceTypeMotion},
		{DeviceID: "b", Name: "B", Type: model.DeviceTypeMotion},
	}

	tests := []struct {
		name         string
		reqs         []model.CreateDeviceRequest
		repo         *mockDeviceRepo
		wantInserted int
		wantErr      error
	}{
		{
			name: "all inserted",
			reqs: reqs,
			repo: &mockDeviceRepo{
				bulkCreateFn: func(_ context.Context, devices []model.Device) (int, error) {
					if len(devices) != 2 {
						t.Errorf("got %d devices, want 2", len(devices))
					}
					for _, d := range devices {
						if len(d.Token) != 64 {
							t.Errorf("token length = %d, want 64", len(d.Token))
						}
					}
					return len(devices), nil
				},
			},
			wantInserted: 2,
		},
		{
			name: "partial conflict reports inserted count and conflict error",
			reqs: reqs,
			repo: &mockDeviceRepo{
				bulkCreateFn: func(_ context.Context, _ []model.Device) (int, error) {
					return 1, repository.ErrConflict
				},
			},
			wantInserted: 1,
			wantErr:      ErrConflict,
		},
		{
			name: "invalid group id aborts before repo call",
			reqs: []model.CreateDeviceRequest{{DeviceID: "a", Name: "A", Type: model.DeviceTypeMotion, GroupID: "bad"}},
			repo: &mockDeviceRepo{
				bulkCreateFn: func(_ context.Context, _ []model.Device) (int, error) {
					t.Fatal("repo should not be called on invalid input")
					return 0, nil
				},
			},
			wantErr: ErrInvalidInput,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := NewDeviceService(tc.repo)
			inserted, err := svc.BulkCreate(context.Background(), tc.reqs)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("err = %v, want %v", err, tc.wantErr)
				}
			} else if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if inserted != tc.wantInserted {
				t.Errorf("inserted = %d, want %d", inserted, tc.wantInserted)
			}
		})
	}
}
