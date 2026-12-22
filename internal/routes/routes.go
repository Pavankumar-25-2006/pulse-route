package routes

import (
	"pulseroute/internal/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(rideHandler *handlers.RideHandler) *gin.Engine {
	router := gin.Default()
	router.GET("/health", handlers.HealthCheck)
	router.GET("/orderstatus", handlers.OrderAccept)
	api := router.Group("/api/v1")

	rides := api.Group("/rides")
	{
		rides.POST("", rideHandler.RequestRide)
		rides.GET("/:id", handlers.GetRide)
		rides.GET("", handlers.GetRides)
	}
	return router
}
