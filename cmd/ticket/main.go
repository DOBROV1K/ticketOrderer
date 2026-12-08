package main

import (
	"log"

	"ticketOrderer/internal/bootstrap"
)

func main() {
	if err := bootstrap.RunCommand("config/ticket.yaml", bootstrap.RunTicket); err != nil {
		log.Fatal(err)
	}
}
