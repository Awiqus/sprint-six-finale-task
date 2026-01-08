package server

import (
	"fmt"
	"net/http"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

func Server() error {
	http.HandleFunc("/", handlers.RootHandler)
	http.HandleFunc("/upload", handlers.UploadHandler)
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println(err)
		return err
	}
	return nil
}
