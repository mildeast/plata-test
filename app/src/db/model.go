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
	IdempotencyToken string
	CreateTimestamp  time.Time
}
