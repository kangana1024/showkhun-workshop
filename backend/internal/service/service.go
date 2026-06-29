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

	// ErrUnauthorized indicates failed authentication (bad credentials or an
	// invalid/expired token). The message handlers surface is intentionally
	// generic to avoid user enumeration.
	ErrUnauthorized = errors.New("service: unauthorized")

	// ErrLockedOut indicates the account is temporarily locked after too many
	// failed login attempts.
	ErrLockedOut = errors.New("service: account temporarily locked")

	// ErrForbidden indicates the authenticated principal lacks permission for the
	// requested operation.
	ErrForbidden = errors.New("service: forbidden")
)
