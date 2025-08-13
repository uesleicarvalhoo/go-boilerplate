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

type deleteUserUseCase struct {
	repo user.Repository
}

func NewDeleteUserUseCase(repo user.Repository) usecase.DeleteUserUseCase {
	return &deleteUserUseCase{
		repo: repo,
	}
}

func (u *deleteUserUseCase) Execute(ctx context.Context, p dto.DeleteUserParams) error {
	ctx, span := trace.NewSpan(ctx, "user.deleteUser")
	defer span.End()

	if err := p.Validate(); err != nil {
		logger.ErrorF(ctx, "invalid params", logger.Fields{
			"params": p,
			"error":  err.Error(),
		})

		return err
	}

	usr, err := u.repo.Find(ctx, p.UserID)
	if err != nil {
		logger.ErrorF(ctx, "error while trying to find user", logger.Fields{
			"error":   err.Error(),
			"user_id": p.UserID,
		})
		if errors.Is(err, user.ErrNotFound) {
			return domainerror.New(domainerror.ResourceNotFound, "usere não encontrado", map[string]any{
				"user_id": p.UserID,
			})
		}

		return domainerror.Wrap(err, domainerror.DependecyError, "erro ao buscar usere", map[string]any{
			"user_id": p.UserID,
		})
	}

	if err := u.repo.Delete(ctx, usr); err != nil {
		logger.ErrorF(ctx, "error while trying to paginate users", logger.Fields{
			"error": err.Error(),
		})
		return domainerror.Wrap(err, domainerror.DependecyError, "erro ao deletar usere", map[string]any{
			"error":   err.Error(),
			"user_id": usr.ID,
		})
	}

	return nil
}
