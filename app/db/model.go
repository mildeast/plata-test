package db

import "time"

type Quote struct {
	QuoteName  		string
	UpdateId   		string
	QuoteValue      string
	CreateTimestamp time.Time
}

type QuoteUpdate struct {
	QuoteName  		 string
	UpdateId   		 string
	UpdateType 		 UpdateType
	IdempotencyToken string
	CreateTimestamp  time.Time
}

type UpdateType string
const (
	External UpdateType = "EXTERNAL"
	Internal UpdateType = "INTERNAL"
)
