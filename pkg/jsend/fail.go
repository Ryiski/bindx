package jsend

import (
	z "github.com/Oudwins/zog"
	"github.com/bytedance/sonic"
	"github.com/gofiber/fiber/v3"
)

// defaultFailHTTPStatus is the default HTTP status for fail responses.
const defaultFailHTTPStatus = StatusBadRequest

// FailBuilder builds a JSend fail response, allowing incremental error accumulation.
type FailBuilder struct {
	body JSendFail
}

// Fail creates a new JSend fail response builder.
// An optional initial set of FailEntry errors can be provided.
func Fail(errors ...FailEntry) *FailBuilder {
	if errors == nil {
		errors = []FailEntry{}
	}
	return &FailBuilder{
		body: JSendFail{
			Status: StatusFail,
			Data:   errors,
		},
	}
}

// Res returns the JSend response body and HTTP status code.
// The optional status overrides the default (400 BAD REQUEST).
func (b *FailBuilder) Res(status ...any) (body JSendFail, httpStatus HttpStatusCode) {
	httpStatus = b.resolveResStatus(status...)

	return b.body, httpStatus
}

// Body returns just the JSend response body (without HTTP status).
func (b *FailBuilder) Body() JSendFail {
	return b.body
}

// JSON sends the JSend response directly to the Fiber context.
func (b *FailBuilder) JSON(c fiber.Ctx, status ...any) error {
	body, httpStatus := b.Res(status...)

	return c.Status(int(httpStatus)).JSON(body)
}

func (b *FailBuilder) resolveResStatus(status ...any) HttpStatusCode {
	if len(status) > 0 && status[0] != nil {
		return ResolveHttpStatus(status[0], defaultFailHTTPStatus)
	}

	return defaultFailHTTPStatus
}

// Push adds a single error entry and returns a new FailBuilder (immutable).
func (b *FailBuilder) Push(field string, message string) *FailBuilder {
	newData := make([]FailEntry, len(b.body.Data)+1)
	copy(newData, b.body.Data)
	newData[len(b.body.Data)] = FailEntry{field, message}
	return &FailBuilder{
		body: JSendFail{
			Status: StatusFail,
			Data:   newData,
		},
	}
}

// PushMany adds multiple error entries and returns a new FailBuilder (immutable).
func (b *FailBuilder) PushMany(errors []FailEntry) *FailBuilder {
	newData := make([]FailEntry, len(b.body.Data)+len(errors))
	copy(newData, b.body.Data)
	copy(newData[len(b.body.Data):], errors)
	return &FailBuilder{
		body: JSendFail{
			Status: StatusFail,
			Data:   newData,
		},
	}
}

// Errors returns the accumulated fail entries.
func (b *FailBuilder) Errors() []FailEntry {
	return b.body.Data
}

// FromZogIssues converts zog validation errors into a JSend FailBuilder.
// Uses z.Issues.Flatten to extract per-field error messages.
func (b *FailBuilder) FromZogIssues(errs z.ZogIssueList) *FailBuilder {

	if errs == nil {
		return b
	}

	flat := z.Issues.Flatten(errs)

	for field, messages := range flat {
		for _, msg := range messages {
			b = b.Push(field, msg)
		}
	}

	return b
}

func (b *FailBuilder) MarshalJSON() ([]byte, error) {
	return sonic.Marshal(&b.body)
}
