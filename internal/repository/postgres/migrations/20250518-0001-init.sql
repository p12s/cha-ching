-- +migrate Up

CREATE TABLE income_sources (
    id SERIAL PRIMARY KEY,
    name VARCHAR(20) UNIQUE NOT NULL,
    description TEXT,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),

    CONSTRAINT valid_source CHECK (char_length(name) BETWEEN 2 AND 20)
);
COMMENT ON TABLE income_sources IS 'Income sources';
COMMENT ON COLUMN income_sources.id IS 'Record ID';
COMMENT ON COLUMN income_sources.name IS 'Name';
COMMENT ON COLUMN income_sources.description IS 'Description';
COMMENT ON COLUMN income_sources.created_at IS 'Record creation date';

CREATE TABLE income (
    id SERIAL PRIMARY KEY,
    amount NUMERIC(15, 2) NOT NULL CHECK (amount >= 0),
    currency_code CHAR(3) NOT NULL,
    date DATE NOT NULL DEFAULT CURRENT_DATE,
    source_id INT NOT NULL REFERENCES income_sources(id),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);
COMMENT ON TABLE income IS 'Income records';
COMMENT ON COLUMN income.id IS 'Record ID';
COMMENT ON COLUMN income.amount IS 'Amount';
COMMENT ON COLUMN income.currency_code IS 'ISO 4217 currency code';
COMMENT ON COLUMN income.date IS 'Date';
COMMENT ON COLUMN income.source_id IS 'Income source';
COMMENT ON COLUMN income.created_at IS 'Record creation date';

CREATE INDEX ON income (date);

-- +migrate Down

DROP TABLE IF EXISTS income;
DROP TABLE IF EXISTS income_sources;
