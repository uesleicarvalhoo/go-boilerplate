package routes

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/uesleicarvalhoo/go-boilerplate/internal/app/user/dto"
	userDTO "github.com/uesleicarvalhoo/go-boilerplate/internal/app/user/dto"
	"github.com/uesleicarvalhoo/go-boilerplate/internal/app/user/dto/fixture"
	userMocks "github.com/uesleicarvalhoo/go-boilerplate/internal/app/user/mocks"
	"github.com/uesleicarvalhoo/go-boilerplate/internal/http/utils"
	"github.com/uesleicarvalhoo/go-boilerplate/pkg/domainerror"
	"github.com/uesleicarvalhoo/go-boilerplate/pkg/uuid"
	"github.com/uesleicarvalhoo/go-boilerplate/test"
)

func Test_listUsers(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		about           string
		query           string
		setupUC         func(uc *userMocks.ListUsersUseCase)
		expectedStatus  int
		expectedBody    *userDTO.PaginatedUsers
		expectedErrCode string
	}{
		{
			about: "when ok and pageSize default to 10",
			query: "?page=0&pageSize=0",
			setupUC: func(uc *userMocks.ListUsersUseCase) {
				resp := userDTO.PaginatedUsers{
					Users: []dto.User{
						fixture.AnyUser().Build(),
						fixture.AnyUser().Build(),
					},
					Total: 2,
					Pages: 1,
				}
				uc.
					On("Execute", mock.Anything, userDTO.ListUsersParams{Page: 0, PageSize: 10}).
					Return(resp, nil)
			},
			expectedStatus: http.StatusOK,
			expectedBody: &userDTO.PaginatedUsers{
				Users: []dto.User{
					fixture.AnyUser().Build(),
					fixture.AnyUser().Build(),
				},
				Total: 2,
				Pages: 1,
			},
		},
		{
			about: "when usecase returns dependency error",
			query: "?page=0&pageSize=10",
			setupUC: func(uc *userMocks.ListUsersUseCase) {
				err := domainerror.Wrap(errors.New("db error"), domainerror.DependecyError, "erro ao paginar useres", nil)
				uc.
					On("Execute", mock.Anything, userDTO.ListUsersParams{Page: 0, PageSize: 10}).
					Return(userDTO.PaginatedUsers{}, err)
			},
			expectedStatus:  http.StatusInternalServerError,
			expectedErrCode: string(domainerror.DependecyError),
		},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.about, func(t *testing.T) {
			t.Parallel()

			// Arrange
			uc := userMocks.NewListUsersUseCase(t)
			if tc.setupUC != nil {
				tc.setupUC(uc)
			}

			app := fiber.New()
			app.Get("/", listUsers(uc))

			// Action
			req := httptest.NewRequest(http.MethodGet, "/"+tc.query, nil)
			resp, err := app.Test(req)

			// Assert
			require.NoError(t, err)
			assert.Equal(t, tc.expectedStatus, resp.StatusCode)

			if tc.expectedBody != nil {
				var got userDTO.PaginatedUsers
				assert.NoError(t, json.NewDecoder(resp.Body).Decode(&got))
				assert.Equal(t, tc.expectedBody.Total, got.Total)
				assert.Equal(t, tc.expectedBody.Pages, got.Pages)
				assert.Len(t, got.Users, len(tc.expectedBody.Users))
			}
			if tc.expectedErrCode != "" {
				var apiErr utils.APIError
				assert.NoError(t, json.NewDecoder(resp.Body).Decode(&apiErr))
				assert.Equal(t, tc.expectedErrCode, apiErr.Code)
			}

			uc.AssertExpectations(t)
		})
	}
}

