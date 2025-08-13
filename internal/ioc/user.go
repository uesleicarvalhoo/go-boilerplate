package ioc

import (
	"sync"

	"github.com/uesleicarvalhoo/go-boilerplate/user"
	"github.com/uesleicarvalhoo/go-boilerplate/user/postgres"
)

var (
	userRepo     user.Repository
	userRepoOnce sync.Once
)

func UserRepository() user.Repository {
	userRepoOnce.Do(func() {
		userRepo = postgres.NewRepository(Database())
	})

	return userRepo
}
