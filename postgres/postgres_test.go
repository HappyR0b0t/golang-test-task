package postgres

import (
	"log"
	"os"
	"testing"
)

func TestPostgresRepository_Integration(t *testing.T) {
	if os.Getenv("DATABASE_URL") == "" {
		t.Skip("Skipping integration test: DATABASE_URL not set.")
	}

	repo, err := NewPostgresRepository()
	if err != nil {
		t.Fatalf("Failed to initialize repository: %v", err)
	}

	firstNumber := 10
	secondNumber := 5

	if _, err := repo.SaveNumberAndGetAll(firstNumber); err != nil {
		t.Errorf("Error on first save: %v", err)
	}

	allData, err := repo.SaveNumberAndGetAll(secondNumber)
	if err != nil {
		t.Errorf("Error on second save: %v", err)
	}

	expectedCount := 2
	if len(allData) != expectedCount {
		t.Errorf("Expected %d items, got %d", expectedCount, len(allData))
	}

	if allData[0] != secondNumber || allData[1] != firstNumber {
		t.Errorf("Expected sorted data [%d, %d], got %v", secondNumber, firstNumber, allData)
	}

	log.Println("Postgres integration test successful (requires live DB).")
}
