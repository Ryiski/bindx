package models

import (
	"database/sql"
	"time"
)

// Action represents the type of mutation recorded in the audit log.
type Action string

const (
	ActionCreate Action = "create"
	ActionUpdate Action = "update"
	ActionDelete Action = "delete"
)

// Valid reports whether the action is one of the defined actions.
func (a Action) Valid() bool {
	switch a {
	case ActionCreate, ActionUpdate, ActionDelete:
		return true
	}
	return false
}

// MethodToAction maps an HTTP method to an audit Action.
func MethodToAction(method string) Action {
	switch method {
	case "POST":
		return ActionCreate
	case "PUT", "PATCH":
		return ActionUpdate
	case "DELETE":
		return ActionDelete
	}
	return ""
}

// AuditLog represents a single entry in the audit log.
type AuditLog struct {
	ID         int64     `json:"id"`
	UserID     int64     `json:"user_id"`
	Username   string    `json:"username"`
	Action     Action    `json:"action"`
	Resource   string    `json:"resource"`
	ResourceID string    `json:"resource_id"`
	PrevValue  string    `json:"prev_value,omitempty"`
	NewValue   string    `json:"new_value,omitempty"`
	IPAddress  string    `json:"ip_address"`
	CreatedAt  time.Time `json:"created_at"`
}

// ScanAuditLog scans a single audit log entry from a sql.Row.
func ScanAuditLog(row *sql.Row) (*AuditLog, error) {
	var a AuditLog
	var actionStr string
	var userID sql.NullInt64
	var prevValue, newValue sql.NullString
	var createdAt string

	err := row.Scan(&a.ID, &userID, &a.Username, &actionStr, &a.Resource,
		&a.ResourceID, &prevValue, &newValue, &a.IPAddress, &createdAt)
	if err != nil {
		return nil, err
	}

	a.Action = Action(actionStr)
	if userID.Valid {
		a.UserID = userID.Int64
	}
	if prevValue.Valid {
		a.PrevValue = prevValue.String
	}
	if newValue.Valid {
		a.NewValue = newValue.String
	}
	a.CreatedAt = parseTimeRFC(createdAt)
	return &a, nil
}

// ScanAuditLogs scans multiple audit log entries from sql.Rows.
func ScanAuditLogs(rows *sql.Rows) ([]AuditLog, error) {
	defer rows.Close()
	var logs []AuditLog
	for rows.Next() {
		var a AuditLog
		var actionStr string
		var userID sql.NullInt64
		var prevValue, newValue sql.NullString
		var createdAt string

		if err := rows.Scan(&a.ID, &userID, &a.Username, &actionStr, &a.Resource,
			&a.ResourceID, &prevValue, &newValue, &a.IPAddress, &createdAt); err != nil {
			return nil, err
		}
		a.Action = Action(actionStr)
		if userID.Valid {
			a.UserID = userID.Int64
		}
		if prevValue.Valid {
			a.PrevValue = prevValue.String
		}
		if newValue.Valid {
			a.NewValue = newValue.String
		}
		a.CreatedAt = parseTimeRFC(createdAt)
		logs = append(logs, a)
	}
	return logs, rows.Err()
}
