package jsend

// Status represents a JSend response status.
type Status string

const (
	StatusSuccess Status = "success"
	StatusFail    Status = "fail"
	StatusError   Status = "error"
)

// JSendSuccess represents a JSend success response.
type JSendSuccess[T any] struct {
	Status Status `json:"status"`
	Data   T      `json:"data"`
}

// FailEntry is a single validation error entry in a fail response.
type FailEntry struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// JSendFail represents a JSend fail response (e.g. validation errors).
type JSendFail struct {
	Status Status      `json:"status"`
	Data   []FailEntry `json:"data"`
}

// JSendError represents a JSend error response.
// Note: JSend error responses intentionally do NOT include a "data" field.
type JSendError struct {
	Status  Status `json:"status"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// JSendErrorInput is the input type for creating a JSend error.
type JSendErrorInput struct {
	Code    string
	Message string
	Status  HttpStatusCode // HttpStatusCode, HttpStatusName, int, or nil
}

// JSendResponse is an interface satisfied by all JSend response types.
// It provides access to the status field for type-switching.
type JSendResponse interface {
	StatusField() Status
}

// StatusField returns the JSend status for a success response.
func (r JSendSuccess[T]) StatusField() Status { return r.Status }

// StatusField returns the JSend status for a fail response.
func (r JSendFail) StatusField() Status { return r.Status }

// StatusField returns the JSend status for an error response.
func (r JSendError) StatusField() Status { return r.Status }
