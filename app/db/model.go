package db

import "time"

type Quote struct {
	QuoteName  		string 	  `json:"quote_name"`
	UpdateId   		string	  `json:"update_id"`
	QuoteValue      string	  `json:"quote_value"`
	CreateTimestamp time.Time `json:"create_timestamp"`
}

type QuoteUpdate struct {
	UpdateId   		string
	IdempotencyToken string
	CreateTimestamp time.Time
}
