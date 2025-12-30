package client

import (
	"CrediGest/internal/app"

	"gorm.io/gorm"
)

type ClientRepository struct {
	DB *gorm.DB
}

func (r *ClientRepository) GetAllUsers() ([]app.User, error) {
	var users []app.User
	if err := r.DB.Omit("password").Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

func (r *ClientRepository) GetUserByID(id uint) (app.User, error) {
	var user app.User

	if err := r.DB.Preload("Role").Omit("password").First(&user, id).Error; err != nil {
		return app.User{}, err
	}
	return user, nil
}

func (r *ClientRepository) GetUserByEmail(email string) (app.User, error) {
	var user app.User

	if err := r.DB.Preload("Role").First(&user, "email = ?", email).Error; err != nil {
		return app.User{}, err
	}

	return user, nil
}

func (r *ClientRepository) CreateUser(user app.User) (app.User, error) {
	if err := r.DB.Create(&user).Error; err != nil {
		return app.User{}, err
	}
	return user, nil
}

func (r *ClientRepository) UpdateUser(id uint, user app.User) (app.User, error) {

	var existingUser app.User
	if err := r.DB.First(&existingUser, id).Error; err != nil {
		return app.User{}, err
	}

	existingUser.Name = user.Name
	existingUser.Email = user.Email
	existingUser.Phone = user.Phone
	existingUser.Address = user.Address
	existingUser.Age = user.Age
	existingUser.IdentificationNumber = user.IdentificationNumber

	if err := r.DB.Save(&user).Error; err != nil {
		return app.User{}, err
	}

	return user, nil
}
