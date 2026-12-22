package main

import (
	"log"
	"pulseroute/internal/handlers"
	"pulseroute/internal/routes"
	"pulseroute/internal/services"
)

func main() {
	rideService := services.NewRideService()
	rideHandler := handlers.NewRideHandler(rideService)
	router := routes.SetupRoutes(rideHandler)

	if err := router.Run(":8080"); err != nil {
		log.Fatal("Error Starting the server:", err)
	}

}
