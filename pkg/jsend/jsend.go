// Package jsend provides a Go implementation of the JSend response specification
// (https://github.com/omniti-labs/jsend). It mirrors the TypeScript jsend library
// with builders for success, fail, and error responses, plus HTTP status resolution.
//
// JSend defines three response types:
//   - success: {"status": "success", "data": <any>}
//   - fail:    {"status": "fail",    "data": [{"field": "...", "message": "..."}]}
//   - error:   {"status": "error",   "code": "...", "message": "..."}
//
// Usage:
//
//	// Success
//	b := jsend.Success(User{Name: "Alice"})
//	body, httpStatus := b.Res() // body=JSendSuccess, httpStatus=200
//
//	// Fail
//	fb := jsend.Fail().Push(jsend.FailEntry{Field: "email", Message: "invalid"})
//	body, httpStatus := fb.Res() // body=JSendFail, httpStatus=400
//
//	// Error
//	eb := jsend.Error(jsend.JSendErrorInput{Code: "DB_ERR", Message: "connection lost"})
//	body, httpStatus := eb.Res(jsend.StatusServiceUnavailable) // override status
//
// ErrorBuilder implements Go's error interface, so it can be returned as an error
// and handled by standard error-handling middleware.
package jsend

import "github.com/gofiber/fiber/v3"

type JSendBuilder interface {
	// JSON sends the JSend response directly to the Fiber context.
	JSON(c fiber.Ctx, status ...any) error
	resolveResStatus(status ...any) HttpStatusCode
}

// Jsend is a convenience namespace grouping the three factory functions.
var Jsend = struct {
	Success func(data any) *SuccessBuilder[any]
	Fail    func(errors ...FailEntry) *FailBuilder
	Error   func(input JSendErrorInput, details ...any) *ErrorBuilder
}{
	Success: func(data any) *SuccessBuilder[any] { return Success(data) },
	Fail:    func(errors ...FailEntry) *FailBuilder { return Fail(errors...) },
	Error: func(input JSendErrorInput, details ...any) *ErrorBuilder {
		return Error(input, details...)
	},
}
