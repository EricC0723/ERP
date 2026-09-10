package repositories

import (
	"fmt"

	"github.com/Eric0723/Fire_Cracker_ERP/backend/database"
	"github.com/Eric0723/Fire_Cracker_ERP/backend/models"
	"gorm.io/gorm"
)

type SalesOrderRespository struct{}

func (r *SalesOrderRespository) CreateOrder(order *models.SalesOrder) error {
	return database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(order).Error; err != nil {
			return err
		}
		for _, item := range order.Items {
			var product models.Product
			if err := tx.First(&product, item.ProductID).Error; err != nil {
				return fmt.Errorf(
					"product %d not found",
					item.ProductID,
				)
			}
			if product.Stock < item.Quantity {
				return fmt.Errorf("insufficient stock for product: %s (available: %d, requested: %d)", product.Name, product.Stock, item.Quantity)
			}
			newStock := product.Stock - item.Quantity
			if err := tx.Model(&product).
				Update("stock", newStock).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
func (r *SalesOrderRespository) FindAll() ([]models.SalesOrder, error) {
	var orders []models.SalesOrder

	result := database.DB.Order("created_at desc").Find(&orders)

	if result.Error != nil {
		return nil, result.Error
	}
	return orders, nil
}
