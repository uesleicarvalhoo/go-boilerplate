package user

import (
	"context"

	"github.com/uesleicarvalhoo/go-boilerplate/internal/app/user/dto"
	"github.com/uesleicarvalhoo/go-boilerplate/pkg/uuid"
)

type ListUsersUseCase interface {
	Execute(ctx context.Context, p dto.ListUsersParams) (dto.PaginatedUsers, error)
}

type UpdateUserUseCase interface {
	Execute(ctx context.Context, p dto.UpdateUserParams) (dto.User, error)
}

type DeleteUserUseCase interface {
	Execute(ctx context.Context, p dto.DeleteUserParams) error
}

type FindUserUseCase interface {
	Execute(ctx context.Context, id uuid.ID) (dto.User, error)
}
