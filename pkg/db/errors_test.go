package db

import (
	"errors"
	"fmt"
	"testing"
)

func TestParseConstraintError_UniqueConstraint(t *testing.T) {
	tests := []struct {
		errMsg      string
		wantCount   int
		wantField   string
		wantMessage string
		wantNil     bool
	}{
		{
			errMsg:      "UNIQUE constraint failed: users.username",
			wantCount:   1,
			wantField:   "username",
			wantMessage: "username is already taken",
		},
		{
			errMsg:      "UNIQUE constraint failed: users.email",
			wantCount:   1,
			wantField:   "email",
			wantMessage: "email is already taken",
		},
		{
			errMsg:      "UNIQUE constraint failed: zones.name",
			wantCount:   1,
			wantField:   "name",
			wantMessage: "name is already taken",
		},
		{
			errMsg:  "some other error",
			wantNil: true,
		},
		{
			errMsg:  "",
			wantNil: true,
		},
		// Edge case: trailing artifact (constraint reference number)
		{
			errMsg:      "UNIQUE constraint failed: users.email (2067)",
			wantCount:   1,
			wantField:   "email",
			wantMessage: "email is already taken",
		},
		// Edge case: multiple comma-separated fields
		{
			errMsg:      "UNIQUE constraint failed: users.username, users.email",
			wantCount:   2,
			wantField:   "username",
			wantMessage: "username is already taken",
		},
	}

	for _, tt := range tests {
		err := fmt.Errorf("%s", tt.errMsg)
		fes := ParseConstraintError(err)

		if tt.wantNil {
			if fes != nil {
				t.Errorf("ParseConstraintError(%q) expected nil, got %v", tt.errMsg, fes)
			}
			continue
		}

		if fes == nil {
			t.Errorf("ParseConstraintError(%q) expected non-nil", tt.errMsg)
			continue
		}

		if len(fes) != tt.wantCount {
			t.Errorf("ParseConstraintError(%q) count = %d, want %d", tt.errMsg, len(fes), tt.wantCount)
			continue
		}

		if fes[0].Field != tt.wantField {
			t.Errorf("ParseConstraintError(%q)[0].Field = %q, want %q", tt.errMsg, fes[0].Field, tt.wantField)
		}
		if fes[0].Message != tt.wantMessage {
			t.Errorf("ParseConstraintError(%q)[0].Message = %q, want %q", tt.errMsg, fes[0].Message, tt.wantMessage)
		}
	}
}

func TestParseConstraintError_MultipleFields(t *testing.T) {
	err := fmt.Errorf("UNIQUE constraint failed: users.username, users.email")
	fes := ParseConstraintError(err)

	if len(fes) != 2 {
		t.Fatalf("expected 2 field errors, got %d", len(fes))
	}
	if fes[0].Field != "username" {
		t.Errorf("expected username, got %s", fes[0].Field)
	}
	if fes[1].Field != "email" {
		t.Errorf("expected email, got %s", fes[1].Field)
	}
}

func TestCleanColumnName(t *testing.T) {
	tests := []struct {
		raw  string
		want string
	}{
		{"users.email", "email"},
		{" email", "email"},
		{"email (2067)", "email"},
		{"email", "email"},
		{"zones.name ", "name"},
		{"username", "username"},
	}

	for _, tt := range tests {
		got := cleanColumnName(tt.raw)
		if got != tt.want {
			t.Errorf("cleanColumnName(%q) = %q, want %q", tt.raw, got, tt.want)
		}
	}
}

func TestParseConstraintError_Nil(t *testing.T) {
	fes := ParseConstraintError(nil)
	if fes != nil {
		t.Error("expected nil for nil error")
	}
}

func TestIsFieldError(t *testing.T) {
	fe := &FieldError{Field: "name", Message: "name is already taken"}
	err := fmt.Errorf("wrapped: %w", fe)

	got := IsFieldError(err)
	if got == nil {
		t.Fatal("IsFieldError should find wrapped FieldError")
	}
	if got.Field != "name" {
		t.Errorf("expected field name, got %s", got.Field)
	}

	plainErr := errors.New("plain error")
	got2 := IsFieldError(plainErr)
	if got2 != nil {
		t.Error("IsFieldError should return nil for plain error")
	}
}

func TestFieldError_Unwrap(t *testing.T) {
	inner := errors.New("inner")
	fe := &FieldError{Field: "x", Message: "msg", Err: inner}

	if !errors.Is(fe, inner) {
		t.Error("errors.Is should find inner error via Unwrap")
	}
}
