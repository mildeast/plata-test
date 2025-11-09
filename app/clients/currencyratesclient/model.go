package currencyratesclient

import (
	"os"
	"plata-test/clients"
)

type CurrencyRatesHttpClient struct {
	httpClient *clients.HTTPClient
}

func NewCurrencyRatesHttpClient() *CurrencyRatesHttpClient {
    return &CurrencyRatesHttpClient{
		httpClient: clients.NewHTTPClient(os.Getenv("CURRENCY_RATES_CLIENT_URL")),
    }
}

type QuoteResponse struct {
    QuoteName  string
    QuoteValue string
}
