package server

import (
	"log/slog"

	"bindx/pkg/jsend"

	"github.com/gofiber/fiber/v3"
)

// defaultErrorHandler is Fiber's custom error handler.
// It converts Go errors into JSend error responses.
func defaultErrorHandler(c fiber.Ctx, err error) error {
	if e, ok := err.(*fiber.Error); ok {
		eb := jsend.Error(jsend.JSendErrorInput{
			Code:    fiberErrorCode(e.Code),
			Message: e.Message,
		})
		body, _ := eb.Res(e.Code)
		return c.Status(e.Code).JSON(body)
	}

	if eb, ok := err.(*jsend.ErrorBuilder); ok {
		body, httpStatus := eb.Res()
		return c.Status(int(httpStatus)).JSON(body)
	}

	slog.Error("unhandled error", "error", err)
	eb := jsend.Error(jsend.ErrInternalServer)
	body, _ := eb.Res()
	return c.Status(int(jsend.StatusInternalServerError)).JSON(body)
}

// fiberErrorCode maps Fiber status codes to JSend error code strings.
func fiberErrorCode(code int) string {
	switch code {
	case 400:
		return "BAD_REQUEST"
	case 401:
		return "UNAUTHORIZED"
	case 403:
		return "FORBIDDEN"
	case 404:
		return "NOT_FOUND"
	case 405:
		return "METHOD_NOT_ALLOWED"
	case 409:
		return "CONFLICT"
	case 422:
		return "UNPROCESSABLE_ENTITY"
	case 429:
		return "TOO_MANY_REQUESTS"
	case 500:
		return "INTERNAL_ERROR"
	case 503:
		return "SERVICE_UNAVAILABLE"
	default:
		return "ERROR"
	}
}
