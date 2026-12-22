package services

import (
	"errors"
	"strings"
)

type RideService struct {
}

func (r *RideService) RequestRide(pickup, destination string) error {
	pickup = strings.TrimSpace(pickup)
	destination = strings.TrimSpace(destination)

	if pickup == "" || destination == "" {
		return errors.New("Pickup or Drop cannot be empty!")
	}

	if strings.EqualFold(pickup, destination) { //EqualFold check for case insensitivity
		return errors.New("Source and destination cant be same ")
	}

	return nil
}

func NewRideService() *RideService {
	return &RideService{}
}
