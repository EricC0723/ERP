package controllers

import (
	"net/http"

	"github.com/Eric0723/Fire_Cracker_ERP/backend/services"
	"github.com/gin-gonic/gin"
)

type ChatRequest struct {
	Prompt string `json:"prompt" binding:"required"`
}

func HandleAgentChat(c *gin.Context) {
	var req ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request payload"})
		return
	}

	reply, err := services.RunAgentChat(c.Request.Context(), req.Prompt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"response": reply})
}
