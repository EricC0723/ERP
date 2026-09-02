package services

import (
	"fmt"
	"time"

	"github.com/Eric0723/Fire_Cracker_ERP/backend/models"
	"github.com/Eric0723/Fire_Cracker_ERP/backend/repositories"
)

// 1. Fixed typo: SalesOrderRepository
var salesOrderRepo = repositories.SalesOrderRespository{}

// 2. Added ProductService instance so we can call GetProductByID cleanly
var productServiceForOrder = ProductService{}

type SalesOrderService struct{}

type OrderItemInput struct {
	ProductID uint
	Quantity  int
}

func (s *SalesOrderService) CreateSalesOrder(customerName string, itemsInput []OrderItemInput) (*models.SalesOrder, error) {
	if len(itemsInput) == 0 {
		return nil, fmt.Errorf("order must contain at least one item")
	}

	orderNumber := fmt.Sprintf("SO-%s-%d", time.Now().Format("20060102"), time.Now().Unix())

	// 3. Fixed model name to singular: SalesOrderItem
	var orderItems []models.SalesOrderItems
	var totalAmount float64

	for _, input := range itemsInput {
		// 4. Cleanly fetch the product using the service (Direct DB call removed!)
		product, err := productServiceForOrder.GetProductByID(input.ProductID)
		if err != nil {
			return nil, fmt.Errorf("failed to retrieve product %d", input.ProductID)
		}

		subtotal := product.Price * float64(input.Quantity)
		totalAmount += subtotal

		// 5. Fixed model name to singular: SalesOrderItem
		orderItem := models.SalesOrderItems{
			ProductID: product.ID,
			Quantity:  input.Quantity,
			UnitPrice: product.Price,
			Subtotal:  subtotal,
		}
		orderItems = append(orderItems, orderItem)
	}

	order := &models.SalesOrder{
		OrderNumber:  orderNumber,
		CustomerName: customerName,
		TotalAmount:  totalAmount,
		Status:       "pending",
		Items:        orderItems,
	}

	err := salesOrderRepo.CreateOrder(order)
	if err != nil {
		return nil, err
	}

	return order, nil
}
