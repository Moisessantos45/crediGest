package middleware

import (
	"CrediGest/internal/pkg"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/golang-jwt/jwt/v5"

	"github.com/gofiber/fiber/v2"
)

// JWTAuthMiddleware es un middleware de Fiber para validar tokens JWT.
func JWTAuthMiddleware() fiber.Handler {
	var JwtSecret = []byte(os.Getenv("SECRET_KEY_JWT"))
	return func(c *fiber.Ctx) error {
		// 1. Obtener el token del encabezado de Autorización
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "No se proporcionó token de autenticación",
			})
		}

		// El formato esperado es "Bearer <token>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Formato de token inválido. Se espera 'Bearer <token>'",
			})
		}
		tokenString := parts[1]

		// 2. Parsear y validar el token
		token, err := jwt.ParseWithClaims(tokenString, &pkg.MyClaims{}, func(token *jwt.Token) (any, error) {
			// Asegúrate de que el algoritmo de firma sea el esperado
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("método de firma inesperado: %v", token.Header["alg"])
			}
			return JwtSecret, nil // Devuelve la clave secreta para la validación
		})

		if err != nil {
			log.Printf("Error al parsear o validar el token: %v", err)
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Token inválido o expirado",
			})
		}

		// 3. Verificar si el token es válido y extraer los claims
		if claims, ok := token.Claims.(*pkg.MyClaims); ok && token.Valid {
			// El token es válido. Guarda los claims en el contexto de Fiber
			// para que los handlers posteriores puedan acceder a ellos.
			c.Locals("token", tokenString)
			c.Locals("email", claims.Useremail)
			c.Locals("role", claims.Role)

			// Pasa el control al siguiente handler o middleware
			return c.Next()
		} else {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Token inválido",
			})
		}
	}
}
