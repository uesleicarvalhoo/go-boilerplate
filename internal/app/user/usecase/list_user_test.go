package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/uesleicarvalhoo/go-boilerplate/internal/app/user/dto"
	"github.com/uesleicarvalhoo/go-boilerplate/internal/app/user/dto/fixture"
	fixtureDTO "github.com/uesleicarvalhoo/go-boilerplate/internal/app/user/dto/fixture"
	"github.com/uesleicarvalhoo/go-boilerplate/internal/app/user/usecase"
	"github.com/uesleicarvalhoo/go-boilerplate/pkg/uuid"
	"github.com/uesleicarvalhoo/go-boilerplate/user"
	fixtureUser "github.com/uesleicarvalhoo/go-boilerplate/user/fixture"
	userMocks "github.com/uesleicarvalhoo/go-boilerplate/user/mocks"
)

func TestListUsersUseCase_Execute(t *testing.T) {
	t.Parallel()

	paramsBuilder := fixtureDTO.AnyListUsersParams().
		WithPage(0).
		WithPageSize(2)

	userID := uuid.NextID()

	userBuilder := fixtureUser.AnyUser().
		WithID(userID).
		WithName("user 1").
		WithEmail("user1@email.com").
		WithActive(true)

	dtoBuilder := fixture.AnyUser().
		WithID(userID).
		WithName("user 1").
		WithEmail("user1@email.com").
		WithActive(true)

	testCases := []struct {
		about        string
		params       dto.ListUsersParams
		setupRepo    func(r *userMocks.Repository)
		expectedErr  string
		expectedResp dto.PaginatedUsers
	}{
		{
			about:       "when params are invalid",
			params:      paramsBuilder.WithPage(-1).Build(),
			expectedErr: "[AQF002] page: não pode ser negativo",
		},
		{
			about:  "when repo paginate fails",
			params: paramsBuilder.Build(),
			setupRepo: func(r *userMocks.Repository) {
				r.On("Paginate", mock.Anything, 0, 2).
					Return([]user.User{}, 0, errors.New("db error"))
			},
			expectedErr: "[AQF004] erro ao paginar useres | cause: db error",
		},
		{
			about:  "when pageSize is zero it defaults to 10",
			params: fixtureDTO.AnyListUsersParams().WithPage(0).WithPageSize(0).Build(),
			setupRepo: func(r *userMocks.Repository) {
				r.On("Paginate", mock.Anything, 0, 10).
					Return([]user.User{userBuilder.Build()}, 11, nil)
			},
			expectedResp: dto.PaginatedUsers{
				Users: []dto.User{dtoBuilder.Build()},
				Total: 11,
				Pages: 2,
			},
		},
		{
			about:  "when all is valid",
			params: paramsBuilder.Build(),
			setupRepo: func(r *userMocks.Repository) {
				r.On("Paginate", mock.Anything, 0, 2).
					Return([]user.User{userBuilder.Build(), userBuilder.Build()}, 5, nil)
			},
			expectedResp: dto.PaginatedUsers{
				Users: []dto.User{dtoBuilder.Build(), dtoBuilder.Build()},
				Total: 5,
				Pages: 3,
			},
		},
	}

	for _, tc := range testCases {
		tc := tc

		t.Run(tc.about, func(t *testing.T) {
			t.Parallel()

			// Arrange
			repo := userMocks.NewRepository(t)
			if tc.setupRepo != nil {
				tc.setupRepo(repo)
			}

			uc := usecase.NewListUsersUseCase(repo)

			// Action
			res, err := uc.Execute(context.Background(), tc.params)

			// Assert
			if tc.expectedErr != "" {
				assert.Equal(t, dto.PaginatedUsers{}, res)
				assert.EqualError(t, err, tc.expectedErr)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.expectedResp, res)
			}

			repo.AssertExpectations(t)
		})
	}
}
