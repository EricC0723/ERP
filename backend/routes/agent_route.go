package routes

import (
	"github.com/Eric0723/Fire_Cracker_ERP/backend/controllers"
	"github.com/gin-gonic/gin"
)

func SetupAgentRoutes(router *gin.Engine) {
	agentGroup := router.Group("/api/agent")
	{
		agentGroup.POST("/chat", controllers.HandleAgentChat)
	}
}
