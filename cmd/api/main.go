package main

import (
	"log"
	"pulseroute/internal/routes"
)

func main() {
	router := routes.SetupRoutes()
	if err := router.Run(":8080"); err != nil {
		log.Fatal("Error Starting the server:", err)
	}
}
