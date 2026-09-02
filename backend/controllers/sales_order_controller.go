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
	var input CreateSalesOrderRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input: " + err.Error()})
		return
	}

	order, err := salesOrderService.CreateSalesOrder(input.CustomerName, input.Items)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Order created successfully",
		"data":    order,
	})
}
