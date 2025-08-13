package fixture

import (
	"github.com/uesleicarvalhoo/go-boilerplate/internal/app/user/dto"
)

type ListUsersParamsBuilder struct {
	page     int
	pageSize int
}

func AnyListUsersParams() ListUsersParamsBuilder {
	return ListUsersParamsBuilder{
		page:     1,
		pageSize: 20,
	}
}

func (b ListUsersParamsBuilder) WithPage(p int) ListUsersParamsBuilder {
	b.page = p
	return b
}

func (b ListUsersParamsBuilder) WithPageSize(size int) ListUsersParamsBuilder {
	b.pageSize = size
	return b
}

func (b ListUsersParamsBuilder) Build() dto.ListUsersParams {
	return dto.ListUsersParams{
		Page:     b.page,
		PageSize: b.pageSize,
	}
}
