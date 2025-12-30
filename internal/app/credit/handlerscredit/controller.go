package handlerscredit

import (
	"CrediGest/internal/app"
	"CrediGest/internal/app/credit/servicecredit"
	"CrediGest/internal/pkg"

	"github.com/gofiber/fiber/v2"
)

type CreditController struct {
	Service *servicecredit.CreditService
}

func (h *CreditController) GetAllCredits(c *fiber.Ctx) error {
	credits, err := h.Service.GetAllCredits()
	if err != nil {
		return pkg.ResponseJson(c, fiber.StatusInternalServerError, "Error fetching credits", "Database error", err.Error())
	}

	return pkg.ResponseJson(c, fiber.StatusOK, "Credits fetched successfully", "", credits)
}

func (h *CreditController) GetCreditByID(c *fiber.Ctx) error {
	id, err := pkg.ValidateParamsId(c)
	if err != nil {
		return pkg.ResponseJson(c, fiber.StatusBadRequest, "Invalid credit ID", "Validation error", err.Error())
	}

	credit, err := h.Service.GetCreditByID(id)
	if err != nil {
		return pkg.ResponseJson(c, fiber.StatusInternalServerError, "Error fetching credit", "Database error", err.Error())
	}

	return pkg.ResponseJson(c, fiber.StatusOK, "Credit fetched successfully", "", credit)
}

func (h *CreditController) GetCreditsByUserID(c *fiber.Ctx) error {
	id, err := pkg.ValidateParamsId(c)
	if err != nil {
		return pkg.ResponseJson(c, fiber.StatusBadRequest, "Invalid user ID", "Validation error", err.Error())
	}

	credits, err := h.Service.GetCreditsByUserID(id)
	if err != nil {
		return pkg.ResponseJson(c, fiber.StatusInternalServerError, "Error fetching credits for user", "Database error", err.Error())
	}

	return pkg.ResponseJson(c, fiber.StatusOK, "Credits for user fetched successfully", "", credits)
}

func (h *CreditController) CreateCredit(c *fiber.Ctx) error {
	var credit app.Credit

	if err := c.BodyParser(&credit); err != nil {
		return pkg.ResponseJson(c, fiber.StatusBadRequest, "Invalid request body", "Parsing error", err.Error())
	}

	credit, err := h.Service.CreateCredit(credit)

	if err != nil {
		return pkg.ResponseJson(c, fiber.StatusInternalServerError, "Error creating credit", "Database error", err.Error())
	}

	return pkg.ResponseJson(c, fiber.StatusCreated, "Credit created successfully", "", credit)
}

func (h *CreditController) ApproveCredit(c *fiber.Ctx) error {
	id, err := pkg.ValidateParamsId(c)
	if err != nil {
		return pkg.ResponseJson(c, fiber.StatusBadRequest, "Invalid credit ID", "Validation error", err.Error())
	}

	credit, err := h.Service.ApproveCredit(id)
	if err != nil {
		return pkg.ResponseJson(c, fiber.StatusInternalServerError, "Error approving credit", "Database error", err.Error())
	}

	return pkg.ResponseJson(c, fiber.StatusOK, "Credit approved successfully", "", credit)
}
