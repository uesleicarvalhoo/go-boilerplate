package usecase

import (
	"context"
	"errors"

	usecase "github.com/uesleicarvalhoo/go-boilerplate/internal/app/user"
	"github.com/uesleicarvalhoo/go-boilerplate/internal/app/user/dto"
	"github.com/uesleicarvalhoo/go-boilerplate/pkg/domainerror"
	"github.com/uesleicarvalhoo/go-boilerplate/pkg/logger"
	"github.com/uesleicarvalhoo/go-boilerplate/pkg/trace"
	"github.com/uesleicarvalhoo/go-boilerplate/user"
)

type updateUserUseCase struct {
	repo user.Repository
}

func NewUpdateUserUseCase(repo user.Repository) usecase.UpdateUserUseCase {
	return &updateUserUseCase{
		repo: repo,
	}
}

func (u *updateUserUseCase) Execute(ctx context.Context, p dto.UpdateUserParams) (dto.User, error) {
	ctx, span := trace.NewSpan(ctx, "user.updateUser")
	defer span.End()

	if err := p.Validate(); err != nil {
		logger.ErrorF(ctx, "invalid params", logger.Fields{
			"params": p,
			"error":  err.Error(),
		})

		return dto.User{}, err
	}

	usr, err := u.repo.Find(ctx, p.UserID)
	if err != nil {
		logger.ErrorF(ctx, "error while trying to find user", logger.Fields{
			"error":   err.Error(),
			"user_id": p.UserID,
		})
		if errors.Is(err, user.ErrNotFound) {
			return dto.User{}, domainerror.New(domainerror.ResourceNotFound, "usere não encontrado", map[string]any{
				"user_id": p.UserID,
			})
		}

		return dto.User{}, domainerror.Wrap(err, domainerror.DependecyError, "erro ao buscar usere", map[string]any{
			"user_id": p.UserID,
		})
	}

	if err := u.update(&usr, p); err != nil {
		logger.ErrorF(ctx, "validation failed after update user", logger.Fields{
			"params": p,
			"error":  err.Error(),
		})
		return dto.User{}, err
	}

	if err := u.repo.Update(ctx, usr); err != nil {
		return dto.User{}, domainerror.Wrap(err, domainerror.DependecyError, "failed to update user", map[string]any{
			"error": err.Error(),
		})
	}

	return dto.FromDomain(usr), nil
}

func (u *updateUserUseCase) update(usr *user.User, p dto.UpdateUserParams) error {
	if p.Name != nil {
		usr.Name = *p.Name
	}

	if p.Active != nil {
		usr.Active = *p.Active
	}

	if p.Role != nil {
		usr.Role = *p.Role
	}

	return usr.Validate()
}
