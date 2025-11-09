package currencyratesclient

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"plata-test/tools"
)

func (client *CurrencyRatesHttpClient) GetQuote(quoteNameFrom string, qutoNameTo string) (*QuoteResponse, error) {
	quoteNameFrom = strings.ToLower(quoteNameFrom)
	qutoNameTo = strings.ToLower(qutoNameTo)
    url := fmt.Sprintf("%s/currency-api@latest/v1/currencies/%s.json", client.getBaseUrl(), quoteNameFrom)
    response, err := client.httpClient.Client.Get(url)
    if err != nil {
        return nil, fmt.Errorf("GetQuote request is failed: %w", err)
    }
	if response.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	var data map[string]any
	if err := json.NewDecoder(response.Body).Decode(&data); err != nil {
        return nil, fmt.Errorf("GetQuote response parsing is failed: %w", err)
    }

	quotes, ok := data[quoteNameFrom].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("GetQuote response parsing is failed") 
	}
	quoteValue, ok := quotes[qutoNameTo].(float64)
	if !ok {
		return nil, fmt.Errorf("GetQuote response parsing is failed") 
	}
	return &QuoteResponse{
		QuoteName: tools.FormatCurrencyQuote(quoteNameFrom, qutoNameTo),
		QuoteValue: fmt.Sprintf("%f", quoteValue),
	}, nil
}


func (client *CurrencyRatesHttpClient) getBaseUrl() string {
	return client.httpClient.BaseURL
}
