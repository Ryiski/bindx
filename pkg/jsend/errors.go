package jsend

// Static error objects for common JSend error responses.
// Use these instead of inline jsend.Error(JSendErrorInput{...}) calls.

// Generic errors
var (
	ErrBadRequest = JSendErrorInput{
		Code:    "BAD_REQUEST",
		Message: "Invalid request",
		Status:  StatusBadRequest,
	}

	ErrNotFound = JSendErrorInput{
		Code:    "NOT_FOUND",
		Message: "Resource not found",
		Status:  StatusNotFound,
	}

	ErrUnauthorized = JSendErrorInput{
		Code:    "UNAUTHORIZED",
		Message: "Authentication required",
		Status:  StatusUnauthorized,
	}

	ErrInvalidToken = JSendErrorInput{
		Code:    "UNAUTHORIZED",
		Message: "Invalid or expired token",
		Status:  StatusUnauthorized,
	}

	ErrMissingAuthHeader = JSendErrorInput{
		Code:    "UNAUTHORIZED",
		Message: "Missing Authorization header",
		Status:  StatusUnauthorized,
	}

	ErrBadAuthHeader = JSendErrorInput{
		Code:    "UNAUTHORIZED",
		Message: "Authorization header must be Bearer <token>",
		Status:  StatusUnauthorized,
	}

	ErrForbidden = JSendErrorInput{
		Code:    "FORBIDDEN",
		Message: "Insufficient permissions",
		Status:  StatusForbidden,
	}

	ErrInternalServer = JSendErrorInput{
		Code:    "INTERNAL_ERROR",
		Message: "An unexpected error occurred",
		Status:  StatusInternalServerError,
	}

	ErrCsrf = JSendErrorInput{
		Code:    "CSRF_FAILED",
		Message: "CSRF token missing or invalid",
		Status:  StatusForbidden,
	}

	ErrInvalidJSON = JSendErrorInput{
		Code:    "BAD_REQUEST",
		Message: "Invalid or missing request body",
		Status:  StatusBadRequest,
	}

	ErrInvalidJQuery = JSendErrorInput{
		Code:    "BAD_REQUEST",
		Message: "Invalid or missing request query",
		Status:  StatusBadRequest,
	}
)

// Domain-specific errors

// Auth errors
var (
	ErrAuthFailed = JSendErrorInput{
		Code:    "AUTH_FAILED",
		Message: "Invalid username or password",
		Status:  StatusUnauthorized,
	}

	ErrRegistrationFailed = JSendErrorInput{
		Code:    "REGISTRATION_FAILED",
		Message: "Registration failed",
		Status:  StatusConflict,
	}

	ErrUserNotFound = JSendErrorInput{
		Code:    "NOT_FOUND",
		Message: "User not found",
		Status:  StatusNotFound,
	}
)

// Zone errors
var (
	ErrInvalidZoneID = JSendErrorInput{
		Code:    "BAD_REQUEST",
		Message: "Invalid zone ID",
		Status:  StatusBadRequest,
	}

	ErrZoneNotFound = JSendErrorInput{
		Code:    "NOT_FOUND",
		Message: "Zone not found",
		Status:  StatusNotFound,
	}

	ErrZoneListFailed = JSendErrorInput{
		Code:    "ZONE_LIST_FAILED",
		Message: "Failed to list zones",
		Status:  StatusInternalServerError,
	}
)

// Record errors
var (
	ErrInvalidRecordID = JSendErrorInput{
		Code:    "BAD_REQUEST",
		Message: "Invalid record ID",
		Status:  StatusBadRequest,
	}

	ErrRecordNotFound = JSendErrorInput{
		Code:    "NOT_FOUND",
		Message: "Record not found",
		Status:  StatusNotFound,
	}

	ErrRecordListFailed = JSendErrorInput{
		Code:    "RECORD_LIST_FAILED",
		Message: "Failed to list records",
		Status:  StatusInternalServerError,
	}
)

// Zone mutation errors (constructors since messages are dynamic)
var (
	ErrZoneCreateFailed = JSendErrorInput{
		Code:    "ZONE_CREATE_FAILED",
		Message: "Failed to create zone",
		Status:  StatusConflict,
	}

	ErrZoneUpdateFailed = JSendErrorInput{
		Code:    "ZONE_UPDATE_FAILED",
		Message: "Failed to update zone",
		Status:  StatusNotFound,
	}

	ErrRecordCreateFailed = JSendErrorInput{
		Code:    "RECORD_CREATE_FAILED",
		Message: "Failed to create record",
		Status:  StatusConflict,
	}

	ErrRecordUpdateFailed = JSendErrorInput{
		Code:    "RECORD_UPDATE_FAILED",
		Message: "Failed to update record",
		Status:  StatusNotFound,
	}
)

// Audit errors
var (
	ErrAuditQueryFailed = JSendErrorInput{
		Code:    "AUDIT_QUERY_FAILED",
		Message: "Failed to query audit log",
		Status:  StatusInternalServerError,
	}
)

// ErrWithMessage returns a copy of the error input with a different message.
// Useful for errors where the message is dynamic (e.g., from another error).
func ErrWithMessage(input JSendErrorInput, message string) JSendErrorInput {
	input.Message = message
	return input
}
