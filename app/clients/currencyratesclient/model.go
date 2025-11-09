package currencyratesclient

import "plata-test/clients"

type CurrencyRatesHttpClient struct {
	httpClient *clients.HTTPClient
}

func NewCurrencyRatesHttpClient(baseURL string) *CurrencyRatesHttpClient {
    return &CurrencyRatesHttpClient{
		httpClient: clients.NewHTTPClient(baseURL),
    }
}

type QuoteResponse struct {
    QuoteName  string
    QuoteValue string
}
