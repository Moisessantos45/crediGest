package client

import (
	"CrediGest/internal/app"
	"errors"
	"strings"
)

func ValidateUser(user app.User) error {
	if len(strings.TrimSpace(user.Name)) == 0 {
		return errors.New("El nombre no puede estar vacío")
	}

	if len(strings.TrimSpace(user.Surname)) == 0 {
		return errors.New("El apellido no puede estar vacío")
	}

	if len(strings.TrimSpace(user.Password)) < 7 {
		return errors.New("La contraseña debe tener al menos 7 caracteres")
	}

	if len(strings.TrimSpace(user.Email)) == 0 {
		return errors.New("El correo electrónico no puede estar vacío")
	}

	if len(strings.TrimSpace(user.Phone)) < 9 {
		return errors.New("El teléfono no puede estar vacío")
	}

	if len(strings.TrimSpace(user.Address)) == 0 {
		return errors.New("La dirección no puede estar vacía")
	}

	if user.Age < 18 {
		return errors.New("La edad debe ser al menos 18 años")
	}

	if user.TypeUser != "Persona Fisica" && user.TypeUser != "Persona Moral" {
		return errors.New("El tipo de usuario debe ser 'Persona Fisica' o 'Persona Moral'")
	}

	if len(strings.TrimSpace(user.IdentificationNumber)) == 0 {
		return errors.New("El número de identificación no puede estar vacío")
	}

	return nil
}
