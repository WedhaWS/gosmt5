package app

import (
	"ArthaFreestyle/go-fiber/controller"
	"github.com/gofiber/fiber/v2"
)

func NewRouter(UserController controller.UserController) *fiber.App{
	app := fiber.New()

	app.Post("/users",UserController.Create)
	app.Put("/users/:id",UserController.Update)
	app.Delete("/users/:id",UserController.Delete)
	app.Get("/users/:id",UserController.FindById)
	app.Get("/users",UserController.FindAll)

	return app
}