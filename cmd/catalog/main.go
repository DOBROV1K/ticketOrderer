package main

import (
	"log"
	"ticketOrderer/internal/bootstrap"
)

func main() {
	if err := bootstrap.RunCommand("config.yaml", bootstrap.RunCatalog); err != nil {
		log.Fatal(err)
	}
}
