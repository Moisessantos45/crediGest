package handlerslease

import (
	"CrediGest/internal/app/lease/servicelease"
	"CrediGest/internal/pkg"
	"fmt"
	"os"
	"path/filepath"

	"github.com/gofiber/fiber/v2"
)

type LeaseController struct {
	Service *servicelease.LeaseService
}

func (h *LeaseController) GetAllLeases(c *fiber.Ctx) error {

	leases, err := h.Service.GetAllLeases()
	if err != nil {
		return pkg.ResponseJson(c, fiber.StatusInternalServerError, "Error fetching leases", "Database error", err.Error())
	}

	return pkg.ResponseJson(c, fiber.StatusOK, "Leases fetched successfully", "", leases)
}

func (h *LeaseController) GetLeaseByID(c *fiber.Ctx) error {
	id, err := pkg.ValidateParamsId(c)
	if err != nil {
		return pkg.ResponseJson(c, fiber.StatusBadRequest, "Invalid lease ID", "Validation error", err.Error())
	}

	lease, err := h.Service.GetLeaseByID(id)
	if err != nil {
		return pkg.ResponseJson(c, fiber.StatusInternalServerError, "Error fetching lease", "Database error", err.Error())
	}

	return pkg.ResponseJson(c, fiber.StatusOK, "Lease fetched successfully", "", lease)
}

func (h *LeaseController) GetLeasesByAccountNumber(c *fiber.Ctx) error {
	accountNumber, err := pkg.ValidateParamsIdString(c)
	if err != nil {
		return pkg.ResponseJson(c, fiber.StatusBadRequest, "Invalid account number", "Validation error", err.Error())
	}

	leases, err := h.Service.GetLeasesByAccountNumber(accountNumber)
	if err != nil {
		return pkg.ResponseJson(c, fiber.StatusInternalServerError, "Error fetching leases for account", "Database error", err.Error())
	}

	return pkg.ResponseJson(c, fiber.StatusOK, "Leases for account fetched successfully", "", leases)
}

func (h *LeaseController) GetByIdUser(c *fiber.Ctx) error {
	id, err := pkg.ValidateParamsId(c)
	if err != nil {
		return pkg.ResponseJson(c, fiber.StatusBadRequest, "Invalid user ID", "Validation error", err.Error())
	}

	lease, err := h.Service.GetByIdUser(id)
	if err != nil {
		return pkg.ResponseJson(c, fiber.StatusInternalServerError, "Error fetching lease for user", "Database error", err.Error())
	}

	return pkg.ResponseJson(c, fiber.StatusOK, "Lease for user fetched successfully", "", lease)
}

func (h *LeaseController) GetLeaseDocument(c *fiber.Ctx) error {
	id, err := pkg.ValidateParamsId(c)

	if err != nil {
		return pkg.ResponseJson(c, fiber.StatusBadRequest, "Invalid user ID", "Validation error", err.Error())
	}

	lease, err := h.Service.GetLeaseByID(id)
	if err != nil {
		return pkg.ResponseJson(c, fiber.StatusInternalServerError, "Error fetching lease", "Database error", err.Error())
	}

	pathComplete := lease.UrlDocument

	if _, err := os.Stat(pathComplete); os.IsNotExist(err) {
		return c.Status(fiber.StatusNotFound).SendString("Archivo no encontrado")
	}

	// Establece las cabeceras para forzar la descarga
	c.Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filepath.Base(pathComplete)))

	// Envía el archivo usando c.SendFile()
	// Este método es muy eficiente y maneja todo por ti
	return c.SendFile(pathComplete)
}
