package main

import (
	"context"

	"github.com/uesleicarvalhoo/go-boilerplate/config"
	"github.com/uesleicarvalhoo/go-boilerplate/internal/http"
	"github.com/uesleicarvalhoo/go-boilerplate/internal/ioc"
	"github.com/uesleicarvalhoo/go-boilerplate/pkg/logger"
	"github.com/uesleicarvalhoo/go-boilerplate/pkg/trace"
)

func main() {
	provider, err := trace.NewProvider(
		trace.ProviderConfig{
			Endpoint:       config.GetString("TRACER_ENDPOINT"),
			ServiceName:    config.GetString("SERVICE_NAME"),
			ServiceVersion: config.GetString("SERVICE_VERSION"),
			Environment:    config.GetString("ENVIRONMENT"),
			Disabled:       !config.GetBool("TRACE_ENABLED"),
		})
	if err != nil {
		logger.Fatal(context.Background(), "couldn't connect to provider: %s", err)
	}
	defer provider.Close(context.Background())

	authenticateUc := ioc.AuthenticateUseCase()
	authorizeUc := ioc.AuthorizeUseCase()
	signInUc := ioc.SignInUseCase()
	signUpUc := ioc.SignUpUseCase()
	refreshTokenUc := ioc.RefreshTokenUseCase()
	findUsersUc := ioc.FindUserUseCase()
	listUsersUc := ioc.ListUsersUseCase()
	updateUserUc := ioc.UpdateUsersUseCase()
	deleteUserUc := ioc.DeleteUserUseCase()

	err = http.StartHttpServer(http.Options{
		ServiceName: config.GetString("SERVICE_NAME"),
		Port:        config.GetInt("HTTP_SERVER_PORT"),
	},
		authenticateUc,
		authorizeUc,
		signInUc,
		signUpUc,
		refreshTokenUc,
		findUsersUc,
		listUsersUc,
		updateUserUc,
		deleteUserUc,
	)
	if err != nil {
		panic(err)
	}
}
