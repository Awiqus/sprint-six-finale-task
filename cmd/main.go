package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	flog, err := os.OpenFile(`serve.log`, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0755)
	if err != nil {
		log.Fatal(err)
	}
	defer flog.Close()

	logger := log.New(flog, `serv`, log.LstdFlags|log.Lshortfile)

	newServer := server.NewServer(logger)

	err = newServer.ListenAndServe()
	if err != nil {
		log.Fatal(err)
	}
}
