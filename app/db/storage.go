package db

import (
	"database/sql"
	"fmt"
	"os"
	"time"

	_ "github.com/lib/pq"
)

var connLimit = 25

type QuoteStorage struct {
	db *sql.DB
}

func NewQuoteStorage() (*QuoteStorage, error) {
	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"), 
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
	)
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}

	if err = db.Ping(); err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(connLimit)
	db.SetMaxIdleConns(connLimit)
	db.SetConnMaxLifetime(5 * time.Minute)

	return &QuoteStorage{db: db}, nil
}

func (s *QuoteStorage) Close() error {
	return s.db.Close()
}
