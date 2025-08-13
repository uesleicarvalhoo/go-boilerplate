package fixture

import (
	"github.com/uesleicarvalhoo/go-boilerplate/internal/app/user/dto"
	"github.com/uesleicarvalhoo/go-boilerplate/pkg/uuid"
)

type UserBuilder struct {
	id     uuid.ID
	name   string
	email  string
	active bool
}

func AnyUser() UserBuilder {
	return UserBuilder{
		id:     uuid.NextID(),
		name:   "user name",
		email:  "user@email.com",
		active: true,
	}
}

func (b UserBuilder) WithID(id uuid.ID) UserBuilder {
	b.id = id
	return b
}

func (b UserBuilder) WithName(n string) UserBuilder {
	b.name = n
	return b
}

func (b UserBuilder) WithEmail(e string) UserBuilder {
	b.email = e
	return b
}

func (b UserBuilder) WithActive(a bool) UserBuilder {
	b.active = a
	return b
}

func (b UserBuilder) Build() dto.User {
	return dto.User{
		ID:     b.id,
		Name:   b.name,
		Email:  b.email,
		Active: b.active,
	}
}
