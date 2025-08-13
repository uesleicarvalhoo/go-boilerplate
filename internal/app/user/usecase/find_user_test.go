package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/uesleicarvalhoo/go-boilerplate/internal/app/user/dto"
	fixtureDTO "github.com/uesleicarvalhoo/go-boilerplate/internal/app/user/dto/fixture"
	"github.com/uesleicarvalhoo/go-boilerplate/internal/app/user/usecase"
	"github.com/uesleicarvalhoo/go-boilerplate/pkg/uuid"
	"github.com/uesleicarvalhoo/go-boilerplate/user"
	fixtureUser "github.com/uesleicarvalhoo/go-boilerplate/user/fixture"
	userMocks "github.com/uesleicarvalhoo/go-boilerplate/user/mocks"
)

func TestUpdateUserUseCase_Execute(t *testing.T) {
	t.Parallel()

	userID := uuid.NextID()

	paramsBuilder := fixtureDTO.AnyUpdateUserParams().
		WithUserID(userID)

	userBuilder := fixtureUser.AnyUser().
		WithID(userID).
		WithName("User 1").
		WithEmail("user1@email.com").
		WithActive(true)

	dtoBuilder := fixtureDTO.AnyUser().
		WithID(userID).
		WithName("User 1").
		WithEmail("user1@email.com").
		WithActive(true)

	// values for update
	newName := "New Name"
	newActive := false

	testCases := []struct {
		about        string
		params       dto.UpdateUserParams
		setupRepo    func(r *userMocks.Repository)
		expectedErr  string
		expectedResp dto.User
	}{
		{
			about:       "when params are invalid",
			params:      paramsBuilder.WithUserID(uuid.Nil).Build(),
			expectedErr: "[AQF002] userId: campo inválido",
		},
		{
			about:  "when repo update fails",
			params: paramsBuilder.WithName(newName).WithActive(newActive).Build(),
			setupRepo: func(r *userMocks.Repository) {
				r.On("Find", mock.Anything, userID).
					Return(userBuilder.Build(), nil)

				r.On("Update", mock.Anything, mock.MatchedBy(func(c user.User) bool {
					return c.ID == userID && c.Name == newName && c.Active == newActive
				})).
					Return(errors.New("db error"))
			},
			expectedErr: "[AQF004] failed to update user | cause: db error",
		},
		{
			about:  "when all is valid",
			params: paramsBuilder.WithName(newName).WithActive(newActive).Build(),
			setupRepo: func(r *userMocks.Repository) {
				r.On("Find", mock.Anything, userID).
					Return(userBuilder.Build(), nil)

				r.On("Update", mock.Anything, mock.MatchedBy(func(c user.User) bool {
					return c.ID == userID && c.Name == newName && c.Active == newActive
				})).
					Return(nil)
			},
			expectedResp: dtoBuilder.WithName(newName).WithActive(newActive).Build(),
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

			uc := usecase.NewUpdateUserUseCase(repo)

			// Action
			res, err := uc.Execute(context.Background(), tc.params)

			// Assert
			if tc.expectedErr != "" {
				assert.Equal(t, dto.User{}, res)
				assert.EqualError(t, err, tc.expectedErr)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.expectedResp, res)
			}

			repo.AssertExpectations(t)
		})
	}
}
