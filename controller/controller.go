package controller

import (
	"github.com/gofiber/fiber/v2"
)


type UserController interface{
	Create(C *fiber.Ctx)
	Update(C *fiber.Ctx)
	Delete(C *fiber.Ctx)
	FindById(C *fiber.Ctx)
	FindAll(C *fiber.Ctx)
}