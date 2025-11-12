package tools

import (
	"fmt"
	"slices"
	"strings"
)

func FormatCurrencyQuote(quoteNameFrom, quoteNameTo string) string {
	return fmt.Sprintf("%s/%s", strings.ToUpper(quoteNameFrom), strings.ToUpper(quoteNameTo))
}

func SplitCurrencyQuote(quoteName string) (string, string, error) {
	quote_units := strings.Split(quoteName, "/")
	if len(quote_units) != 2 {
		return "", "", fmt.Errorf("invalid quote")
	}
	quote_units[0] = strings.ToUpper(quote_units[0])
	quote_units[1] = strings.ToUpper(quote_units[1])
	if !slices.Contains(AllowedCurrencies, quote_units[0]) ||
		!slices.Contains(AllowedCurrencies, quote_units[1]) {
		return "", "", fmt.Errorf("invalid quote")
	}
	return quote_units[0], quote_units[1], nil
}
