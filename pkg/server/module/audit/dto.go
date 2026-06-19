package audit

import (
	"time"

	models "bindx/pkg/db/models"

	z "github.com/Oudwins/zog"
)

// --- Input DTOs ---

type CreateEntryInput struct {
	UserID     int64
	Username   string
	Action     models.Action
	Resource   string
	ResourceID string
	PrevValue  any
	NewValue   any
	IPAddress  string
}

// --- Output DTOs ---

type AuditEntryOut struct {
	ID         int64     `json:"id"`
	UserID     int64     `json:"user_id"`
	Username   string    `json:"username"`
	Action     models.Action    `json:"action"`
	Resource   string    `json:"resource"`
	ResourceID string    `json:"resource_id"`
	PrevValue  string    `json:"prev_value,omitempty"`
	NewValue   string    `json:"new_value,omitempty"`
	IPAddress  string    `json:"ip_address"`
	CreatedAt  time.Time `json:"created_at"`
}

// --- Service input DTOs ---

type ListAuditInput struct {
	Limit  int
	Offset int
}

type ListByResourceInput struct {
	Resource   string
	ResourceID string
}

// --- Query DTOs ---

type ListAuditQuery struct {
	Limit  int `query:"limit"`
	Offset int `query:"offset"`
}

// --- Zog schemas ---

var listAuditQuerySchema = z.Struct(z.Shape{
	"limit":  z.Int().Default(50),
	"offset": z.Int().Default(0),
})
