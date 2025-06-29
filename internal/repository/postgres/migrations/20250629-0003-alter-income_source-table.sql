-- +migrate Up

CREATE TABLE IF NOT EXISTS "user" (
    id SERIAL PRIMARY KEY,
    tg_id BIGINT UNIQUE NOT NULL,
    chat_id BIGINT UNIQUE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);
COMMENT ON TABLE "user" IS 'Users table';
COMMENT ON COLUMN "user".tg_id IS 'Telegram ID';
COMMENT ON COLUMN "user".chat_id IS 'Telegram Chat ID';
COMMENT ON COLUMN "user".created_at IS 'Record creation date';


TRUNCATE TABLE income CASCADE;
TRUNCATE TABLE source CASCADE;

-- +migrate StatementBegin
DO
$$
    BEGIN

        IF NOT EXISTS (
            SELECT 1 FROM information_schema.columns 
            WHERE table_name = 'income' AND column_name = 'tg_id'
        ) THEN
            ALTER TABLE income ADD COLUMN tg_id BIGINT NOT NULL;
        END IF;
    
        ALTER TABLE income ADD CONSTRAINT fk_income_tg_id
            FOREIGN KEY (tg_id) REFERENCES "user"(tg_id) ON DELETE CASCADE;
        
        CREATE INDEX IF NOT EXISTS idx_income_tg_id ON income(tg_id);

    END;
$$
LANGUAGE plpgsql;
-- +migrate StatementEnd


-- +migrate StatementBegin
DO
$$
    BEGIN

        IF NOT EXISTS (
            SELECT 1 FROM information_schema.columns 
            WHERE table_name = 'source' AND column_name = 'tg_id'
        ) THEN
            ALTER TABLE source ADD COLUMN tg_id BIGINT NOT NULL;
        END IF;
    
        ALTER TABLE source ADD CONSTRAINT fk_source_tg_id
            FOREIGN KEY (tg_id) REFERENCES "user"(tg_id) ON DELETE CASCADE;

        CREATE INDEX IF NOT EXISTS idx_source_tg_id ON source(tg_id);

    END;
$$
LANGUAGE plpgsql;
-- +migrate StatementEnd



-- +migrate Down

DROP INDEX IF EXISTS idx_income_tg_id;
DROP INDEX IF EXISTS idx_source_tg_id;

ALTER TABLE income DROP CONSTRAINT IF EXISTS fk_income_tg_id;
ALTER TABLE source DROP CONSTRAINT IF EXISTS fk_source_tg_id;

ALTER TABLE income DROP COLUMN IF EXISTS tg_id;
ALTER TABLE source DROP COLUMN IF EXISTS tg_id;

DROP TABLE IF EXISTS "user";
