package usecase

import (
	"context"

	usecase "github.com/uesleicarvalhoo/go-boilerplate/internal/app/user"
	"github.com/uesleicarvalhoo/go-boilerplate/internal/app/user/dto"
	"github.com/uesleicarvalhoo/go-boilerplate/pkg/domainerror"
	"github.com/uesleicarvalhoo/go-boilerplate/pkg/logger"
	"github.com/uesleicarvalhoo/go-boilerplate/pkg/trace"
	"github.com/uesleicarvalhoo/go-boilerplate/user"
)

type listUsersUseCase struct {
	repo user.Repository
}

func NewListUsersUseCase(repo user.Repository) usecase.ListUsersUseCase {
	return &listUsersUseCase{
		repo: repo,
	}
}

func (u *listUsersUseCase) Execute(ctx context.Context, p dto.ListUsersParams) (dto.PaginatedUsers, error) {
	ctx, span := trace.NewSpan(ctx, "user.ListUsers")
	defer span.End()

	if p.PageSize == 0 {
		p.PageSize = 10
	}

	if p.PageSize == 0 {
		p.PageSize = 10
	}

	if err := p.Validate(); err != nil {
		logger.ErrorF(ctx, "invalid params", logger.Fields{
			"params": p,
			"error":  err.Error(),
		})

		return dto.PaginatedUsers{}, err
	}

	uu, total, err := u.repo.Paginate(ctx, p.Page, p.PageSize)
	if err != nil {
		logger.ErrorF(ctx, "error while trying to paginate users", logger.Fields{
			"error": err.Error(),
		})
		return dto.PaginatedUsers{}, domainerror.Wrap(err, domainerror.DependecyError, "erro ao paginar useres", map[string]any{
			"error":  err.Error(),
			"params": p,
		})
	}

	cc := make([]dto.User, 0, len(uu))
	for _, u := range uu {
		cc = append(cc, dto.FromDomain(u))
	}

	pages := (total + p.PageSize - 1) / p.PageSize

	return dto.PaginatedUsers{
		Users: cc,
		Total: total,
		Pages: pages,
	}, nil
}
