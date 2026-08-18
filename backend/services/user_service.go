package services

import (
	"errors"

	"github.com/Eric0723/Fire_Cracker_ERP/backend/models"
	"github.com/Eric0723/Fire_Cracker_ERP/backend/repositories"
)

// UserService handles the business logic for users
type UserService struct {
	Repo repositories.UserRepository
}

func (s *UserService) GetAllUsers() ([]models.User, error) {
	return s.Repo.FindAll()
}

func (s *UserService) CreateUser(username, password, realName, role string) (*models.User, error) {
	user := models.User{
		Username: username,
		Password: password,
		RealName: realName,
		Role:     role,
	}

	err := s.Repo.Create(&user)
	return &user, err
}

func (s *UserService) Login(username, password string) (*models.User, error) {
	user, err := s.Repo.FindByUsername(username)
	if err != nil {
		return nil, errors.New("invalid username or password")
	}

	if user.Password != password { // example password check, use hashed passwords in production
		return nil, errors.New("invalid username or password")
	}

	return user, nil
}
