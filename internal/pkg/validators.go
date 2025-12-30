package pkg

import "github.com/gofiber/fiber/v2"

func ValidateUserAndToken(c *fiber.Ctx) (string, string, error) {
	user, ok := c.Locals("email").(string)
	if !ok || user == "" {
		return "", "", fiber.NewError(fiber.StatusUnauthorized, "Nombre de usuario no proporcionado")
	}

	token, ok := c.Locals("token").(string)
	if !ok || token == "" {
		return "", "", fiber.NewError(fiber.StatusUnauthorized, "Token no proporcionado")
	}

	return user, token, nil
}
