package main

import (
	"log"
	"net/http"

	"notes-api/internal/handler"
	"notes-api/internal/router"
	"notes-api/internal/store"
)

func main() {
	notes := handler.New(store.New())

	log.Println("Notes API running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", router.New(notes)))
}
