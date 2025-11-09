package tools

import "fmt"

func FormatCurrencyQuote(quoteNameFrom, quoteNameTo string) string {
	return fmt.Sprintf("%s/%s", quoteNameFrom, quoteNameTo)
}
