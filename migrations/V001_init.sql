\c quotes_db;

CREATE TABLE IF NOT EXISTS quotes (
    id SERIAL PRIMARY KEY,
    pair VARCHAR(10) NOT NULL,
    price DECIMAL(15,6) NOT NULL,
    timestamp TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(pair)
);

CREATE INDEX IF NOT EXISTS idx_quotes_pair ON quotes(pair);
CREATE INDEX IF NOT EXISTS idx_quotes_timestamp ON quotes(timestamp);
