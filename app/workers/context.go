package workers

import (
	"plata-test/clients/currencyratesclient"
	"plata-test/db"
	"time"
)

var defaultInterval = 10 * time.Second

type WorkerContext struct {
	storage *db.QuoteStorage
	interval time.Duration
	currencyClient *currencyratesclient.CurrencyRatesHttpClient
	quitCh chan struct{}
}

func NewWorkerContext(storage *db.QuoteStorage, currencyClient *currencyratesclient.CurrencyRatesHttpClient) *WorkerContext {
	return &WorkerContext{
		storage: storage,
		interval: defaultInterval,
		currencyClient: currencyClient,
		quitCh: make(chan struct{}),
	}
}

func (context *WorkerContext) Close() {
	close(context.quitCh)
}
