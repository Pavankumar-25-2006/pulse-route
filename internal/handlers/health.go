package handlers

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

func HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "Success",
		"message": "HealthCheck running successfully",
	})
}

func OrderAccept(c *gin.Context) {
	c.JSON(http.StatusAccepted, gin.H{
		"status":  "Accepted",
		"message": "Order accepted",
	})
}
