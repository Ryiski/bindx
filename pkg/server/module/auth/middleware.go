package auth

import (
	"strings"

	"bindx/pkg/jsend"
	"bindx/pkg/db/models"

	"github.com/gofiber/fiber/v3"
)

// Authenticate returns middleware that requires a valid JWT.
// It extracts the token from the Authorization header, validates it,
// and sets the parsed claims in c.Locals("user").
func Authenticate(secret string) fiber.Handler {
	return func(c fiber.Ctx) error {
		token, err := extractToken(c)
		if err != nil {
			return jsend.Error(jsend.ErrWithMessage(jsend.ErrUnauthorized, err.Error())).JSON(c)
		}

		claims, err := ParseToken(token, secret)
		if err != nil {
			return jsend.Error(jsend.ErrInvalidToken).JSON(c)
		}

		c.Locals("user", claims)
		return c.Next()
	}
}

// OptionalAuth returns middleware that parses the JWT if present but does
// not reject the request if it's missing or invalid. Use for endpoints that
// work both authenticated and unauthenticated.
func OptionalAuth(secret string) fiber.Handler {
	return func(c fiber.Ctx) error {
		token, err := extractToken(c)
		if err != nil {
			return c.Next()
		}

		claims, err := ParseToken(token, secret)
		if err != nil {
			return c.Next()
		}

		c.Locals("user", claims)
		return c.Next()
	}
}

// RequireRole returns middleware that enforces the user has one of the
// specified roles. Must be placed after Authenticate.
func RequireRole(roles ...models.Role) fiber.Handler {
	return func(c fiber.Ctx) error {
		claims, ok := c.Locals("user").(*Claims)
		if !ok {
			return jsend.Error(jsend.ErrUnauthorized).JSON(c)
		}

		for _, r := range roles {
			if claims.Role == r {
				return c.Next()
			}
		}

		return jsend.Error(jsend.ErrForbidden).JSON(c)
	}
}

// RequireAdmin is a shorthand for RequireRole(models.RoleAdmin).
func RequireAdmin() fiber.Handler {
	return RequireRole(models.RoleAdmin)
}

// extractToken pulls the JWT from the Authorization header.
func extractToken(c fiber.Ctx) (string, error) {
	header := c.Get("Authorization")
	if header == "" {
		return "", jsend.Error(jsend.ErrMissingAuthHeader)
	}

	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
		return "", jsend.Error(jsend.ErrBadAuthHeader)
	}

	return parts[1], nil
}
