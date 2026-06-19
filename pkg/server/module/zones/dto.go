package zones

import (
	"bindx/pkg/db/models"

	z "github.com/Oudwins/zog"
)

// --- Request DTOs ---

type CreateZoneReq struct {
	Name   string `json:"name"`
	Type   string `json:"type"`
	Config string `json:"config,omitempty"`
}

type UpdateZoneReq struct {
	Type   string `json:"type"`
	Config string `json:"config,omitempty"`
}

// --- Service input DTOs ---

type CreateZoneInput struct {
	Name   string
	Type   models.ZoneType
	Config string
}

type UpdateZoneInput struct {
	ID     int64
	Type   models.ZoneType
	Config string
}

// --- Zog schemas ---

var createZoneSchema = z.Struct(z.Shape{
	"name":   z.String().Required().Min(2).Max(255),
	"type":   z.String().Required().OneOf([]string{"master", "slave", "forward", "stub"}),
	"config": z.String().Optional(),
})

var updateZoneSchema = z.Struct(z.Shape{
	"type":   z.String().Required().OneOf([]string{"master", "slave", "forward", "stub"}),
	"config": z.String().Optional(),
})
