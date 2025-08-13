package context

import (
	"context"

	"github.com/uesleicarvalhoo/go-boilerplate/pkg/domainerror"
	"github.com/uesleicarvalhoo/go-boilerplate/user"
)

var UserContext contextKey = "user_context"

func ContextWithUser(ctx context.Context, u user.User) context.Context {
	return context.WithValue(ctx, UserContext, u)
}

func GetUser(ctx context.Context) (user.User, error) {
	v := ctx.Value(UserContext)
	if c, ok := v.(user.User); ok {
		return c, nil
	}

	return user.User{}, domainerror.New(domainerror.AutenticationNotFound, "user não localizado no contexto", nil)
}
