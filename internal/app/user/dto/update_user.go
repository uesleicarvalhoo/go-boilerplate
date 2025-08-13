package dto

import (
	"github.com/uesleicarvalhoo/go-boilerplate/pkg/uuid"
	"github.com/uesleicarvalhoo/go-boilerplate/pkg/validator"
	"github.com/uesleicarvalhoo/go-boilerplate/role"
)

type UpdateUserParams struct {
	UserID uuid.ID    `json:"-"`
	Name   *string    `json:"name,omitempty"`
	Active *bool      `json:"active,omitempty"`
	Role   *role.Role `json:"role,omitempty"`
}

func (p UpdateUserParams) Validate() error {
	v := validator.New()

	if p.UserID.IsZero() {
		v.AddError("userId", "campo inválido")
	}

	if p.Name != nil && *p.Name == "" {
		v.AddError("name", "campo obrigatório")
	}

	if p.Role != nil && !p.Role.IsValid() {
		v.AddError("role", "role invalida")
	}

	return v.Validate()
}
