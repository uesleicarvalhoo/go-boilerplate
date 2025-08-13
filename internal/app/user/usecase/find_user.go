package usecase

import (
	"context"
	"errors"

	usecase "github.com/uesleicarvalhoo/go-boilerplate/internal/app/user"
	"github.com/uesleicarvalhoo/go-boilerplate/internal/app/user/dto"
	"github.com/uesleicarvalhoo/go-boilerplate/pkg/domainerror"
	"github.com/uesleicarvalhoo/go-boilerplate/pkg/logger"
	"github.com/uesleicarvalhoo/go-boilerplate/pkg/trace"
	"github.com/uesleicarvalhoo/go-boilerplate/pkg/uuid"
	"github.com/uesleicarvalhoo/go-boilerplate/user"
)

type findUserUseCase struct {
	repo user.Repository
}

func NewFindUserUseCase(repo user.Repository) usecase.FindUserUseCase {
	return &findUserUseCase{
		repo: repo,
	}
}

func (u *findUserUseCase) Execute(ctx context.Context, id uuid.ID) (dto.User, error) {
	ctx, span := trace.NewSpan(ctx, "user.FindUser")
	defer span.End()

	usr, err := u.repo.Find(ctx, id)
	if err != nil {
		logger.ErrorF(ctx, "error while trying to find user", logger.Fields{
			"error":   err.Error(),
			"user_id": id,
		})

		if errors.Is(err, user.ErrNotFound) {
			return dto.User{}, domainerror.New(domainerror.ResourceNotFound, "usere não encontrado", map[string]any{
				"user_id": id,
			})
		}

		return dto.User{}, domainerror.Wrap(err, domainerror.DependecyError, "error while to trying find user", map[string]any{
			"user_id": id,
			"error":   err,
		})
	}

	return dto.FromDomain(usr), nil
}
