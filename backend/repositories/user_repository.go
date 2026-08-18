package repositories

import (
	"github.com/Eric0723/Fire_Cracker_ERP/backend/database"
	"github.com/Eric0723/Fire_Cracker_ERP/backend/models"
)

type UserRepository struct{}

func (r *UserRepository) FindAll() ([]models.User, error) {
	var users []models.User
	err := database.DB.Find(&users).Error
	return users, err
}

func (r *UserRepository) Create(user *models.User) error {
	return database.DB.Create(user).Error
}

func (r *UserRepository) FindByUsername(username string) (*models.User, error) {
	var user models.User
	err := database.DB.Where("username = ?", username).First(&user).Error
	return &user, err
}
