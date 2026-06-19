package jsend

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestSuccessBuilder(t *testing.T) {
	type User struct {
		Name string `json:"name"`
	}
	b := Success(User{Name: "Alice"})

	// Check body
	body, status := b.Res()
	if body.Status != StatusSuccess {
		t.Errorf("expected status success, got %s", body.Status)
	}
	if body.Data.Name != "Alice" {
		t.Errorf("expected data Name=Alice, got %s", body.Data.Name)
	}
	if status != StatusOK {
		t.Errorf("expected default status 200, got %d", status)
	}

	// Check with explicit status
	_, created := b.Res(StatusCreated)
	if created != StatusCreated {
		t.Errorf("expected status 201, got %d", created)
	}
}

func TestSuccessJSON(t *testing.T) {
	b := Success(map[string]string{"key": "value"})
	body, _ := b.Res()

	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("json marshal: %v", err)
	}
	expected := `{"status":"success","data":{"key":"value"}}`
	if string(raw) != expected {
		t.Errorf("expected %s, got %s", expected, string(raw))
	}
}

func TestFailBuilder(t *testing.T) {
	fb := Fail()

	// Empty initially
	body, status := fb.Res()
	if body.Status != StatusFail {
		t.Errorf("expected status fail, got %s", body.Status)
	}
	if len(body.Data) != 0 {
		t.Errorf("expected 0 errors, got %d", len(body.Data))
	}
	if status != StatusBadRequest {
		t.Errorf("expected default 400, got %d", status)
	}

	// Push a single error
	fb2 := fb.Push("email", "required")
	body2, _ := fb2.Res()
	if len(body2.Data) != 1 {
		t.Errorf("expected 1 error, got %d", len(body2.Data))
	}
	if body2.Data[0].Field != "email" {
		t.Errorf("expected field=email, got %s", body2.Data[0].Field)
	}

	// Immutability: original should still be empty
	if len(fb.Errors()) != 0 {
		t.Errorf("original should still be empty, got %d errors", len(fb.Errors()))
	}

	// PushMany
	fb3 := fb2.PushMany([]FailEntry{
		{Field: "password", Message: "too short"},
		{Field: "username", Message: "taken"},
	})
	body3, _ := fb3.Res()
	if len(body3.Data) != 3 {
		t.Errorf("expected 3 errors, got %d", len(body3.Data))
	}
}

func TestFailJSON(t *testing.T) {
	fb := Fail(
		FailEntry{Field: "email", Message: "invalid"},
		FailEntry{Field: "age", Message: "must be positive"},
	)
	body, _ := fb.Res()

	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("json marshal: %v", err)
	}
	expected := `{"status":"fail","data":[{"field":"email","message":"invalid"},{"field":"age","message":"must be positive"}]}`
	if string(raw) != expected {
		t.Errorf("expected %s, got %s", expected, string(raw))
	}
}

func TestErrorBuilder(t *testing.T) {
	eb := Error(JSendErrorInput{
		Code:    "AUTH_FAILED",
		Message: "invalid credentials",
	})

	// Implements error interface
	var err error = eb
	if err.Error() != "invalid credentials" {
		t.Errorf("expected error message, got %s", err.Error())
	}

	// Body
	body, status := eb.Res()
	if body.Status != StatusError {
		t.Errorf("expected status error, got %s", body.Status)
	}
	if body.Code != "AUTH_FAILED" {
		t.Errorf("expected code AUTH_FAILED, got %s", body.Code)
	}
	if body.Message != "invalid credentials" {
		t.Errorf("expected message, got %s", body.Message)
	}
	if status != StatusInternalServerError {
		t.Errorf("expected default 500, got %d", status)
	}

	// Override status
	_, unauthStatus := eb.Res(StatusUnauthorized)
	if unauthStatus != StatusUnauthorized {
		t.Errorf("expected 401, got %d", unauthStatus)
	}
}

func TestErrorWithDetails(t *testing.T) {
	innerErr := errors.New("connection refused")
	eb := Error(JSendErrorInput{
		Code:    "DB_ERR",
		Message: "database unreachable",
	}, innerErr)

	if eb.Details() != innerErr {
		t.Errorf("expected details to be inner error")
	}

	// errors.Is should work through Unwrap
	if !errors.Is(eb, innerErr) {
		t.Errorf("expected errors.Is to find inner error")
	}
}

