package auth

import (
	"bindx/pkg/db"
	"bindx/pkg/db/models"
	"bindx/pkg/jsend"
	"bindx/pkg/utils/dto"

	"github.com/gofiber/fiber/v3"
)

// RegisterPublicHandlers mounts public auth routes (no auth required).
func RegisterPublicHandlers(app *fiber.App, svc *Service) {
	app.Post("/api/v1/auth/login", handleLogin(svc))
	app.Post("/api/v1/auth/register", handleRegister(svc))
}

// RegisterProtectedHandlers mounts auth routes that require authentication.
func RegisterProtectedHandlers(app *fiber.App, svc *Service) {
	app.Get("/api/v1/auth/me", handleMe(svc))
}

func handleLogin(svc *Service) fiber.Handler {
	return func(c fiber.Ctx) error {

		req, eb := dto.BodyParser[LoginReq](c, loginReqSchema)

		if eb != nil {
			return eb.JSON(c)
		}

		token, user, err := svc.Login(LoginInput{Username: req.Username, Password: req.Password})

		if err != nil {
			return jsend.Error(jsend.ErrAuthFailed, err).JSON(c)
		}
		return jsend.Success(LoginRes{
			Token: token,
			User:  *user,
		}).JSON(c)
	}
}

func handleRegister(svc *Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		req, eb := dto.BodyParser[RegisterReq](c, registerReqSchema)

		if eb != nil {
			return eb.JSON(c)
		}

		role := req.Role

		if role == "" {
			role = "viewer"
		}

		user, err := svc.CreateUser(CreateUserInput{
			Username: req.Username,
			Email:    req.Email,
			Password: req.Password,
			Role:     models.Role(role),
		})

		if err != nil {
			if fe := db.IsFieldError(err); fe != nil {
				return jsend.Fail().Push(fe.Field, fe.Message).JSON(c)
			}
			return jsend.Error(jsend.ErrWithMessage(jsend.ErrRegistrationFailed, err.Error())).JSON(c)
		}

		return jsend.Success(map[string]any{"user": user}).JSON(c, jsend.StatusCreated)

	}
}

func handleMe(svc *Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		claims, ok := c.Locals("user").(*Claims)

		if !ok {
			return jsend.Error(jsend.ErrUnauthorized).JSON(c)
		}

		user, err := svc.FindUser(claims.UserID)

		if err != nil {
			return jsend.Error(jsend.ErrUserNotFound).JSON(c)
		}

		return jsend.Success(map[string]any{"user": user}).JSON(c)
	}
}
