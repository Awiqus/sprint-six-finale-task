package main

import (
	"log"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	err := server.Server()
	if err != nil {
		log.Fatal(err)
	}
}
