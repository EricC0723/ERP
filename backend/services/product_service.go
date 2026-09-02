package services

import (
	"github.com/Eric0723/Fire_Cracker_ERP/backend/models"
	"github.com/Eric0723/Fire_Cracker_ERP/backend/repositories"
)

type ProductService struct {
	Repo repositories.ProductRepository
}

func (s *ProductService) CreateProduct(sku, name string, categoryID uint, price, cost float64, stock int) (*models.Product, error) {
	product := models.Product{
		SKU:        sku,
		Name:       name,
		CategoryID: categoryID,
		Price:      price,
		Cost:       cost,
		Stock:      stock,
	}
	err := s.Repo.Create(&product)
	return &product, err
}

func (s *ProductService) GetAllProducts() ([]models.Product, error) {
	return s.Repo.FindAllWithCategory()
}
func (s *ProductService) GetProductByID(id uint) (models.Product, error) {
	return s.Repo.FindByID(id)
}
