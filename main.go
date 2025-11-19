package main

import (
	"log"
	"net/http"

	handlers "example.com/golang-tesk-task/handlers"
	postgres "example.com/golang-tesk-task/postgres"
)

func main() {
	repo, err := postgres.NewPostgresRepository()
	if err != nil {
		log.Fatalf("DB initialization error: %v", err)
	}

	h := handlers.NewHandler(repo)

	http.HandleFunc("/data", h.HandleData)

	log.Printf("server is running on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("server failed to start")
	}
}
