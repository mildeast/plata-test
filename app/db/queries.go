package db

import (
	"fmt"
	"strings"
)

func (storage *QuoteStorage) InsertQuoteUpdate(quoteName, idempotencyToken string, updateType UpdateType) (string, error) {
	quoteName = strings.ToUpper(quoteName)
	query := fmt.Sprintf(
		`WITH inserted_quote_update AS (
			INSERT INTO quote_updates (quote_name, idempotency_token, update_type)
			VALUES ('%s', '%s', '%s')
			ON CONFLICT DO NOTHING
			RETURNING update_id
		),
		selected_quote_update AS (
			SELECT update_id
			FROM quote_updates
			WHERE quote_name = '%s' AND idempotency_token = '%s' AND update_type = '%s'
		)
		SELECT update_id FROM inserted_quote_update
		UNION
		SELECT update_id FROM selected_quote_update`,
		quoteName, idempotencyToken, updateType,
		quoteName, idempotencyToken, updateType,
	)
	rows, err := storage.db.Query(query)

	if err != nil {
		return "", err
	}
	defer rows.Close()
	var update_id string
	for rows.Next() {
		if err := rows.Scan(&update_id); err != nil {
			return "", err
		}
	}
	return update_id, rows.Err()
}

func (storage *QuoteStorage) InsertExternalQuote(quoteName, updateId, quoteValue string) (string, string, error) {
	quoteName = strings.ToUpper(quoteName)
	query := fmt.Sprintf(
		`WITH inserted_quote AS (
			INSERT INTO quotes (quote_name, update_id, quote_value)
			VALUES ('%s', '%s', '%s')
			ON CONFLICT DO NOTHING
			RETURNING quote_name, update_id
		),
		selected_quote AS (
			SELECT quote_name, update_id
			FROM quotes
			WHERE quote_name = '%s' AND update_id = '%s' AND quote_value = '%s'
		)
		SELECT quote_name, update_id FROM inserted_quote
		UNION
		SELECT quote_name, update_id FROM selected_quote`,
		quoteName, updateId, quoteValue,
		quoteName, updateId, quoteValue,
	)
	rows, err := storage.db.Query(query)

	if err != nil {
		return "", "", err
	}
	defer rows.Close()
	var newQuoteName string
	var newUpdateId string
	for rows.Next() {
		if err := rows.Scan(&newQuoteName, &newUpdateId); err != nil {
			return "", "", err
		}
	}
	return newQuoteName, newUpdateId, rows.Err()
}

func (storage *QuoteStorage) SelectQuotesToUpdate(limit uint) ([]QuoteUpdate, error) {
	query := fmt.Sprintf(
		`SELECT quote_name, update_id, update_type, idempotency_token, create_timestamp
		FROM quote_updates
		WHERE update_id NOT IN (SELECT update_id FROM quotes)
		LIMIT %d`,
		limit,
	)
	rows, err := storage.db.Query(query)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var quoteUpdates []QuoteUpdate
	for rows.Next() {
		var quoteUpdate QuoteUpdate
		if err := rows.Scan(
			&quoteUpdate.QuoteName,
			&quoteUpdate.UpdateId,
			&quoteUpdate.UpdateType,
			&quoteUpdate.IdempotencyToken,
			&quoteUpdate.CreateTimestamp,
		); err != nil {
			return nil, err
		}
		quoteUpdates = append(quoteUpdates, quoteUpdate)
	}
	return quoteUpdates, rows.Err()
}

func (storage *QuoteStorage) SelectExternalQuoteByUpdateId(updateId string) (*Quote, error) {
	query := fmt.Sprintf(`
		SELECT quote_name, update_id, quote_value, create_timestamp
		FROM quotes
		WHERE update_id = '%s'`,
		updateId,
	)
	rows, err := storage.db.Query(query)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var quoteResult *Quote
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
		quoteResult = &quote
	}
	return quoteResult, rows.Err()
}

func (storage *QuoteStorage) SelectLatestQuote(quoteName string) (*Quote, error) {
	query := fmt.Sprintf(`
		SELECT quote_name, update_id, quote_value, create_timestamp
		FROM quotes
		WHERE quote_name = '%s'
		ORDER BY create_timestamp DESC
		LIMIT 1`,
		quoteName,
	)
	rows, err := storage.db.Query(query)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var quoteResult *Quote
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
		quoteResult = &quote
	}
	return quoteResult, rows.Err()
}
