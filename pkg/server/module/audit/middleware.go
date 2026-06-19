// Package middleware provides cross-cutting Fiber middleware for BindX.
package audit

import (
	models "bindx/pkg/db/models"
	authmod "bindx/pkg/server/module/auth"

	"github.com/gofiber/fiber/v3"
)

// Audit returns a Fiber middleware that automatically records audit
// entries for mutating requests (POST, PUT, PATCH, DELETE).
// It captures the request body as the "new value" and logs the action
// based on the HTTP method.
//
// This should be placed after the auth middleware so user info is available.
func Audit(svc *Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		method := c.Method()
		action := models.MethodToAction(method)
		if action == "" {
			return c.Next()
		}

		var bodyBytes []byte
		if c.Body() != nil {
			bodyBytes = c.Body()
		}

		c.Request().SetBody(bodyBytes)

		err := c.Next()

		var userID int64
		var username string
		if claims, ok := c.Locals("user").(*authmod.Claims); ok {
			userID = claims.UserID
			username = claims.Username
		} else {
			username = "anonymous"
		}

		svc.CreateEntry(CreateEntryInput{
			UserID:    userID,
			Username:  username,
			Action:    action,
			Resource:  c.Path(),
			NewValue:  string(bodyBytes),
			IPAddress: c.IP(),
		})

		return err
	}
}
