package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type RideRequest struct {
	Pickup      string `json:"pickup" binding:"required"`
	Destination string `json:"destination" binding:"required"`
}

func RequestRide(c *gin.Context) {
	var ride RideRequest
	if err := c.ShouldBindJSON(&ride); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Invalid ride request",
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "Accepted",
		"message": "Ride Accepted",
		"data": gin.H{
			"pickup":      ride.Pickup,
			"destination": ride.Destination,
		},
	})

}
