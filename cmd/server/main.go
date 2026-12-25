package main

import (
	"golangim/internal/httpapi"
	"log"
)

func main() {
	router := httpapi.NewRouter()

	if err := router.Run("127.0.0.1:8080"); err != nil {
		log.Fatal(err)
	}
}
