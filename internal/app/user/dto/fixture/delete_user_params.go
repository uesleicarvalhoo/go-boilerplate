package fixture

import (
	"github.com/uesleicarvalhoo/go-boilerplate/internal/app/user/dto"
	"github.com/uesleicarvalhoo/go-boilerplate/pkg/uuid"
)

type DeleteUserParamsBuilder struct {
	userID uuid.ID
}

func AnyDeleteUserParams() DeleteUserParamsBuilder {
	return DeleteUserParamsBuilder{
		userID: uuid.NextID(),
	}
}

func (b DeleteUserParamsBuilder) WithUserID(id uuid.ID) DeleteUserParamsBuilder {
	b.userID = id
	return b
}

func (b DeleteUserParamsBuilder) Build() dto.DeleteUserParams {
	return dto.DeleteUserParams{
		UserID: b.userID,
	}
}
