// Package validate provides a process-wide configured validator and a helper to
// turn validation failures into a stable, field-keyed error map suitable for API
// responses.
package validate

import (
	"errors"
	"reflect"
	"regexp"
	"strings"
	"sync"

	"github.com/go-playground/validator/v10"
)

// alphanumDashRe matches identifiers made of letters, digits, hyphens and
// underscores — the safe character set we allow for human-readable device IDs.
var alphanumDashRe = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

var (
	once     sync.Once
	instance *validator.Validate
)

// Validator returns the shared, lazily-initialised validator instance. It is
// safe for concurrent use.
func Validator() *validator.Validate {
	once.Do(func() {
		v := validator.New(validator.WithRequiredStructEnabled())

		// Report errors using the json tag name so messages match the wire format.
		v.RegisterTagNameFunc(func(fld reflect.StructField) string {
			name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
			if name == "-" {
				return ""
			}
			return name
		})

		// Custom rule: identifiers limited to [A-Za-z0-9_-].
		_ = v.RegisterValidation("alphanumdash", func(fl validator.FieldLevel) bool {
			return alphanumDashRe.MatchString(fl.Field().String())
		})

		instance = v
	})
	return instance
}

// Struct validates s and, on failure, returns a *FieldErrors describing each
// offending field. A nil return means the value is valid.
func Struct(s any) error {
	if err := Validator().Struct(s); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			fe := make(FieldErrors, len(ve))
			for _, e := range ve {
				fe[e.Field()] = message(e)
			}
			return fe
		}
		return err
	}
	return nil
}

// FieldErrors maps a field name to a human-readable validation message.
type FieldErrors map[string]string

// Error implements the error interface.
func (f FieldErrors) Error() string {
	parts := make([]string, 0, len(f))
	for k, v := range f {
		parts = append(parts, k+": "+v)
	}
	return "validation failed: " + strings.Join(parts, "; ")
}

// message renders a friendly description for a single field error.
func message(e validator.FieldError) string {
	switch e.Tag() {
	case "required":
		return "is required"
	case "min":
		return "must be at least " + e.Param() + " characters or items"
	case "max":
		return "must be at most " + e.Param() + " characters or items"
	case "len":
		return "must be exactly " + e.Param() + " characters"
	case "oneof":
		return "must be one of: " + e.Param()
	case "hexadecimal":
		return "must be a hexadecimal string"
	case "alphanumdash":
		return "may contain only letters, digits, hyphens and underscores"
	case "email":
		return "must be a valid email address"
	default:
		return "is invalid"
	}
}
