package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/uesleicarvalhoo/go-boilerplate/internal/app/auth"
	"github.com/uesleicarvalhoo/go-boilerplate/internal/app/auth/dto"
	"github.com/uesleicarvalhoo/go-boilerplate/internal/app/context"
	"github.com/uesleicarvalhoo/go-boilerplate/internal/http/utils"
	"github.com/uesleicarvalhoo/go-boilerplate/pkg/domainerror"
	"github.com/uesleicarvalhoo/go-boilerplate/pkg/logger"
	"github.com/uesleicarvalhoo/go-boilerplate/role"
)

func Authentication(uc auth.AuthenticateUseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			return utils.WriteError(c, domainerror.New(
				domainerror.AutenticationNotFound,
				"token não informado ou formato inválido",
				nil,
			))
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")
		cl, err := uc.Execute(c.UserContext(), token)
		if err != nil {
			return utils.WriteError(c, err)
		}

		ctx := context.ContextWithUser(c.UserContext(), cl)
		ctx = logger.ContextWithFields(ctx, logger.Fields{
			"user_id": cl.ID,
		})

		c.SetUserContext(ctx)

		return c.Next()
	}
}

func Authorize(uc auth.AuthorizeUseCase, resource role.Resource, action role.Action) fiber.Handler {
	return func(c *fiber.Ctx) error {
		cl, err := context.GetUser(c.UserContext())
		if err != nil {
			return utils.WriteError(c, err)
		}

		if err := uc.Execute(c.UserContext(), dto.AuthorizeParams{
			User:     cl,
			Resource: resource,
			Action:   action,
		}); err != nil {
			return utils.WriteError(c, err)
		}

		return c.Next()
	}
}
