package routes

import (
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/uesleicarvalhoo/go-boilerplate/internal/app/context"
	"github.com/uesleicarvalhoo/go-boilerplate/internal/http/utils"
)

func Me(r fiber.Router) {
	r.Get("/", getMe())
}

// @Summary      Get current user data
// @Description  Get current user data
// @Tags         Me
// @Accept       json
// @Produce      json
// @Success      200  {object}  nil "Success"
// @Failure      401  {object}  utils.APIError
// @Failure      404  {object}  utils.APIError
// @Security     BearerAuth
// @Router       /me [get]
func getMe() fiber.Handler {
	return func(c *fiber.Ctx) error {
		cl, err := context.GetUser(c.UserContext())
		if err != nil {
			return utils.WriteError(c, err)
		}

		return c.Status(http.StatusOK).JSON(cl)
	}
}
