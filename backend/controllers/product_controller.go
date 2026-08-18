package controllers

import (
	"net/http"

	"github.com/Eric0723/Fire_Cracker_ERP/backend/services"
	"github.com/gin-gonic/gin"
)

var productService = services.ProductService{}

type CreateProductInput struct {
	SKU        string  `json:"sku" binding:"required"`
	Name       string  `json:"name" binding:"required"`
	CategoryID uint    `json:"category_id" binding:"required"`
	Price      float64 `json:"price" binding:"required"`
	Cost       float64 `json:"cost" binding:"required"`
	Stock      int     `json:"stock"`
}

func CreateProduct(c *gin.Context) {
	var input CreateProductInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	product, err := productService.CreateProduct(input.SKU, input.Name, input.CategoryID, input.Price, input.Cost, input.Stock)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create product"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "success", "data": product})
}

func GetProducts(c *gin.Context) {
	products, err := productService.GetAllProducts()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "success", "data": products})
}
