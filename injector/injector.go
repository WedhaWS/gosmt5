//go:build wireinject
// +build wireinject

package injector

import (
	"WedhaWS/go-fiber/app"
	"WedhaWS/go-fiber/controller"
	"WedhaWS/go-fiber/repository"
	"WedhaWS/go-fiber/service"

	"github.com/go-playground/validator"
	"github.com/google/wire"
)

func InitializedService() controller.UserController {
	wire.Build(
		app.NewDB,
		validator.New,
		repository.NewUsersRepository,
		service.NewUserService,
		controller.NewController,
	)

	return nil
}