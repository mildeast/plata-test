CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS quote_updates (
    update_id VARCHAR(64) NOT NULL DEFAULT uuid_generate_v4()::VARCHAR PRIMARY KEY,
    quote_name VARCHAR(10) NOT NULL,
    update_type VARCHAR(16) NOT NULL,
    idempotency_token VARCHAR(64),
    create_timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(idempotency_token, update_type)
);

CREATE TABLE IF NOT EXISTS quotes (
    quote_name VARCHAR(10) NOT NULL,
    update_id VARCHAR(64) NOT NULL DEFAULT '',
    quote_value VARCHAR(30) NOT NULL,
    create_timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (quote_name, update_id)
);

CREATE INDEX IF NOT EXISTS quotes_create_timestamp_idx ON quotes(create_timestamp);
CREATE UNIQUE INDEX IF NOT EXISTS quotes_update_id_idx ON quotes(update_id) WHERE update_id != '';
