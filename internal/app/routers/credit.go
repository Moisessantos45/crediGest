package routers

import (
	"CrediGest/internal/app/credit/handlerscredit"

	"github.com/gofiber/fiber/v2"
)

func RegisterCreditRoutes(group fiber.Router, handler *handlerscredit.CreditController) {
	group.Get("/", handler.GetAllCredits)
	group.Get("/user/:id", handler.GetCreditsByUserID)
	group.Get("/:id", handler.GetCreditByID)
	group.Post("/", handler.CreateCredit)
	group.Put("/approve/:id", handler.ApproveCredit)
}
