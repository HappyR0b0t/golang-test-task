package postgres

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/jackc/pgx/v4/stdlib"
)

// DataStore is the interface that defines the contract for DB operations.
type DataStore interface {
	SaveNumberAndGetAll(number int) ([]int, error)
}

// PostgresRepository is the concrete implementation of the DataStore interface.
type PostgresRepository struct {
	db *sql.DB // Private connection pool
}

// NewPostgresRepository establishes the DB connection and returns a DataStore implementation.
// This acts as the constructor for our repository.
func NewPostgresRepository() (DataStore, error) {
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		return nil, fmt.Errorf("DATABASE_URL environment variable is not set")
	}

	db, err := sql.Open("pgx", connStr)
	if err != nil {
		return nil, err
	}

	if err = db.Ping(); err != nil {
		return nil, err
	}

	log.Println("PostgreSQL database connection successfully established.")

	// Create table if it doesn't exist
	query := `
	CREATE TABLE IF NOT EXISTS data_store (
		id SERIAL PRIMARY KEY,
		value INT NOT NULL
	);`

	if _, err = db.Exec(query); err != nil {
		return nil, err
	}

	return &PostgresRepository{db: db}, nil
}

// SaveNumberAndGetAll implements the DataStore interface method using concrete PostgreSQL logic.
func (r *PostgresRepository) SaveNumberAndGetAll(number int) ([]int, error) {
	// 1. Save data to DB
	insertQuery := "INSERT INTO data_store (value) VALUES ($1)"
	if _, err := r.db.Exec(insertQuery, number); err != nil {
		return nil, fmt.Errorf("error saving data: %w", err)
	}

	// 2. Retrieve and sort all data
	selectQuery := "SELECT value FROM data_store ORDER BY value ASC"
	rows, err := r.db.Query(selectQuery)
	if err != nil {
		return nil, fmt.Errorf("error retrieving data: %w", err)
	}
	defer rows.Close()

	var allData []int
	for rows.Next() {
		var n int
		if err := rows.Scan(&n); err != nil {
			return nil, fmt.Errorf("error scanning DB row: %w", err)
		}
		allData = append(allData, n)
	}

	return allData, nil
}
