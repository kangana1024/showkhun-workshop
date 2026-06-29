// Package repository defines the persistence interfaces used by the service
// layer. Concrete implementations (e.g. the MongoDB-backed one) live in
// sub-packages so the rest of the application depends only on these interfaces,
// which keeps business logic decoupled from the database and makes it trivially
// mockable in tests.
package repository

import "errors"

// Sentinel errors returned by repository implementations. The service layer
// inspects these with errors.Is to map them to the appropriate HTTP status.
var (
	// ErrNotFound is returned when a requested document does not exist.
	ErrNotFound = errors.New("repository: document not found")

	// ErrConflict is returned when a write violates a unique constraint, e.g. a
	// duplicate device_id.
	ErrConflict = errors.New("repository: document already exists")
)

// SortOrder expresses an ascending or descending sort direction.
type SortOrder int

// Sort directions.
const (
	SortAsc  SortOrder = 1
	SortDesc SortOrder = -1
)
