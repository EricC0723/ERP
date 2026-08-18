package repositories

import (
	"github.com/Eric0723/Fire_Cracker_ERP/backend/database"
	"github.com/Eric0723/Fire_Cracker_ERP/backend/models"
)

type CategoryRepository struct{}

func (r *CategoryRepository) Create(category *models.Category) error {
	return database.DB.Create(category).Error
}

func (r *CategoryRepository) FindAll() ([]models.Category, error) {
	var categories []models.Category
	err := database.DB.Find(&categories).Error
	return categories, err
}
