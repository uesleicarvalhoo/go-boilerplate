package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/uesleicarvalhoo/go-boilerplate/internal/app/user/dto"
	"github.com/uesleicarvalhoo/go-boilerplate/internal/app/user/usecase"
	"github.com/uesleicarvalhoo/go-boilerplate/pkg/uuid"
	fixtureUser "github.com/uesleicarvalhoo/go-boilerplate/user/fixture"
	userMocks "github.com/uesleicarvalhoo/go-boilerplate/user/mocks"
)

func TestFiendUserUseCase_Execute(t *testing.T) {
	t.Parallel()

	userID := uuid.NextID()

	userBuilder := fixtureUser.AnyUser().
		WithID(userID).
		WithName("User 1").
		WithEmail("user1@email.com").
		WithActive(true)

	testCases := []struct {
		about        string
		userID       uuid.ID
		setupRepo    func(r *userMocks.Repository)
		expectedErr  string
		expectedResp dto.User
	}{
		{
			about:  "when repo fails",
			userID: userID,
			setupRepo: func(r *userMocks.Repository) {
				r.On("Find", mock.Anything, userID).
					Return(userBuilder.Build(), errors.New("db error"))
			},
			expectedErr: "[AQF004] error while to trying find user | cause: db error",
		},
		{
			about:  "when all is valid",
			userID: userID,
			setupRepo: func(r *userMocks.Repository) {
				r.On("Find", mock.Anything, userID).
					Return(userBuilder.Build(), nil)
			},
			expectedResp: dto.FromDomain(userBuilder.Build()),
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

			uc := usecase.NewFindUserUseCase(repo)

			// Action
			res, err := uc.Execute(context.Background(), tc.userID)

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
