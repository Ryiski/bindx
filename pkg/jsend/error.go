package jsend

import (
	"bindx/pkg/utils"

	"github.com/bytedance/sonic"
	"github.com/gofiber/fiber/v3"
)

// defaultErrorHTTPStatus is the default HTTP status for error responses.
const defaultErrorHTTPStatus = StatusInternalServerError

// ErrorBuilder builds a JSend error response.
// It implements the Go error interface so it can be used as a standard error
// and thrown/handled by error-handling middleware.
type ErrorBuilder struct {
	body              JSendError
	defaultHTTPStatus HttpStatusCode // HttpStatusCode or HttpStatusName
	details           any
}

// Error creates a new JSend error response builder.
// The errorInput provides the code, message, and optional status.
// Optional details can be attached (e.g. for logging/debugging).
func Error(errorInput JSendErrorInput, details ...any) *ErrorBuilder {
	msg := errorInput.Message

	status := errorInput.Status

	if utils.IsZero(status) {
		status = defaultErrorHTTPStatus
	}

	eb := &ErrorBuilder{
		body: JSendError{
			Status:  StatusError,
			Code:    errorInput.Code,
			Message: msg,
		},
		defaultHTTPStatus: status,
	}

	if len(details) > 0 {
		eb.details = details[0]
	}

	return eb
}

// Res returns the JSend response body and HTTP status code.
// An optional explicit status can be provided to override the default.
func (b *ErrorBuilder) Res(status ...any) (body JSendError, httpStatus HttpStatusCode) {
	httpStatus = b.resolveResStatus(status...)
	return b.body, httpStatus
}

// Body returns just the JSend error response body (without HTTP status).
func (b *ErrorBuilder) Body() JSendError {
	return b.body
}

// JSON sends the JSend response directly to the Fiber context.
func (b *ErrorBuilder) JSON(c fiber.Ctx, status ...any) error {
	body, httpStatus := b.Res(status...)

	return c.Status(int(httpStatus)).JSON(body)
}

func (b *ErrorBuilder) resolveResStatus(status ...any) HttpStatusCode {
	if len(status) > 0 && status[0] != nil {
		return ResolveHttpStatus(status[0], b.defaultHTTPStatus)
	}

	return ResolveHttpStatus(b.defaultHTTPStatus, defaultErrorHTTPStatus)
}

// Error implements the Go error interface, returning the error message.
func (b *ErrorBuilder) Error() string {
	return b.body.Message
}

// Unwrap provides details for errors.Is / errors.As compatibility.
func (b *ErrorBuilder) Unwrap() error {
	if err, ok := b.details.(error); ok {
		return err
	}

	return nil
}

// Code returns the JSend error code.
func (b *ErrorBuilder) Code() string {
	return b.body.Code
}

// Details returns the attached details (if any).
func (b *ErrorBuilder) Details() any {
	return b.details
}

// Throw panics with this ErrorBuilder. Use with caution — intended for
// middleware recovery patterns where a panic is caught and converted to
// a JSend error response.
func (b *ErrorBuilder) Throw() {
	panic(b)
}

func (b *ErrorBuilder) MarshalJSON() ([]byte, error) {
	return sonic.Marshal(&b.body)
}
