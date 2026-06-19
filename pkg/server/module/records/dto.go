package records

import (
	"bindx/pkg/db/models"

	z "github.com/Oudwins/zog"
)

// --- Request DTOs ---

type CreateRecordReq struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Content  string `json:"content"`
	Ttl      int    `json:"ttl"`
	Priority int    `json:"priority"`
}

type UpdateRecordReq struct {
	Name     string `json:"name"`
	Content  string `json:"content"`
	Ttl      int    `json:"ttl"`
	Priority int    `json:"priority"`
}

// --- Service input DTOs ---

type CreateRecordInput struct {
	ZoneID   int64
	Name     string
	Type     models.RecordType
	Content  string
	TTL      int
	Priority int
}

type UpdateRecordInput struct {
	ID       int64
	Name     string
	Content  string
	TTL      int
	Priority int
}

// --- Zog schemas ---

var recordTypes = []string{"A", "AAAA", "CNAME", "MX", "TXT", "NS", "SRV", "PTR", "CAA", "TLSA"}

var createRecordSchema = z.Struct(z.Shape{
	"name":     z.String().Required().Min(1).Max(255),
	"type":     z.String().Required().OneOf(recordTypes),
	"content":  z.String().Required().Min(1),
	"ttl":      z.Int().Optional().Default(3600),
	"priority": z.Int().Optional().Default(0),
})

var updateRecordSchema = z.Struct(z.Shape{
	"name":     z.String().Required().Min(1).Max(255),
	"content":  z.String().Required().Min(1),
	"ttl":      z.Int().Optional(),
	"priority": z.Int().Optional(),
})
