package models

import (
	"database/sql"
	"time"
)

// RecordType represents a DNS record type.
type RecordType string

const (
	RecordTypeA     RecordType = "A"
	RecordTypeAAAA  RecordType = "AAAA"
	RecordTypeCNAME RecordType = "CNAME"
	RecordTypeMX    RecordType = "MX"
	RecordTypeTXT   RecordType = "TXT"
	RecordTypeNS    RecordType = "NS"
	RecordTypeSRV   RecordType = "SRV"
	RecordTypePTR   RecordType = "PTR"
	RecordTypeCAA   RecordType = "CAA"
	RecordTypeTLSA  RecordType = "TLSA"
)

// Valid reports whether the record type is supported.
func (r RecordType) Valid() bool {
	switch r {
	case RecordTypeA, RecordTypeAAAA, RecordTypeCNAME, RecordTypeMX,
		RecordTypeTXT, RecordTypeNS, RecordTypeSRV, RecordTypePTR,
		RecordTypeCAA, RecordTypeTLSA:
		return true
	}
	return false
}

// Record represents a DNS resource record within a zone.
type Record struct {
	ID        int64      `json:"id"`
	ZoneID    int64      `json:"zone_id"`
	Name      string     `json:"name"`
	Type      RecordType `json:"type"`
	Content   string     `json:"content"`
	TTL       int        `json:"ttl"`
	Priority  int        `json:"priority,omitempty"` // used by MX, SRV
	Active    bool       `json:"active"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// ScanRecord scans a single record from a sql.Row.
func ScanRecord(row *sql.Row) (*Record, error) {
	var r Record
	var typeStr string
	var activeInt int
	var createdAt, updatedAt string

	err := row.Scan(&r.ID, &r.ZoneID, &r.Name, &typeStr, &r.Content,
		&r.TTL, &r.Priority, &activeInt, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}

	r.Type = RecordType(typeStr)
	r.Active = activeInt == 1
	r.CreatedAt = parseTimeRFC(createdAt)
	r.UpdatedAt = parseTimeRFC(updatedAt)
	return &r, nil
}

// ScanRecords scans multiple records from sql.Rows.
func ScanRecords(rows *sql.Rows) ([]Record, error) {
	defer rows.Close()
	var records []Record
	for rows.Next() {
		var r Record
		var typeStr string
		var activeInt int
		var createdAt, updatedAt string

		if err := rows.Scan(&r.ID, &r.ZoneID, &r.Name, &typeStr, &r.Content,
			&r.TTL, &r.Priority, &activeInt, &createdAt, &updatedAt); err != nil {
			return nil, err
		}
		r.Type = RecordType(typeStr)
		r.Active = activeInt == 1
		r.CreatedAt = parseTimeRFC(createdAt)
		r.UpdatedAt = parseTimeRFC(updatedAt)
		records = append(records, r)
	}
	return records, rows.Err()
}
