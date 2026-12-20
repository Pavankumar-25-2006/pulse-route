package routes

import (
	"github.com/gin-gonic/gin"
	"pulseroute/internal/handlers"
)

func SetupRoutes() *gin.Engine {
	router := gin.Default()
	router.GET("/health", handlers.HealthCheck)
	router.GET("/orderstatus", handlers.OrderAccept)
	api := router.Group("/api/v1")

	rides := api.Group("/rides")
	{
		rides.POST("", handlers.RequestRide)
		rides.GET("/:id",handlers.GetRide)
		rides.GET("",handlers.GetRides)
	}
	return router
}
