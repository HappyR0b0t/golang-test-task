package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	postgres "example.com/golang-tesk-task/postgres"
)

// Handler is the struct that holds the dependency (DataStore interface).
type Handler struct {
	Storage postgres.DataStore // The handler only knows about the interface!
}

// RequestData struct for decoding incoming JSON
type RequestData struct {
	Number int `json:"number"`
}

// ResponseData struct for encoding outgoing JSON
type ResponseData struct {
	Data []int `json:"data"`
}

// NewHandler is the constructor for the Handler, performing Dependency Injection.
func NewHandler(ds postgres.DataStore) *Handler {
	return &Handler{Storage: ds}
}

// HandleData processes POST requests, saves the number, and returns all sorted data.
// This is now a method attached to the Handler struct.
func (h *Handler) HandleData(w http.ResponseWriter, r *http.Request) {
	// 1. Check request method (POST)
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST method is supported", http.StatusMethodNotAllowed)
		return
	}

	// 2. Decode incoming JSON
	var input RequestData
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		log.Printf("JSON decoding error: %v", err)
		http.Error(w, "Invalid JSON format", http.StatusBadRequest)
		return
	}

	// 3. Call the method via the injected interface (h.Storage)
	allData, err := h.Storage.SaveNumberAndGetAll(input.Number)
	if err != nil {
		log.Printf("Database operation error: %v", err)
		http.Error(w, "Database operation error", http.StatusInternalServerError)
		return
	}

	// 4. Encode and send response
	w.Header().Set("Content-Type", "application/json")
	response := ResponseData{Data: allData}
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding JSON response: %v", err)
	}
}
