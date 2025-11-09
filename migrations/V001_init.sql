CREATE TABLE IF NOT EXISTS quote_updates (
    update_id VARCHAR(64) NOT NULL PRIMARY KEY,
    idempotency_token VARCHAR(64),
    create_timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(idempotency_token)
);

CREATE TABLE IF NOT EXISTS quotes (
    quote_name VARCHAR(10) NOT NULL,
    update_id VARCHAR(64) NOT NULL REFERENCES quote_updates(update_id),
    quote_value VARCHAR(30) NOT NULL,
    create_timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (quote_name, update_id),
    UNIQUE(quote_name),
    UNIQUE(update_id)
);

CREATE INDEX IF NOT EXISTS quotes_create_timestamp_idx ON quotes(create_timestamp);
