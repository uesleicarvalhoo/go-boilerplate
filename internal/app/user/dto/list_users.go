package dto

import (
	"github.com/uesleicarvalhoo/go-boilerplate/pkg/validator"
)

type ListUsersParams struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
}

func (p ListUsersParams) Validate() error {
	v := validator.New()

	if p.PageSize < 1 {
		v.AddError("pageSize", "deve ser maior do que 1")
	}

	if p.Page < 0 {
		v.AddError("page", "não pode ser negativo")
	}

	return v.Validate()
}

type PaginatedUsers struct {
	Users []User `json:"users"`
	Total int    `json:"total"`
	Pages int    `json:"pages"`
}
