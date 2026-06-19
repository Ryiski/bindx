package auth

import (
	"bindx/pkg/db/models"

	z "github.com/Oudwins/zog"
)

// --- Request DTOs ---

type LoginReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type RegisterReq struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role,omitempty"`
}

// --- Service input DTOs ---

type CreateUserInput struct {
	Username string
	Email    string
	Password string
	Role     models.Role
}

type LoginInput struct {
	Username string
	Password string
}

// --- Response DTOs ---

type LoginRes struct {
	Token string      `json:"token"`
	User  models.User `json:"user"`
}

// --- Zog schemas ---

var loginReqSchema = z.Struct(z.Shape{
	"username": z.String().Required().Min(1),
	"password": z.String().Required().Min(1),
})

var registerReqSchema = z.Struct(z.Shape{
	"username": z.String().Required().Min(2).Max(255),
	"email":    z.String().Required().Email(),
	"password": z.String().Required().Min(8),
	"role":     z.String().Optional().OneOf([]string{"admin", "operator", "viewer"}),
})
