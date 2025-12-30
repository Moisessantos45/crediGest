package handlerspayment

import (
	"CrediGest/internal/app/payment/servicepayment"
	"CrediGest/internal/pkg"

	"github.com/gofiber/fiber/v2"
)

type PaymentController struct {
	Service *servicepayment.PaymentService
}

func (h *PaymentController) GetAllPayments(c *fiber.Ctx) error {

	payments, err := h.Service.GetAllPayments()
	if err != nil {
		return pkg.ResponseJson(c, fiber.StatusInternalServerError, "Error fetching payments", "Database error", err.Error())
	}

	return pkg.ResponseJson(c, fiber.StatusOK, "Payments fetched successfully", "", payments)
}

func (h *PaymentController) GetPaymentByID(c *fiber.Ctx) error {
	id, err := pkg.ValidateParamsId(c)
	if err != nil {
		return pkg.ResponseJson(c, fiber.StatusBadRequest, "Invalid payment ID", "Validation error", err.Error())
	}

	payment, err := h.Service.GetPaymentByID(id)
	if err != nil {
		return pkg.ResponseJson(c, fiber.StatusInternalServerError, "Error fetching payment", "Database error", err.Error())
	}

	return pkg.ResponseJson(c, fiber.StatusOK, "Payment fetched successfully", "", payment)
}

func (h *PaymentController) GetPaymentsByLeaseID(c *fiber.Ctx) error {
	leaseID, err := pkg.ValidateParamsId(c)
	if err != nil {
		return pkg.ResponseJson(c, fiber.StatusBadRequest, "Invalid lease ID", "Validation error", err.Error())
	}

	payments, err := h.Service.GetPaymentsByLeaseID(leaseID)
	if err != nil {
		return pkg.ResponseJson(c, fiber.StatusInternalServerError, "Error fetching payments for lease", "Database error", err.Error())
	}

	return pkg.ResponseJson(c, fiber.StatusOK, "Payments for lease fetched successfully", "", payments)
}

func (h *PaymentController) MakePayments(c *fiber.Ctx) error {
	id, err := pkg.ValidateParamsIdString(c)

	payment, err := h.Service.MakePayment(id)
	if err != nil {
		return pkg.ResponseJson(c, fiber.StatusInternalServerError, "Error making payment", "Database error", err.Error())
	}

	return pkg.ResponseJson(c, fiber.StatusCreated, "Payments created successfully", "", payment)
}