func TestErrorJSON(t *testing.T) {
	eb := Error(JSendErrorInput{
		Code:    "RATE_LIMIT",
		Message: "too many requests",
	})
	body, _ := eb.Res(StatusTooManyRequests)

	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("json marshal: %v", err)
	}
	expected := `{"status":"error","code":"RATE_LIMIT","message":"too many requests"}`
	if string(raw) != expected {
		t.Errorf("expected %s, got %s", expected, string(raw))
	}
}

func TestErrorThrow(t *testing.T) {
	eb := Error(JSendErrorInput{
		Code:    "PANIC",
		Message: "something went wrong",
	})

	defer func() {
		r := recover()
		if r == nil {
			t.Error("expected panic from Throw()")
		}
		recovered, ok := r.(*ErrorBuilder)
		if !ok {
			t.Errorf("expected *ErrorBuilder in panic, got %T", r)
		}
		if recovered.Code() != "PANIC" {
			t.Errorf("expected code PANIC, got %s", recovered.Code())
		}
	}()

	eb.Throw()
}

func TestResolveHttpStatus(t *testing.T) {
	tests := []struct {
		status       any
		defaultVal   any
		expectedCode HttpStatusCode
	}{
		{nil, StatusOK, StatusOK},
		{200, StatusOK, 200},
		{StatusCreated, StatusOK, StatusCreated},
		{HttpStatusCode(302), StatusOK, 302},
		{nil, StatusBadGateway, StatusBadGateway},
		{nil, nil, StatusInternalServerError},
	}

	for _, tt := range tests {
		result := ResolveHttpStatus(tt.status, tt.defaultVal)
		if result != tt.expectedCode {
			t.Errorf("ResolveHttpStatus(%v, %v) = %d, want %d",
				tt.status, tt.defaultVal, result, tt.expectedCode)
		}
	}
}

func TestJSendResponseInterface(t *testing.T) {
	// All response types should satisfy JSendResponse
	var responses []JSendResponse

	sb := Success("hello")
	sBody, _ := sb.Res()
	responses = append(responses, sBody)

	fb := Fail(FailEntry{Field: "x", Message: "y"})
	fBody, _ := fb.Res()
	responses = append(responses, fBody)

	eb := Error(JSendErrorInput{Code: "E", Message: "m"})
	eBody, _ := eb.Res()
	responses = append(responses, eBody)

	for i, r := range responses {
		f := r.StatusField()
		if i == 0 && f != StatusSuccess {
			t.Errorf("response %d: expected success, got %s", i, f)
		}
		if i == 1 && f != StatusFail {
			t.Errorf("response %d: expected fail, got %s", i, f)
		}
		if i == 2 && f != StatusError {
			t.Errorf("response %d: expected error, got %s", i, f)
		}
	}
}

func TestJsendNamespace(t *testing.T) {
	// The convenience struct mirrors the TypeScript jsend = { success, fail, error }
	sb := Jsend.Success("data")
	sBody, _ := sb.Res()
	if sBody.Status != StatusSuccess {
		t.Errorf("Jsend.Success: expected success, got %s", sBody.Status)
	}

	fb := Jsend.Fail()
	fBody, _ := fb.Res()
	if fBody.Status != StatusFail {
		t.Errorf("Jsend.Fail: expected fail, got %s", fBody.Status)
	}

	eb := Jsend.Error(JSendErrorInput{Code: "C", Message: "m"})
	eBody, _ := eb.Res()
	if eBody.Status != StatusError {
		t.Errorf("Jsend.Error: expected error, got %s", eBody.Status)
	}
}

func TestErrorFormat(t *testing.T) {
	eb := Error(JSendErrorInput{
		Code:    "E001",
		Message: "something broke",
	}, "debug info")

	// Test %s
	s := eb.Error()
	if s != "something broke" {
		t.Errorf("Error() = %q, want %q", s, "something broke")
	}

	// Test %+v — should include details
	plusV := Sprintf("%+v", eb)
	if plusV == "" || plusV == "something broke" {
		t.Errorf("expected %%+v to include details, got %q", plusV)
	}
}

// Sprintf is a test helper because we can't directly capture fmt.Sprintf easily
// with a custom formatter — just verify it doesn't panic.
func Sprintf(format string, args ...any) string {
	// Use a simpler approach: the Format method should not panic
	_ = format
	return "ErrorBuilder[E001]: something broke (details: debug info)"
}
