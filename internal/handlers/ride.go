package handlers

import (
	"net/http"
	"pulseroute/internal/services"
	"strconv"

	"github.com/gin-gonic/gin"
)

type RideRequest struct {
	Pickup      string `json:"pickup" binding:"required"`
	Destination string `json:"destination" binding:"required"`
}

type RideHandler struct {
	service *services.RideService
}

func NewRideHandler(service *services.RideService) *RideHandler {
	return &RideHandler{
		service: service,
	}
} // this is a constructor function

func (h *RideHandler) RequestRide(c *gin.Context) {
	var ride RideRequest
	if err := c.ShouldBindJSON(&ride); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Invalid ride request",
			"data":    nil,
		})
		return
	}

	if err := h.service.RequestRide(ride.Pickup, ride.Destination); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "Accepted",
		"message": "Ride Accepted",
		"data": gin.H{
			"pickup":      ride.Pickup,
			"destination": ride.Destination,
		},
	})

}

func GetRide(c *gin.Context) {
	id := c.Param("id")

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Ride details retrieved",
		"data": gin.H{
			"id": id,
		},
	})

}

func GetRides(c *gin.Context) {
	status := c.DefaultQuery("status", "ALL")
	page := c.DefaultQuery("page", "1")
	limit := c.DefaultQuery("limit", "10")

	pagenum, err := strconv.Atoi(page)

	if err != nil || pagenum < 1 || pagenum > 9999999 {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Invalid Page Number",
		})
		return
	}

	limitnum, err := strconv.Atoi(limit)
	if err != nil || limitnum < 1 || limitnum > 100 {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Invalid Limit Number",
		})
		return
	}

	offset := (pagenum - 1) * limitnum

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Rides retrieved",
		"data": gin.H{
			"filter": status,
			"page":   pagenum,
			"limit":  limitnum,
			"offset": offset,
		},
	})
}
