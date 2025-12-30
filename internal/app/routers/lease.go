package routers

import (
	"CrediGest/internal/app/lease/handlerslease"

	"github.com/gofiber/fiber/v2"
)

func RegisterLeaseRoutes(group fiber.Router, handler *handlerslease.LeaseController) {
	group.Get("/", handler.GetAllLeases)
	group.Get("/user/:id", handler.GetByIdUser)
	group.Get("/account/:id", handler.GetLeasesByAccountNumber)
	group.Get("/document/:id", handler.GetLeaseDocument)
	group.Get("/:id", handler.GetLeaseByID)
}
