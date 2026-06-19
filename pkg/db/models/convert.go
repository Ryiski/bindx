package models

import (
	"time"

	sqlc "bindx/pkg/db/sqlc"
)

// UserFromSQLC converts a sqlc User to a models User.
func UserFromSQLC(u *sqlc.User) *User {
	if u == nil {
		return nil
	}
	return &User{
		ID:           u.ID,
		Username:     u.Username,
		Email:        u.Email,
		PasswordHash: u.PasswordHash,
		Role:         Role(u.Role),
		Active:       u.Active != 0,
		CreatedAt:    parseTime(u.CreatedAt),
		UpdatedAt:    parseTime(u.UpdatedAt),
	}
}

// UsersFromSQLC converts a slice of sqlc Users.
func UsersFromSQLC(users []*sqlc.User) []User {
	if users == nil {
		return nil
	}
	out := make([]User, len(users))
	for i, u := range users {
		out[i] = *UserFromSQLC(u)
	}
	return out
}

// ZoneFromSQLC converts a sqlc Zone to a models Zone.
func ZoneFromSQLC(z *sqlc.Zone) *Zone {
	if z == nil {
		return nil
	}
	return &Zone{
		ID:        z.ID,
		Name:      z.Name,
		Type:      ZoneType(z.Type),
		ViewID:    z.ViewID,
		Config:    z.Config,
		Active:    z.Active != 0,
		CreatedAt: parseTime(z.CreatedAt),
		UpdatedAt: parseTime(z.UpdatedAt),
	}
}

// ZonesFromSQLC converts a slice of sqlc Zones.
func ZonesFromSQLC(zones []*sqlc.Zone) []Zone {
	if zones == nil {
		return nil
	}
	out := make([]Zone, len(zones))
	for i, z := range zones {
		out[i] = *ZoneFromSQLC(z)
	}
	return out
}

// RecordFromSQLC converts a sqlc Record to a models Record.
func RecordFromSQLC(r *sqlc.Record) *Record {
	if r == nil {
		return nil
	}
	return &Record{
		ID:        r.ID,
		ZoneID:    r.ZoneID,
		Name:      r.Name,
		Type:      RecordType(r.Type),
		Content:   r.Content,
		TTL:       int(r.Ttl),
		Priority:  int(r.Priority),
		Active:    r.Active != 0,
		CreatedAt: parseTime(r.CreatedAt),
		UpdatedAt: parseTime(r.UpdatedAt),
	}
}

// AuditLogFromSQLC converts a sqlc AuditLog to a models AuditLog.
func AuditLogFromSQLC(l *sqlc.AuditLog) *AuditLog {
	if l == nil {
		return nil
	}
	a := &AuditLog{
		ID:         l.ID,
		Username:   l.Username,
		Action:     Action(l.Action),
		Resource:   l.Resource,
		ResourceID: l.ResourceID,
		IPAddress:  l.IpAddress,
		CreatedAt:  parseTime(l.CreatedAt),
	}
	if l.UserID != nil {
		a.UserID = *l.UserID
	}
	if l.PrevValue != nil {
		a.PrevValue = *l.PrevValue
	}
	if l.NewValue != nil {
		a.NewValue = *l.NewValue
	}
	return a
}

// AuditLogsFromSQLC converts a slice of sqlc AuditLogs.
func AuditLogsFromSQLC(logs []*sqlc.AuditLog) []AuditLog {
	if logs == nil {
		return nil
	}
	out := make([]AuditLog, len(logs))
	for i, l := range logs {
		out[i] = *AuditLogFromSQLC(l)
	}
	return out
}

// RecordsFromSQLC converts a slice of sqlc Records.
func RecordsFromSQLC(records []*sqlc.Record) []Record {
	if records == nil {
		return nil
	}
	out := make([]Record, len(records))
	for i, r := range records {
		out[i] = *RecordFromSQLC(r)
	}
	return out
}

func parseTime(s string) time.Time {
	t, _ := time.Parse(time.RFC3339, s)
	return t
}
