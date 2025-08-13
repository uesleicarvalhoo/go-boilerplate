package routes

import (
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/uesleicarvalhoo/go-boilerplate/internal/app/auth"
	"github.com/uesleicarvalhoo/go-boilerplate/internal/app/user"
	"github.com/uesleicarvalhoo/go-boilerplate/internal/app/user/dto"
	"github.com/uesleicarvalhoo/go-boilerplate/internal/http/middleware"
	"github.com/uesleicarvalhoo/go-boilerplate/internal/http/utils"
	"github.com/uesleicarvalhoo/go-boilerplate/pkg/uuid"
	"github.com/uesleicarvalhoo/go-boilerplate/role"
)

func Users(r fiber.Router,
	authorizeUc auth.AuthorizeUseCase,
	findUserUc user.FindUserUseCase,
	listUsersUc user.ListUsersUseCase,
	updateUserUc user.UpdateUserUseCase,
	deleteUserUc user.DeleteUserUseCase,
) {
	r.Get("/:id", middleware.Authorize(authorizeUc, role.ResourceUser, role.ActionRead), findUser(findUserUc))
	r.Get("/", middleware.Authorize(authorizeUc, role.ResourceUser, role.ActionRead), listUsers(listUsersUc))
	r.Patch("/:id", middleware.Authorize(authorizeUc, role.ResourceUser, role.ActionWrite), updateUser(updateUserUc))
	r.Delete("/:id", middleware.Authorize(authorizeUc, role.ResourceUser, role.ActionDelete), deleteUser(deleteUserUc))
}

// @Summary      Get user
// @Description  Get user data by the given ID
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        id             path      string                true  "User ID (UUID)"
// @Success      200            {object}  dto.User
// @Failure      400            {object}  utils.APIError
// @Failure      401            {object}  utils.APIError
// @Failure      403            {object}  utils.APIError
// @Failure      404            {object}  utils.APIError
// @Failure      500            {object}  utils.APIError
// @Security     BearerAuth
// @Router       /users/{id} [get]
func findUser(uc user.FindUserUseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		cId, err := uuid.Parse(c.Params("id"))
		if err != nil {
			return utils.WriteError(c, err)
		}

		cl, err := uc.Execute(c.UserContext(), cId)
		if err != nil {
			return utils.WriteError(c, err)
		}

		return c.Status(http.StatusOK).JSON(cl)
	}
}

// @Summary      Listar users
// @Description  Return a list with paginated users
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        page           query     int     false "Page number"
// @Param        pageSize       query     int     false "Users per page, default 10"
// @Success      200            {object}  dto.PaginatedUsers
// @Failure      400            {object}  utils.APIError
// @Failure      401            {object}  utils.APIError
// @Failure      403            {object}  utils.APIError
// @Failure      500            {object}  utils.APIError
// @Security     BearerAuth
// @Router       /users [get]
func listUsers(uc user.ListUsersUseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var params dto.ListUsersParams

		if err := c.QueryParser(&params); err != nil {
			return utils.WriteError(c, err)
		}

		if params.PageSize <= 0 {
			params.PageSize = 10
		}

		cc, err := uc.Execute(c.UserContext(), params)
		if err != nil {
			return utils.WriteError(c, err)
		}

		return c.Status(http.StatusOK).JSON(cc)
	}
}

// @Summary      Update user
// @Description  Update user data by the given ID
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        id             path      string                true  "User ID (UUID)"
// @Param        body           body      dto.UpdateUserParams true  "Fields to update, if nil, it will be ignored"
// @Success      200            {object}  dto.User
// @Failure      400            {object}  utils.APIError
// @Failure      401            {object}  utils.APIError
// @Failure      403            {object}  utils.APIError
// @Failure      404            {object}  utils.APIError
// @Failure      500            {object}  utils.APIError
// @Security     BearerAuth
// @Router       /users/{id} [patch]
func updateUser(uc user.UpdateUserUseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var params dto.UpdateUserParams

		if err := c.BodyParser(&params); err != nil {
			return utils.WriteError(c, err)
		}

		cId, err := uuid.Parse(c.Params("id"))
		if err != nil {
			return utils.WriteError(c, err)
		}

		params.UserID = cId

		cl, err := uc.Execute(c.UserContext(), params)
		if err != nil {
			return utils.WriteError(c, err)
		}

		return c.Status(http.StatusOK).JSON(cl)
	}
}

// @Summary      Remove user
// @Description  Remove the usere by the given ID
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        id             path      string  true  "User ID (UUID)"
// @Success      204            {object}  nil     "No Content"
// @Failure      401            {object}  utils.APIError
// @Failure      403            {object}  utils.APIError
// @Failure      404            {object}  utils.APIError
// @Failure      500            {object}  utils.APIError
// @Security     BearerAuth
// @Router       /users/{id} [delete]
func deleteUser(uc user.DeleteUserUseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		cId, err := uuid.Parse(c.Params("id"))
		if err != nil {
			return utils.WriteError(c, err)
		}

		if err := uc.Execute(c.UserContext(), dto.DeleteUserParams{
			UserID: cId,
		}); err != nil {
			return utils.WriteError(c, err)
		}

		return c.SendStatus(http.StatusNoContent)
	}
}
