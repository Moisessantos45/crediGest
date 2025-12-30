package handlersclient

import (
	"CrediGest/internal/app"
	"CrediGest/internal/app/client/serviceclient"
	"CrediGest/internal/pkg"
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v2"
)

type ClientController struct {
	Service *serviceclient.ClientService
}

func (h *ClientController) GetAllUsers(c *fiber.Ctx) error {
	users, err := h.Service.GetAllUsers()
	if err != nil {
		return pkg.ResponseJson(c, fiber.StatusInternalServerError, "Error fetching users", "Database error", err.Error())
	}

	return pkg.ResponseJson(c, fiber.StatusOK, "Users fetched successfully", "", users)
}

func (h *ClientController) GetUserByID(c *fiber.Ctx) error {
	id, err := pkg.ValidateParamsId(c)
	if err != nil {
		return pkg.ResponseJson(c, fiber.StatusBadRequest, "Invalid user ID", "Validation error", err.Error())
	}

	user, err := h.Service.GetUserByID(id)

	if err != nil {
		return pkg.ResponseJson(c, fiber.StatusInternalServerError, "Error fetching user", "Database error", err.Error())
	}

	return pkg.ResponseJson(c, fiber.StatusOK, "User fetched successfully", "", user)
}

func (h *ClientController) GetUserByEmail(c *fiber.Ctx) error {
	email, _, err := pkg.ValidateUserAndToken(c)

	if err != nil {
		return pkg.ResponseJson(c, fiber.StatusUnauthorized, "Unauthorized", "Authentication error", err.Error())
	}

	user, err := h.Service.GetUserByEmail(email)
	if err != nil {
		return pkg.ResponseJson(c, fiber.StatusInternalServerError, "Error fetching user by email", "Database error", err.Error())
	}

	user.Password = "" // Clear password before sending response

	return pkg.ResponseJson(c, fiber.StatusOK, "User fetched successfully", "", user)
}

func (h *ClientController) GetUser(c *fiber.Ctx) error {
	var userBody app.User
	if err := c.BodyParser(&userBody); err != nil {
		return pkg.ResponseJson(c, fiber.StatusBadRequest, "Invalid request body", "Parsing error", err.Error())
	}

	if len(strings.TrimSpace(userBody.Email)) == 0 {
		return pkg.ResponseJson(c, fiber.StatusBadRequest, "Email is required", "Validation error", "Email cannot be empty")
	}

	if len(strings.TrimSpace(userBody.Password)) < 7 {
		return pkg.ResponseJson(c, fiber.StatusBadRequest, "Password is required", "Validation error", "Password cannot be empty")
	}

	user, err := h.Service.GetUserByEmail(userBody.Email)
	if err != nil {
		return pkg.ResponseJson(c, fiber.StatusInternalServerError, "Error fetching user by email", "Database error", err.Error())
	}

	isValidPassword := pkg.CheckPasswordHash(userBody.Password, user.Password)
	if !isValidPassword {
		return pkg.ResponseJson(c, fiber.StatusUnauthorized, "Invalid credentials", "Authentication error", "Incorrect password")
	}

	token, err := pkg.GenerateJWT(user.Email, fmt.Sprintf("%d", user.RoleId))
	if err != nil {
		return pkg.ResponseJson(c, fiber.StatusInternalServerError, "Error generating token", "Token generation error", err.Error())
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "User authenticated successfully",
		"status":  fiber.StatusOK,
		"token":   token,
		"data":    user,
	})
}

func (h *ClientController) CreateUser(c *fiber.Ctx) error {
	var user app.User

	if err := c.BodyParser(&user); err != nil {
		return pkg.ResponseJson(c, fiber.StatusBadRequest, "Invalid request body", "Parsing error", err.Error())
	}

	user, err := h.Service.CreateUser(user)
	if err != nil {
		return pkg.ResponseJson(c, fiber.StatusInternalServerError, "Error creating user", "Database error", err.Error())
	}

	return pkg.ResponseJson(c, fiber.StatusCreated, "User created successfully", "", user)
}

func (h *ClientController) UpdateUser(c *fiber.Ctx) error {
	id, err := pkg.ValidateParamsId(c)

	if err != nil {
		return pkg.ResponseJson(c, fiber.StatusBadRequest, "Invalid user ID", "Validation error", err.Error())
	}

	var user app.User
	if err := c.BodyParser(&user); err != nil {
		return pkg.ResponseJson(c, fiber.StatusBadRequest, "Invalid request body", "Parsing error", err.Error())
	}

	updatedUser, err := h.Service.UpdateUser(id, user)
	if err != nil {
		return pkg.ResponseJson(c, fiber.StatusInternalServerError, "Error updating user", "Database error", err.Error())
	}

	return pkg.ResponseJson(c, fiber.StatusOK, "User updated successfully", "", updatedUser)
}
