package repositories

import (
	"github.com/Eric0723/Fire_Cracker_ERP/backend/database"
	"github.com/Eric0723/Fire_Cracker_ERP/backend/models"
)

type ProductRepository struct{}

func (r *ProductRepository) Create(product *models.Product) error {
	return database.DB.Create(product).Error
}

func (r *ProductRepository) FindAllWithCategory() ([]models.Product, error) {
	var products []models.Product

	err := database.DB.Preload("Category").Find(&products).Error
	return products, err
}

func (r *ProductRepository) FindByID(id uint) (models.Product, error) {
	var product models.Product
	err := database.DB.First(&product, id).Error
	return product, err
}
