package services

import (
	"github.com/Eric0723/Fire_Cracker_ERP/backend/models"
	"github.com/Eric0723/Fire_Cracker_ERP/backend/repositories"
)

type CategoryService struct {
	Repo repositories.CategoryRepository
}

func (s *CategoryService) CreateCategory(name, description string) (*models.Category, error) {
	category := models.Category{Name: name, Description: description}
	err := s.Repo.Create(&category)
	return &category, err
}

func (s *CategoryService) GetAllCategories() ([]models.Category, error) {
	return s.Repo.FindAll()
}
