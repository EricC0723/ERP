package controllers

import (
	"net/http"

	"github.com/Eric0723/Fire_Cracker_ERP/backend/services"
	"github.com/gin-gonic/gin"
)

var salesOrderService = services.SalesOrderService{}

type CreateSalesOrderRequest struct {
	CustomerName string                    `json:"customer_name" binding:"required"`
	Items        []services.OrderItemInput `json:"items" binding:"required,min=1"`
}

func CreateSalesOrder(c *gin.Context) {

	// =========================
	// 1. Get current user ID
	// =========================

	userIDValue, exists := c.Get("userID")

	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User ID not found",
		})
		return
	}

	userID, ok := userIDValue.(uint)

	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Invalid user ID",
		})
		return
	}

	// =========================
	// 2. Get request body
	// =========================

	var input CreateSalesOrderRequest

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid input: " + err.Error(),
		})
		return
	}

	// =========================
	// 3. Create Sales Order
	// =========================

	order, err := salesOrderService.CreateSalesOrder(
		userID,
		input.CustomerName,
		input.Items,
	)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// =========================
	// 4. Return response
	// =========================

	c.JSON(http.StatusCreated, gin.H{
		"message": "Order created successfully",
		"data":    order,
	})
}
func GetSalesOrders(c *gin.Context) {
	orders, err := salesOrderService.GetAllSalesOrders()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve sales orders: " + err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"data": orders,
	})
}