func Test_updateUser(t *testing.T) {
	t.Parallel()

	userID := uuid.NextID()
	newName := "New name"

	userBuilder := fixture.AnyUser().
		WithID(userID).
		WithName("old name")

	testCases := []struct {
		about           string
		id              string
		body            any
		setupUC         func(uc *userMocks.UpdateUserUseCase)
		expectedStatus  int
		expectedUser    *dto.User
		expectedErrCode string
	}{
		{
			about:           "when id is invalid uuid",
			id:              "not-a-uuid",
			body:            map[string]any{"name": newName},
			expectedStatus:  http.StatusUnprocessableEntity,
			expectedErrCode: string(domainerror.InvalidParams),
		},
		{
			about: "when usecase returns not found",
			id:    userID.String(),
			body:  map[string]any{"name": newName},
			setupUC: func(uc *userMocks.UpdateUserUseCase) {
				err := domainerror.New(domainerror.ResourceNotFound, "usere não encontrado", nil)
				uc.
					On("Execute", mock.Anything, mock.MatchedBy(func(p userDTO.UpdateUserParams) bool {
						return p.UserID == userID && p.Name != nil && *p.Name == newName
					})).
					Return(dto.User{}, err)
			},
			expectedStatus:  http.StatusNotFound,
			expectedErrCode: string(domainerror.ResourceNotFound),
		},
		{
			about: "when ok",
			id:    userID.String(),
			body:  map[string]any{"name": newName},
			setupUC: func(uc *userMocks.UpdateUserUseCase) {
				uc.
					On("Execute", mock.Anything, mock.MatchedBy(func(p userDTO.UpdateUserParams) bool {
						return p.UserID == userID && p.Name != nil && *p.Name == newName
					})).
					Return(userBuilder.WithName(newName).Build(), nil)
			},
			expectedStatus: http.StatusOK,
			expectedUser:   test.Ptr(userBuilder.WithName(newName).Build()),
		},
	}

	for _, tc := range testCases {
		tc := tc

		t.Run(tc.about, func(t *testing.T) {
			t.Parallel()

			// Arrange
			uc := userMocks.NewUpdateUserUseCase(t)
			if tc.setupUC != nil {
				tc.setupUC(uc)
			}

			app := fiber.New()
			app.Post("/:id", updateUser(uc))

			var body []byte
			if tc.body != nil {
				body, _ = json.Marshal(tc.body)
			}

			// Action
			req := httptest.NewRequest(http.MethodPost, "/"+tc.id, bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")

			// Assert
			resp, err := app.Test(req)
			require.NoError(t, err)
			assert.Equal(t, tc.expectedStatus, resp.StatusCode)

			if tc.expectedUser != nil {
				var c dto.User
				require.NoError(t, json.NewDecoder(resp.Body).Decode(&c))
				assert.Equal(t, tc.expectedUser.ID, c.ID)
				assert.Equal(t, tc.expectedUser.Name, c.Name)
				assert.Equal(t, tc.expectedUser.Email, c.Email)
				assert.Equal(t, tc.expectedUser.Active, c.Active)
			}

			if tc.expectedErrCode != "" {
				var apiErr utils.APIError
				assert.NoError(t, json.NewDecoder(resp.Body).Decode(&apiErr))
				assert.Equal(t, tc.expectedErrCode, apiErr.Code)
			}

			uc.AssertExpectations(t)
		})
	}
}

func Test_deleteUser(t *testing.T) {
	t.Parallel()

	userID := uuid.NextID()

	testCases := []struct {
		about           string
		id              string
		setupUC         func(uc *userMocks.DeleteUserUseCase)
		expectedStatus  int
		expectedErrCode string
	}{
		{
			about:           "when id is invalid uuid",
			id:              "invalid",
			expectedStatus:  http.StatusUnprocessableEntity,
			expectedErrCode: string(domainerror.InvalidParams),
		},
		{
			about: "when usecase returns dependency error",
			id:    userID.String(),
			setupUC: func(uc *userMocks.DeleteUserUseCase) {
				err := domainerror.Wrap(errors.New("db error"), domainerror.DependecyError, "erro ao deletar usere", nil)
				uc.
					On("Execute", mock.Anything, userDTO.DeleteUserParams{UserID: userID}).
					Return(err)
			},
			expectedStatus:  http.StatusInternalServerError,
			expectedErrCode: string(domainerror.DependecyError),
		},
		{
			about: "when ok",
			id:    userID.String(),
			setupUC: func(uc *userMocks.DeleteUserUseCase) {
				uc.
					On("Execute", mock.Anything, userDTO.DeleteUserParams{UserID: userID}).
					Return(nil)
			},
			expectedStatus: http.StatusNoContent,
		},
	}

	for _, tc := range testCases {
		tc := tc

		t.Run(tc.about, func(t *testing.T) {
			t.Parallel()

			// Arrange
			uc := userMocks.NewDeleteUserUseCase(t)
			if tc.setupUC != nil {
				tc.setupUC(uc)
			}

			app := fiber.New()
			app.Delete("/:id", deleteUser(uc))

			// Action
			req := httptest.NewRequest(http.MethodDelete, "/"+tc.id, nil)

			resp, err := app.Test(req)
			require.NoError(t, err)

			// Assert
			assert.Equal(t, tc.expectedStatus, resp.StatusCode)

			if tc.expectedErrCode != "" {
				var apiErr utils.APIError
				assert.NoError(t, json.NewDecoder(resp.Body).Decode(&apiErr))
				assert.Equal(t, tc.expectedErrCode, apiErr.Code)
			}

			uc.AssertExpectations(t)
		})
	}
}
