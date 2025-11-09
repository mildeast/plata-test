package db

func (storage *QuoteStorage) SelectAllQuotes() ([]Quote, error) {
	query := `
	SELECT quote_name, update_id, quote_value, create_timestamp
	FROM public.quotes
	`
	rows, err := storage.db.Query(query)

	if err != nil {
		return nil, err
	}

	var quotes []Quote
	for rows.Next() {
		var quote Quote
		if err := rows.Scan(
			&quote.QuoteName,
			&quote.UpdateId,
			&quote.QuoteValue,
			&quote.CreateTimestamp,
		); err != nil {
			return nil, err
		}
		quotes = append(quotes, quote)
	}
	return quotes, rows.Err()
}
