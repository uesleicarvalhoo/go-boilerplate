package fixture

import (
	"github.com/uesleicarvalhoo/go-boilerplate/internal/app/user/dto"
)

type PaginatedUsersBuilder struct {
	users []dto.User
	total int
	pages int
}

func AnyPaginatedUsers() PaginatedUsersBuilder {
	return PaginatedUsersBuilder{
		users: []dto.User{AnyUser().Build()},
		total: 1,
		pages: 1,
	}
}

func (b PaginatedUsersBuilder) WithProducts(users []dto.User) PaginatedUsersBuilder {
	b.users = users
	return b
}

func (b PaginatedUsersBuilder) WithTotal(total int) PaginatedUsersBuilder {
	b.total = total
	return b
}

func (b PaginatedUsersBuilder) WithPages(pages int) PaginatedUsersBuilder {
	b.pages = pages
	return b
}

func (b PaginatedUsersBuilder) Build() dto.PaginatedUsers {
	return dto.PaginatedUsers{
		Users: b.users,
		Total: b.total,
		Pages: b.pages,
	}
}
