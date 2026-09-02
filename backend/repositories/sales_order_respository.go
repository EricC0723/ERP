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
			if product.Stock < item.Quantity {
				return fmt.Errorf("insufficient stock for product: %s", product.Name)
			}
			if err := tx.Model(&product).Update("stock", product.Stock-item.Quantity).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
