package models

import (
	"database/sql"
	"time"
)

// Role represents a user role for RBAC.
type Role string

const (
	RoleAdmin    Role = "admin"
	RoleOperator Role = "operator"
	RoleViewer   Role = "viewer"
)

// Valid reports whether the role is one of the defined roles.
func (r Role) Valid() bool {
	switch r {
	case RoleAdmin, RoleOperator, RoleViewer:
		return true
	}
	return false
}

// User represents a BindX user account.
type User struct {
	ID           int64     `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Role         Role      `json:"role"`
	Active       bool      `json:"active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// ScanUser scans a single user from a sql.Row.
func ScanUser(row *sql.Row) (*User, error) {
	var u User
	var roleStr string
	var activeInt int
	var createdAt, updatedAt string

	err := row.Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash,
		&roleStr, &activeInt, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}

	u.Role = Role(roleStr)
	u.Active = activeInt == 1
	u.CreatedAt = parseTimeRFC(createdAt)
	u.UpdatedAt = parseTimeRFC(updatedAt)
	return &u, nil
}

// ScanUsers scans multiple users from sql.Rows.
func ScanUsers(rows *sql.Rows) ([]User, error) {
	defer rows.Close()
	var users []User
	for rows.Next() {
		var u User
		var roleStr string
		var activeInt int
		var createdAt, updatedAt string

		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash,
			&roleStr, &activeInt, &createdAt, &updatedAt); err != nil {
			return nil, err
		}
		u.Role = Role(roleStr)
		u.Active = activeInt == 1
		u.CreatedAt = parseTimeRFC(createdAt)
		u.UpdatedAt = parseTimeRFC(updatedAt)
		users = append(users, u)
	}

	return users, rows.Err()
}
