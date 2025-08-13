package usecase_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/uesleicarvalhoo/go-boilerplate/internal/app/auth/dto"
	"github.com/uesleicarvalhoo/go-boilerplate/internal/app/auth/dto/fixture"
	usecase "github.com/uesleicarvalhoo/go-boilerplate/internal/app/auth/usecase"
	mocksCache "github.com/uesleicarvalhoo/go-boilerplate/pkg/cache/mocks"
	"github.com/uesleicarvalhoo/go-boilerplate/pkg/uuid"
	"github.com/uesleicarvalhoo/go-boilerplate/role"
	"github.com/uesleicarvalhoo/go-boilerplate/role/mocks"
	fixtureUser "github.com/uesleicarvalhoo/go-boilerplate/user/fixture"
)

func TestAuthorizeUseCase_Execute(t *testing.T) {
	t.Parallel()

	userID := uuid.NextID()
	userRole := role.RoleUser
	resource := role.ResourceUser
	cacheDuration := time.Minute

	// Parâmetros básicos
	userBuilder := fixtureUser.AnyUser().
		WithRole(role.Role(userRole)).
		WithID(userID)

	paramsBuilder := fixture.AnyAuthorizeParams().
		WithUser(userBuilder.Build()).
		WithAction(role.ActionRead).
		WithResource(role.ResourceUser)

	testCases := []struct {
		about         string
		setupRepo     func(repo *mocks.Repository)
		setupCache    func(cache *mocksCache.Cache)
		params        dto.AuthorizeParams
		cacheExpTime  time.Duration
		expectedError string
	}{
		{
			about:        "when role not found in repo",
			params:       paramsBuilder.Build(),
			cacheExpTime: cacheDuration,
			setupCache: func(cache *mocksCache.Cache) {
				cache.On("Get", mock.Anything, fmt.Sprintf("role-permissions:%s", userRole)).
					Return(nil, nil)
			},
			setupRepo: func(repo *mocks.Repository) {
				repo.On("FindPermissions", mock.Anything, userRole).
					Return(nil, &role.ErrNotFound{Name: string(userRole)})
			},
			expectedError: "[AQF003] role não encontrada",
		},
		{
			about:        "when repo returns generic error",
			params:       paramsBuilder.Build(),
			cacheExpTime: cacheDuration,
			setupCache: func(cache *mocksCache.Cache) {
				cache.On("Get", mock.Anything, fmt.Sprintf("role-permissions:%s", userRole)).
					Return(nil, nil)
			},
			setupRepo: func(repo *mocks.Repository) {
				repo.On("FindPermissions", mock.Anything, userRole).
					Return(nil, errors.New("i'm a repository error"))
			},
			expectedError: "[AQF004] ocorreu um erro ao obter as permissões | cause: i'm a repository error",
		},
		{
			about:        "when role is admin, should by pass permissions",
			cacheExpTime: cacheDuration,
			params: paramsBuilder.WithUser(
				userBuilder.
					WithRole(role.RoleAdmin).
					Build(),
			).Build(),
			setupCache: func(cache *mocksCache.Cache) {
				cache.On("Get", mock.Anything, fmt.Sprintf("role-permissions:%s", role.RoleAdmin)).
					Return(nil, nil)
				cache.On("Set", mock.Anything, fmt.Sprintf("role-permissions:%s", role.RoleAdmin), mock.Anything, cacheDuration).
					Return(nil)
			},
			setupRepo: func(repo *mocks.Repository) {
				repo.On("FindPermissions", mock.Anything, role.RoleAdmin).
					Return([]role.Permission{}, nil)
			},
			expectedError: "",
		},
		{
			about:        "when has manage permission, and require manage",
			cacheExpTime: cacheDuration,
			params:       paramsBuilder.WithAction(role.ActionManage).Build(),
			setupCache: func(cache *mocksCache.Cache) {
				cache.On("Get", mock.Anything, fmt.Sprintf("role-permissions:%s", userRole)).
					Return(nil, nil)
				cache.On("Set", mock.Anything, fmt.Sprintf("role-permissions:%s", userRole), mock.Anything, cacheDuration).Return(nil)
			},
			setupRepo: func(repo *mocks.Repository) {
				repo.On("FindPermissions", mock.Anything, userRole).
					Return([]role.Permission{
						{Resource: resource, Action: role.ActionManage},
					}, nil)
			},
			expectedError: "",
		},
		{
			about:        "when has manage permission, and require read",
			cacheExpTime: cacheDuration,
			params:       paramsBuilder.WithAction(role.ActionRead).Build(),
			setupCache: func(cache *mocksCache.Cache) {
				cache.On("Get", mock.Anything, fmt.Sprintf("role-permissions:%s", userRole)).
					Return(nil, nil)
				cache.On("Set", mock.Anything, fmt.Sprintf("role-permissions:%s", userRole), mock.Anything, cacheDuration).Return(nil)
			},
			setupRepo: func(repo *mocks.Repository) {
				repo.On("FindPermissions", mock.Anything, userRole).
					Return([]role.Permission{
						{Resource: resource, Action: role.ActionManage},
					}, nil)
			},
			expectedError: "",
		},
		{
			about:        "when has manage permission, and require write",
			cacheExpTime: cacheDuration,
			params:       paramsBuilder.WithAction(role.ActionWrite).Build(),
			setupCache: func(cache *mocksCache.Cache) {
				cache.On("Get", mock.Anything, fmt.Sprintf("role-permissions:%s", userRole)).
					Return(nil, nil)
				cache.On("Set", mock.Anything, fmt.Sprintf("role-permissions:%s", userRole), mock.Anything, cacheDuration).Return(nil)
			},
			setupRepo: func(repo *mocks.Repository) {
				repo.On("FindPermissions", mock.Anything, userRole).
					Return([]role.Permission{
						{Resource: resource, Action: role.ActionManage},
					}, nil)
			},
			expectedError: "",
		},
		{
			about:        "when has exact permission",
			cacheExpTime: cacheDuration,
			params:       paramsBuilder.WithAction(role.ActionRead).Build(),
			setupCache: func(cache *mocksCache.Cache) {
				cache.On("Get", mock.Anything, fmt.Sprintf("role-permissions:%s", userRole)).
					Return(nil, nil)
				cache.On("Set", mock.Anything, fmt.Sprintf("role-permissions:%s", userRole), mock.Anything, cacheDuration).Return(nil)
			},
			setupRepo: func(repo *mocks.Repository) {
				repo.On("FindPermissions", mock.Anything, userRole).
					Return([]role.Permission{
						{Resource: resource, Action: role.ActionRead},
					}, nil)
			},
			expectedError: "",
		},
		{
			about:        "when has permission to write and require read",
			params:       paramsBuilder.WithAction(role.ActionRead).Build(),
			cacheExpTime: cacheDuration,
			setupCache: func(cache *mocksCache.Cache) {
				cache.On("Get", mock.Anything, fmt.Sprintf("role-permissions:%s", userRole)).
					Return(nil, nil)
				cache.On("Set", mock.Anything, fmt.Sprintf("role-permissions:%s", userRole), mock.Anything, cacheDuration).Return(nil)
			},
			setupRepo: func(repo *mocks.Repository) {
				repo.On("FindPermissions", mock.Anything, userRole).
					Return([]role.Permission{
						{Resource: resource, Action: role.ActionWrite},
					}, nil)
			},
			expectedError: "",
		},
		{
			about:        "when no permission matches",
			params:       paramsBuilder.WithUser(userBuilder.Build()).WithResource(role.Resource("fake")).Build(),
			cacheExpTime: cacheDuration,
			setupCache: func(cache *mocksCache.Cache) {
				cache.On("Get", mock.Anything, fmt.Sprintf("role-permissions:%s", userRole)).
					Return(nil, nil)
				cache.On("Set", mock.Anything, fmt.Sprintf("role-permissions:%s", userRole), mock.Anything, cacheDuration).Return(nil)
			},
			setupRepo: func(repo *mocks.Repository) {
				repo.On("FindPermissions", mock.Anything, userRole).
					Return([]role.Permission{
						{Resource: role.ResourceUser, Action: role.ActionManage},
					}, nil)
			},
			expectedError: "[AQF005] permissão negada",
		},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.about, func(t *testing.T) {
			t.Parallel()

			// Arrange
			repo := mocks.NewRepository(t)
			if tc.setupRepo != nil {
				tc.setupRepo(repo)
			}

			cache := mocksCache.NewCache(t)
			if tc.setupCache != nil {
				tc.setupCache(cache)
			}

			uc := usecase.NewAuthorizeUseCase(repo, cache, tc.cacheExpTime)

			// Action
			err := uc.Execute(context.Background(), tc.params)
			time.Sleep(time.Microsecond * 100) // Wait goroutine complete
			// Assert
			if tc.expectedError != "" {
				assert.EqualError(t, err, tc.expectedError)
			} else {
				assert.NoError(t, err)
			}

			repo.AssertExpectations(t)
		})
	}
}
