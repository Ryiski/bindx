package jsend

import (
	"github.com/bytedance/sonic"
	"github.com/gofiber/fiber/v3"
)

// defaultSuccessHTTPStatus is the default HTTP status for successful responses.
const defaultSuccessHTTPStatus = StatusOK

// SuccessBuilder builds a JSend success response.
type SuccessBuilder[T any] struct {
	body JSendSuccess[T]
}

// Success creates a new JSend success response builder.
func Success[T any](data T) *SuccessBuilder[T] {
	return &SuccessBuilder[T]{
		body: JSendSuccess[T]{
			Status: StatusSuccess,
			Data:   data,
		},
	}
}

// Res returns the JSend response body and HTTP status code.
// The optional status overrides the default (200 OK).
func (b *SuccessBuilder[T]) Res(status ...any) (body JSendSuccess[T], httpStatus HttpStatusCode) {
	httpStatus = b.resolveResStatus(status...)

	return b.body, httpStatus
}

// Body returns just the JSend response body (without HTTP status).
func (b *SuccessBuilder[T]) Body() JSendSuccess[T] {
	return b.body
}

// JSON sends the JSend response directly to the Fiber context.
func (b *SuccessBuilder[T]) JSON(c fiber.Ctx, status ...any) error {
	body, httpStatus := b.Res(status...)

	return c.Status(int(httpStatus)).JSON(body)
}
func (b *SuccessBuilder[T]) resolveResStatus(status ...any) HttpStatusCode {
	if len(status) > 0 && status[0] != nil {
		return ResolveHttpStatus(status[0], defaultSuccessHTTPStatus)
	}

	return defaultSuccessHTTPStatus
}

func (b *SuccessBuilder[T]) MarshalJSON() ([]byte, error) {
	return sonic.Marshal(&b.body)
}
