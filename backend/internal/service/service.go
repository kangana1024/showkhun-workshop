// Package service holds the application's business logic. Services depend only
// on repository interfaces (not concrete databases), so they are unit-testable
// with mocks and free of transport concerns.
package service

import "errors"

// Sentinel errors returned by services. Handlers map these to HTTP statuses.
var (
	// ErrNotFound indicates the requested resource does not exist.
	ErrNotFound = errors.New("service: resource not found")

	// ErrConflict indicates a uniqueness violation (e.g. duplicate device_id).
	ErrConflict = errors.New("service: resource already exists")

	// ErrInvalidInput indicates semantically invalid input that passed struct
	// validation but failed a business rule (e.g. a malformed ObjectID).
	ErrInvalidInput = errors.New("service: invalid input")
)
