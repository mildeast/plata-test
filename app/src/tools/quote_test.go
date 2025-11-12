package tools

import (
    "testing"
	"github.com/stretchr/testify/require"
)

func TestFormatCurrencyQuote(t *testing.T) {
	require.Equal(t, "USD/EUR", FormatCurrencyQuote("usd", "eur"))
	require.Equal(t, "USD/EUR", FormatCurrencyQuote("USd", "eur"))
	require.Equal(t, "USD/EUR", FormatCurrencyQuote("usd", "EuR"))
	require.Equal(t, "USD/EUR", FormatCurrencyQuote("USD", "EUR"))
}

func TestSplitCurrencyQuoteOk(t *testing.T) {
	first, second, err := SplitCurrencyQuote("USD/EUR")
	require.Equal(t, "USD", first)
	require.Equal(t, "EUR", second)
	require.Nil(t, err)

	first, second, err = SplitCurrencyQuote("USD/eur")
	require.Equal(t, "USD", first)
	require.Equal(t, "EUR", second)
	require.Nil(t, err)
}

func TestSplitCurrencyQuoteTooManyCurrencies(t *testing.T) {
	first, second, err := SplitCurrencyQuote("USD/EUR/RUB")
	require.Equal(t, "", first)
	require.Equal(t, "", second)
	require.NotNil(t, err)
}

func TestSplitCurrencyQuoteTooFewCurrencies(t *testing.T) {
	first, second, err := SplitCurrencyQuote("USD")
	require.Equal(t, "", first)
	require.Equal(t, "", second)
	require.NotNil(t, err)
}

func TestSplitCurrencyQuoteUnknownCurrency(t *testing.T) {
	first, second, err := SplitCurrencyQuote("CNY/RUB")
	require.Equal(t, "", first)
	require.Equal(t, "", second)
	require.NotNil(t, err)
}
