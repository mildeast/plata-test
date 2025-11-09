package workers

import (
	"log"
	"plata-test/db"
	"plata-test/tools"
	"time"
)

func (context *WorkerContext) LaunchQuoteUpdaterTask() {
    ticker := time.NewTicker(context.interval)
    defer ticker.Stop()

    for {
        select {
        	case <-ticker.C:
            	err := context.doTask()
            	if err != nil {
                	log.Printf("Task failed: %v", err)
            	}
			case <-context.quitCh:
				return
        }
    }
}

func (context *WorkerContext) doTask() error {
	quoteUpdates, err := context.storage.SelectQuotesToUpdate(100)
	log.Println("Handle quote updates: ", len(quoteUpdates))

	if err != nil {
		return err
	}

	for _, quoteUpdate := range quoteUpdates {
		quoteNameFrom, quoteNameTo, err := tools.SplitCurrencyQuote(quoteUpdate.QuoteName)
		if err != nil {
			log.Println("Invalid quote in db", err)
			continue
		}
		response, err := context.currencyClient.GetQuote(quoteNameFrom, quoteNameTo)
		if err != nil {
			log.Println("Invalid quote in db", err)
			continue
		}
		if response == nil {
			log.Println("Empty response from currency exchange service")
			continue
		}
		if quoteUpdate.UpdateType == db.External {
			_, _, err = context.storage.InsertExternalQuote(response.QuoteName, quoteUpdate.UpdateId, response.QuoteValue)
		}
		if err != nil {
			log.Println("Error on inserting quote: ", err)
			continue
		}
	}
    return nil
}
