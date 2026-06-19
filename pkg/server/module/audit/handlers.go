package audit

import (
	"bindx/pkg/jsend"
	models "bindx/pkg/db/models"
	"bindx/pkg/server/module/auth"
	"bindx/pkg/utils/dto"

	"github.com/gofiber/fiber/v3"
)

// RegisterHandlers mounts audit log routes.
// Requires auth.Authenticate middleware to be applied before these routes.
func RegisterHandlers(app *fiber.App, svc *Service) {
	app.Get("/api/v1/audit", handleListAudit(svc))
	app.Get("/api/v1/audit/:resource/:resourceID", handleListByResource(svc))
}

func handleListAudit(svc *Service) fiber.Handler {
	return func(c fiber.Ctx) error {

		q, eb := dto.QueryParser[ListAuditQuery](c, listAuditQuerySchema)

		if eb != nil {
			return eb.JSON(c)
		}

		entries, err := svc.List(ListAuditInput{Limit: q.Limit, Offset: q.Offset})

		if err != nil {
			return jsend.Error(jsend.ErrAuditQueryFailed).JSON(c)
		}

		if entries == nil {
			entries = []models.AuditLog{}
		}

		claims, _ := c.Locals("user").(*auth.Claims)

		svc.CreateEntry(CreateEntryInput{
			UserID:    claims.UserID,
			Username:  claims.Username,
			Action:    "read",
			Resource:  "audit_log",
			IPAddress: c.IP(),
		})

		return jsend.Success(map[string]any{"entries": entries}).JSON(c)
	}
}

func handleListByResource(svc *Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		resource := c.Params("resource")
		resourceID := c.Params("resourceID")

		entries, err := svc.ListByResource(ListByResourceInput{Resource: resource, ResourceID: resourceID})
		if err != nil {
			return jsend.Error(jsend.ErrAuditQueryFailed).JSON(c)
		}

		if entries == nil {
			entries = []models.AuditLog{}
		}

		return jsend.Success(map[string]any{"entries": entries}).JSON(c)
	}
}
