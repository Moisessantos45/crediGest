package routers

import (
	"CrediGest/internal/app/payment/handlerspayment"

	"github.com/gofiber/fiber/v2"
)

func RegisterPaymentRoutes(group fiber.Router, handle *handlerspayment.PaymentController) {

	group.Get("/", handle.GetAllPayments)
	group.Get("/lease/:id", handle.GetPaymentsByLeaseID)
	group.Get("/:id", handle.GetPaymentByID)
	group.Put("/:id", handle.MakePayments)
}
