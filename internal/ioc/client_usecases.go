package ioc

import (
	"sync"

	"github.com/uesleicarvalhoo/go-boilerplate/internal/app/user"
	"github.com/uesleicarvalhoo/go-boilerplate/internal/app/user/usecase"
)

var (
	findUserUcOnce sync.Once
	findUserUc     user.FindUserUseCase
)

func FindUserUseCase() user.FindUserUseCase {
	findUserUcOnce.Do(func() {
		findUserUc = usecase.NewFindUserUseCase(UserRepository())
	})
	return findUserUc
}

var (
	listUsersUcOnce sync.Once
	listUsersUc     user.ListUsersUseCase
)

func ListUsersUseCase() user.ListUsersUseCase {
	listUsersUcOnce.Do(func() {
		listUsersUc = usecase.NewListUsersUseCase(UserRepository())
	})

	return listUsersUc
}

var (
	updateUserUcOnce sync.Once
	updateUsersUc    user.UpdateUserUseCase
)

func UpdateUsersUseCase() user.UpdateUserUseCase {
	updateUserUcOnce.Do(func() {
		updateUsersUc = usecase.NewUpdateUserUseCase(UserRepository())
	})

	return updateUsersUc
}

var (
	deleteUserUcOnce sync.Once
	deleteUserUc     user.DeleteUserUseCase
)

func DeleteUserUseCase() user.DeleteUserUseCase {
	deleteUserUcOnce.Do(func() {
		deleteUserUc = usecase.NewDeleteUserUseCase(UserRepository())
	})

	return deleteUserUc
}
