package zones

import (
	"strconv"

	"bindx/pkg/db"
	"bindx/pkg/db/models"
	"bindx/pkg/jsend"
	"bindx/pkg/utils/dto"

	"github.com/gofiber/fiber/v3"
)

// RegisterHandlers mounts zone routes on a Fiber app.
// Routes should be placed behind auth middleware.
func RegisterHandlers(app *fiber.App, svc *Service) {
	app.Get("/api/v1/zones", handleListZones(svc))
	app.Post("/api/v1/zones", handleCreateZone(svc))
	app.Get("/api/v1/zones/:id", handleGetZone(svc))
	app.Put("/api/v1/zones/:id", handleUpdateZone(svc))
	app.Delete("/api/v1/zones/:id", handleDeleteZone(svc))
}

func handleListZones(svc *Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		zones, err := svc.ListZones()
		if err != nil {
			return jsend.Error(jsend.ErrZoneListFailed).JSON(c)
		}

		if zones == nil {
			zones = []models.Zone{}
		}

		return jsend.Success(map[string]any{"zones": zones}).JSON(c)
	}
}

func handleCreateZone(svc *Service) fiber.Handler {
	return func(c fiber.Ctx) error {

		req, eb := dto.BodyParser[CreateZoneReq](c, createZoneSchema)

		if eb != nil {
			return eb.JSON(c)
		}

		zone, err := svc.CreateZone(CreateZoneInput{
			Name:   req.Name,
			Type:   models.ZoneType(req.Type),
			Config: req.Config,
		})

		if err != nil {
			if fe := db.IsFieldError(err); fe != nil {
				return jsend.Fail().Push(fe.Field, fe.Message).JSON(c)
			}
			return jsend.Error(jsend.ErrWithMessage(jsend.ErrZoneCreateFailed, err.Error())).JSON(c)
		}

		sb := jsend.Success(map[string]any{"zone": zone})
		body, _ := sb.Res(jsend.StatusCreated)
		return c.Status(201).JSON(body)
	}
}

func handleGetZone(svc *Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		id, err := strconv.ParseInt(c.Params("id"), 10, 64)
		if err != nil {
			return jsend.Error(jsend.ErrInvalidZoneID).JSON(c)
		}

		zone, err := svc.GetZone(id)
		if err != nil {
			return jsend.Error(jsend.ErrZoneNotFound).JSON(c)
		}

		return jsend.Success(map[string]any{"zone": zone}).JSON(c)
	}
}

func handleUpdateZone(svc *Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		id, err := strconv.ParseInt(c.Params("id"), 10, 64)

		if err != nil {
			return jsend.Error(jsend.ErrInvalidZoneID).JSON(c)
		}

		req, eb := dto.BodyParser[UpdateZoneReq](c, updateZoneSchema)

		if eb != nil {
			return eb.JSON(c)
		}

		zone, err := svc.UpdateZone(UpdateZoneInput{
			ID:     id,
			Type:   models.ZoneType(req.Type),
			Config: req.Config,
		})
		if err != nil {
			return jsend.Error(jsend.ErrWithMessage(jsend.ErrZoneUpdateFailed, err.Error())).JSON(c)
		}

		return jsend.Success(map[string]any{"zone": zone}).JSON(c)
	}
}

func handleDeleteZone(svc *Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		id, err := strconv.ParseInt(c.Params("id"), 10, 64)
		if err != nil {
			return jsend.Error(jsend.ErrInvalidZoneID).JSON(c)
		}

		if err := svc.DeleteZone(id); err != nil {
			return jsend.Error(jsend.ErrZoneNotFound).JSON(c)
		}

		return jsend.Success(map[string]any{"deleted": true}).JSON(c)
	}
}
