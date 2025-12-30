package serviceclient

import (
	"CrediGest/internal/app"
	"CrediGest/internal/app/client"
	"CrediGest/internal/pkg"
	"errors"
	"strings"
)

type ClientService struct {
	repo client.ClientRepository
}

func NewClientService(r client.ClientRepository) *ClientService {
	return &ClientService{repo: r}
}

func (s *ClientService) GetAllUsers() ([]app.User, error) {
	return s.repo.GetAllUsers()
}

func (s *ClientService) GetUserByID(id uint) (app.User, error) {
	if id == 0 {
		return app.User{}, errors.New("Id no puede ser cero")
	}

	return s.repo.GetUserByID(id)
}

func (s *ClientService) GetUserByEmail(email string) (app.User, error) {
	if len(strings.TrimSpace(email)) == 0 {
		return app.User{}, errors.New("El email no puede estar vacío")
	}

	return s.repo.GetUserByEmail(email)
}

func (s *ClientService) CreateUser(user app.User) (app.User, error) {
	user.Status = "Active" // Asignar estado por defecto a "Active"
	user.RoleId = 2        // Asignar rol por defecto a "Cliente"
	err := client.ValidateUser(user)
	if err != nil {
		return app.User{}, err
	}

	hassPassword, err := pkg.HashPassword(user.Password)
	if err != nil {
		return app.User{}, err
	}

	user.Password = hassPassword

	return s.repo.CreateUser(user)
}

func (s *ClientService) UpdateUser(id uint, user app.User) (app.User, error) {
	if id == 0 {
		return app.User{}, errors.New("Id no puede ser cero")
	}

	err := client.ValidateUser(user)
	if err != nil {
		return app.User{}, err
	}

	return s.repo.UpdateUser(id, user)
}
