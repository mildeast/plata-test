package handlers

import "plata-test/db"

type QuoteService struct {
	storage *db.QuoteStorage
}

func NewQuoteService(storage *db.QuoteStorage) *QuoteService {
	return &QuoteService{storage: storage}
}
