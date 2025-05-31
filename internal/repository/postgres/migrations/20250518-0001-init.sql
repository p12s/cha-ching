-- +migrate Up

CREATE TABLE income_sources (
    id SERIAL PRIMARY KEY,
    name VARCHAR(20) UNIQUE NOT NULL,
    description TEXT,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),

    CONSTRAINT valid_source CHECK (char_length(name) BETWEEN 2 AND 20)
);
COMMENT ON TABLE income_sources IS 'Источники поступления платежей';
COMMENT ON COLUMN income_sources.id IS 'ИД записи';
COMMENT ON COLUMN income_sources.name IS 'Название';
COMMENT ON COLUMN income_sources.description IS 'Описание';
COMMENT ON COLUMN income_sources.created_at IS 'Дата создания записи';

CREATE TABLE income (
    id SERIAL PRIMARY KEY,
    amount NUMERIC(15, 2) NOT NULL CHECK (amount >= 0),
    currency_code CHAR(3) NOT NULL,
    date DATE NOT NULL DEFAULT CURRENT_DATE,
    source_id INT NOT NULL REFERENCES income_sources(id),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);
COMMENT ON TABLE income IS 'Поступления платежей';
COMMENT ON COLUMN income.id IS 'ИД записи';
COMMENT ON COLUMN income.amount IS 'ISO 4217 код валюты';
COMMENT ON COLUMN income.currency_code IS 'Сумма';
COMMENT ON COLUMN income.date IS 'Дата';
COMMENT ON COLUMN income.source_id IS 'Источник';
COMMENT ON COLUMN income.created_at IS 'Дата создания записи';

CREATE INDEX ON income (date);

-- +migrate Down

DROP TABLE IF EXISTS income;
DROP TABLE IF EXISTS income_sources;
