package db

import (
	"errors"
	"strings"
	"unicode"
)

// FieldError is an error that maps to a specific field validation failure.
// Handlers can use this to return field-level JSend Fail responses.
type FieldError struct {
	Field   string
	Message string
	Err     error
}

func (e *FieldError) Error() string {
	return e.Message
}

func (e *FieldError) Unwrap() error {
	return e.Err
}

// ParseConstraintError checks if the error is a SQLite unique constraint
// violation and extracts the field name(s). Returns FieldErrors if found,
// or nil if the error is not a recognized constraint violation.
//
// SQLite format examples:
//
//	UNIQUE constraint failed: users.email
//	UNIQUE constraint failed: users.username, users.email
//	UNIQUE constraint failed: users.email (2067)
func ParseConstraintError(err error) []*FieldError {
	if err == nil {
		return nil
	}

	msg := err.Error()

	const prefix = "UNIQUE constraint failed:"
	idx := strings.Index(msg, prefix)
	if idx < 0 {
		return nil
	}

	// Extract everything after the prefix
	colPart := strings.TrimSpace(msg[idx+len(prefix):])

	// Split by comma for multiple columns
	rawFields := strings.Split(colPart, ",")

	var errors []*FieldError
	for _, raw := range rawFields {
		field := cleanColumnName(strings.TrimSpace(raw))
		if field == "" {
			continue
		}

		errors = append(errors, &FieldError{
			Field:   field,
			Message: field + " is already taken",
			Err:     err,
		})
	}

	return errors
}

// cleanColumnName strips the table prefix and any trailing non-identifier
// characters from a column reference like "users.email" or "users.email (2067)".
func cleanColumnName(raw string) string {
	// Strip "table." prefix if present
	if dotIdx := strings.LastIndex(raw, "."); dotIdx >= 0 {
		raw = raw[dotIdx+1:]
	}

	// Trim leading/trailing whitespace
	raw = strings.TrimSpace(raw)

	// Keep only leading [a-zA-Z0-9_] characters — stops at first
	// non-identifier character like space, paren, comma, etc.
	var result strings.Builder
	for _, r := range raw {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' {
			result.WriteRune(r)
		} else {
			break
		}
	}

	return result.String()
}

// IsFieldError checks if an error is or wraps a FieldError, and returns it.
func IsFieldError(err error) *FieldError {
	if fe, ok := errors.AsType[*FieldError](err); ok {
		return fe
	}
	return nil
}
