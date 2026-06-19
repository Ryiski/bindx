package records

import (
	"strconv"

	"bindx/pkg/db/models"
	"bindx/pkg/jsend"
	"bindx/pkg/utils/dto"

	"github.com/gofiber/fiber/v3"
)

// RegisterHandlers mounts record routes on a Fiber app.
// Routes should be placed behind auth middleware.
func RegisterHandlers(app *fiber.App, svc *Service) {
	app.Get("/api/v1/zones/:zoneID/records", handleListRecords(svc))
	app.Post("/api/v1/zones/:zoneID/records", handleCreateRecord(svc))

	app.Get("/api/v1/records/:id", handleGetRecord(svc))
	app.Put("/api/v1/records/:id", handleUpdateRecord(svc))
	app.Delete("/api/v1/records/:id", handleDeleteRecord(svc))
}

func handleListRecords(svc *Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		zoneID, err := strconv.ParseInt(c.Params("zoneID"), 10, 64)
		if err != nil {
			return jsend.Error(jsend.ErrInvalidZoneID).JSON(c)
		}

		records, err := svc.ListRecords(zoneID)
		if err != nil {
			return jsend.Error(jsend.ErrRecordListFailed).JSON(c)
		}

		if records == nil {
			records = []models.Record{}
		}

		return jsend.Success(map[string]any{"records": records}).JSON(c)
	}
}

func handleCreateRecord(svc *Service) fiber.Handler {
	return func(c fiber.Ctx) error {

		zoneID, err := strconv.ParseInt(c.Params("zoneID"), 10, 64)
		if err != nil {

			return jsend.Error(jsend.ErrInvalidZoneID).JSON(c)
		}

		req, eb := dto.BodyParser[CreateRecordReq](c, createRecordSchema)

		if eb != nil {
			return eb.JSON(c)
		}

		record, err := svc.CreateRecord(CreateRecordInput{
			ZoneID:   zoneID,
			Name:     req.Name,
			Type:     models.RecordType(req.Type),
			Content:  req.Content,
			TTL:      req.Ttl,
			Priority: req.Priority,
		})

		if err != nil {
			return jsend.Error(jsend.ErrWithMessage(jsend.ErrRecordCreateFailed, err.Error())).JSON(c)
		}

		return jsend.Success(map[string]any{"record": record}).JSON(c, jsend.StatusCreated)
	}
}

func handleGetRecord(svc *Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		id, err := strconv.ParseInt(c.Params("id"), 10, 64)

		if err != nil {
			return jsend.Error(jsend.ErrInvalidRecordID).JSON(c)
		}

		record, err := svc.GetRecord(id)

		if err != nil {
			return jsend.Error(jsend.ErrRecordNotFound).JSON(c)
		}

		return jsend.Success(map[string]any{"record": record}).JSON(c)
	}
}

func handleUpdateRecord(svc *Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		id, err := strconv.ParseInt(c.Params("id"), 10, 64)
		if err != nil {
			return jsend.Error(jsend.ErrInvalidRecordID).JSON(c)
		}

		req, eb := dto.BodyParser[UpdateRecordReq](c, updateRecordSchema)

		if eb != nil {
			return eb.JSON(c)
		}

		record, err := svc.UpdateRecord(UpdateRecordInput{
			ID:       id,
			Name:     req.Name,
			Content:  req.Content,
			TTL:      req.Ttl,
			Priority: req.Priority,
		})
		if err != nil {
			return jsend.Error(jsend.ErrWithMessage(jsend.ErrRecordUpdateFailed, err.Error())).JSON(c)
		}

		return jsend.Success(map[string]any{"record": record}).JSON(c)
	}
}

func handleDeleteRecord(svc *Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		id, err := strconv.ParseInt(c.Params("id"), 10, 64)
		if err != nil {
			return jsend.Error(jsend.ErrInvalidRecordID).JSON(c)
		}

		if err := svc.DeleteRecord(id); err != nil {
			return jsend.Error(jsend.ErrRecordNotFound).JSON(c)
		}

		return jsend.Success(map[string]any{"deleted": true}).JSON(c)
	}
}
