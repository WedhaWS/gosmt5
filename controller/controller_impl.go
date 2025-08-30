package controller

import (
	"github.com/gofiber/fiber/v2"
	"ArthaFreestyle/go-fiber/service"
)

type ControllerImpl struct{
	service service.UserService
}

func(c *ControllerImpl)Create(C *fiber.Ctx){
	
}