package main

import (
	"log"

	"ticketOrderer/internal/bootstrap"
)

func main() {
	if err := bootstrap.RunCommand("config/booking.yaml", bootstrap.RunBooking); err != nil {
		log.Fatal(err)
	}
}
