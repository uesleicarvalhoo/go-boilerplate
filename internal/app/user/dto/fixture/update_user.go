package fixture

import (
	"github.com/uesleicarvalhoo/go-boilerplate/internal/app/user/dto"
	"github.com/uesleicarvalhoo/go-boilerplate/pkg/uuid"
	"github.com/uesleicarvalhoo/go-boilerplate/role"
)

type UpdateUserParamsBuilder struct {
	userID uuid.ID
	name   *string
	active *bool
	role   *role.Role
}

func AnyUpdateUserParams() UpdateUserParamsBuilder {
	return UpdateUserParamsBuilder{
		userID: uuid.NextID(),
		name:   nil,
		active: nil,
		role:   nil,
	}
}

func (b UpdateUserParamsBuilder) WithUserID(id uuid.ID) UpdateUserParamsBuilder {
	b.userID = id
	return b
}

func (b UpdateUserParamsBuilder) WithName(name string) UpdateUserParamsBuilder {
	b.name = &name
	return b
}

func (b UpdateUserParamsBuilder) WithActive(active bool) UpdateUserParamsBuilder {
	b.active = &active
	return b
}

func (b UpdateUserParamsBuilder) WithRole(role role.Role) UpdateUserParamsBuilder {
	b.role = &role
	return b
}

func (b UpdateUserParamsBuilder) Build() dto.UpdateUserParams {
	return dto.UpdateUserParams{
		UserID: b.userID,
		Name:   b.name,
		Active: b.active,
		Role:   b.role,
	}
}
