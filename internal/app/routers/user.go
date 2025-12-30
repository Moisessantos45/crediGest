package routers

import (
	"CrediGest/internal/app/client/handlersclient"

	"github.com/gofiber/fiber/v2"
)

func RegisterUserRoutes(group fiber.Router, handler *handlersclient.ClientController) {
	group.Get("", handler.GetAllUsers)
	group.Get("/session", handler.GetUserByEmail)
	group.Get("/:id", handler.GetUserByID)
	// group.Post("/", handler.CreateUser)
	// group.Post("/login", handler.GetUser)
	group.Put("/:id", handler.UpdateUser)
}
