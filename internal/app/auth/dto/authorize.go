package dto

import (
	"github.com/uesleicarvalhoo/go-boilerplate/role"
	"github.com/uesleicarvalhoo/go-boilerplate/user"
)

type AuthorizeParams struct {
	User     user.User
	Resource role.Resource
	Action   role.Action
}
