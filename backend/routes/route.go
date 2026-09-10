package routes

import (
	"github.com/Eric0723/Fire_Cracker_ERP/backend/controllers"
	"github.com/Eric0723/Fire_Cracker_ERP/backend/middleware"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()
	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	r.Use(cors.New(config))

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	r.POST("/login", controllers.Login)

	api := r.Group("/api")
	api.Use(middleware.AuthMiddleware())
	{
		// user module
		api.GET("/users", controllers.GetUsers)
		api.POST("/users", controllers.CreateUser)

		// category module
		api.GET("/categories", controllers.GetCategories)
		api.POST("/categories", controllers.CreateCategory)

		// product module
		api.GET("/products", controllers.GetProducts)
		api.POST("/products", controllers.CreateProduct)

		api.GET("/sales-orders", controllers.GetSalesOrders)
		api.POST("/sales-orders", controllers.CreateSalesOrder)
	}

	return r
}
