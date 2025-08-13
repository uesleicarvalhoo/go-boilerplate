package dto

import (
	"github.com/uesleicarvalhoo/go-boilerplate/pkg/uuid"
	"github.com/uesleicarvalhoo/go-boilerplate/pkg/validator"
)

type DeleteUserParams struct {
	UserID uuid.ID `json:"userId"`
}

func (p DeleteUserParams) Validate() error {
	v := validator.New()
	if p.UserID.IsZero() {
		v.AddError("userId", "campo obrigatório")
	}

	return v.Validate()
}
