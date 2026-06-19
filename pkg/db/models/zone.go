package models

import (
	"database/sql"
	"time"
)

// ZoneType represents the BIND zone type.
type ZoneType string

const (
	ZoneTypeMaster  ZoneType = "master"
	ZoneTypeSlave   ZoneType = "slave"
	ZoneTypeForward ZoneType = "forward"
	ZoneTypeStub    ZoneType = "stub"
)

// Valid reports whether the zone type is one of the defined types.
func (z ZoneType) Valid() bool {
	switch z {
	case ZoneTypeMaster, ZoneTypeSlave, ZoneTypeForward, ZoneTypeStub:
		return true
	}
	return false
}

// Zone represents a DNS zone managed by BindX.
type Zone struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Type      ZoneType  `json:"type"`
	ViewID    *int64    `json:"view_id,omitempty"` // nil = default view
	Config    string    `json:"config,omitempty"`  // JSON blob for BIND options
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ScanZone scans a single zone from a sql.Row.
func ScanZone(row *sql.Row) (*Zone, error) {
	var z Zone
	var typeStr string
	var viewID sql.NullInt64
	var activeInt int
	var createdAt, updatedAt string

	err := row.Scan(&z.ID, &z.Name, &typeStr, &viewID, &z.Config,
		&activeInt, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}

	z.Type = ZoneType(typeStr)
	if viewID.Valid {
		z.ViewID = &viewID.Int64
	}
	z.Active = activeInt == 1
	z.CreatedAt = parseTimeRFC(createdAt)
	z.UpdatedAt = parseTimeRFC(updatedAt)
	return &z, nil
}

// ScanZones scans multiple zones from sql.Rows.
func ScanZones(rows *sql.Rows) ([]Zone, error) {
	defer rows.Close()
	var zones []Zone
	for rows.Next() {
		var z Zone
		var typeStr string
		var viewID sql.NullInt64
		var activeInt int
		var createdAt, updatedAt string

		if err := rows.Scan(&z.ID, &z.Name, &typeStr, &viewID, &z.Config,
			&activeInt, &createdAt, &updatedAt); err != nil {
			return nil, err
		}
		z.Type = ZoneType(typeStr)
		if viewID.Valid {
			z.ViewID = &viewID.Int64
		}
		z.Active = activeInt == 1
		z.CreatedAt = parseTimeRFC(createdAt)
		z.UpdatedAt = parseTimeRFC(updatedAt)
		zones = append(zones, z)
	}
	return zones, rows.Err()
}
