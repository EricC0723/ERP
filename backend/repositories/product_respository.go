package repositories

import (
	"fmt"

	"github.com/Eric0723/Fire_Cracker_ERP/backend/database"
	"github.com/Eric0723/Fire_Cracker_ERP/backend/models"
	"gorm.io/gorm"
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
func (r *ProductRepository) FindByNameFuzzy(name string) (*models.Product, error) {
	var product models.Product
	err := database.DB.Where("name ILIKE ?", "%"+name+"%").First(&product).Error
	return &product, err
}

func (r *ProductRepository) DeductStock(name string, quantity float64) (float64, error) {
	var remainingStock float64
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		var product models.Product

		if err := tx.Raw("SELECT * FROM products WHERE name ILIKE ? FOR UPDATE", "%"+name+"%").Scan(&product).Error; err != nil {
			return fmt.Errorf("Product not found: %v", err)
		}

		if float64(product.Stock) < quantity {
			return fmt.Errorf("Stock not enough: %v", product.Stock)
		}

		remainingStock = float64(product.Stock) - quantity
		if err := tx.Model(&product).UpdateColumn("stock", remainingStock).Error; err != nil {
			return fmt.Errorf("Update stock failed: %v", err)
		}

		return nil
	})

	return remainingStock, err
}
