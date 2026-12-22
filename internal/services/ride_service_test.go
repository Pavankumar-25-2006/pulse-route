package services

import "testing"

func TestRequestRide(t *testing.T) {
	tests := []struct {
		name        string
		pickup      string
		destination string
		wantErr     bool
	}{
		{"Valid Ride", "Bangalore", "Tumkur", false},
		{"Same Location", "Bangalore", "Bangalore", true},
		{"Another same location", "bangaLore", "BANGALORE", true},
		{"Another Valid Ride", "Tumkur", "sirsi", false},
		//Edge Cases
		{"Pickup Empty", "", "Sirsi", true},
		{"Destination Empty", "Tumkur", "", true},
		{"WhiteSpace Check", "   ", " ", true},
	}

	service := NewRideService()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.RequestRide(tt.pickup, tt.destination)
			if (err != nil) != tt.wantErr {
				t.Errorf("Expected %v error, got %v error", tt.wantErr, err)
			}
		})
	}
}

// func TestRequestRideSameLocation(t *testing.T){
// 	service:=NewRideService()
// 	err:=service.RequestRide("Bangalore","Bangalore")
// 	if err==nil{
// 		t.Error("Expected  error for same Pickup and Destination location")
// 	}

// } if we wanted to write single functions for each test cases
