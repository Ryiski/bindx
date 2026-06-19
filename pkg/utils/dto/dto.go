package dto

import (
	"bindx/pkg/jsend"

	z "github.com/Oudwins/zog"
	"github.com/gofiber/fiber/v3"
)

func BodyParser[T any](c fiber.Ctx, schema *z.StructSchema, options ...z.ExecOption) (*T, jsend.JSendBuilder) {
	var raw map[string]any

	if err := c.Bind().JSON(&raw); err != nil {
		return nil, jsend.Error(jsend.ErrInvalidJSON)
	}

	var req = new(T)

	if issues := schema.Parse(raw, req, options...); issues != nil {

		return nil, jsend.Fail().FromZogIssues(issues)
	}

	return req, nil
}

func QueryParser[T any](c fiber.Ctx, schema *z.StructSchema, options ...z.ExecOption) (*T, jsend.JSendBuilder) {
	var raw map[string]any

	if err := c.Bind().Query(&raw); err != nil {
		return nil, jsend.Error(jsend.ErrInvalidJQuery)
	}

	var req = new(T)

	if issues := schema.Parse(raw, req, options...); issues != nil {

		return nil, jsend.Fail().FromZogIssues(issues)
	}

	return req, nil
}
