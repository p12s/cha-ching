-- +migrate Up

-- +migrate StatementBegin
DO
$$
    BEGIN

        IF EXISTS (
            SELECT FROM information_schema.tables 
            WHERE table_name = 'income_sources') 
        THEN
            ALTER TABLE income_sources RENAME TO source;
        END IF;
    
    END;
$$
LANGUAGE plpgsql;
-- +migrate StatementEnd


-- +migrate Down

-- +migrate StatementBegin
DO
$$
    BEGIN

        IF EXISTS (
            SELECT FROM information_schema.tables 
            WHERE table_name = 'source') 
        THEN
            ALTER TABLE source RENAME TO income_sources;
        END IF;
    
    END;
$$
LANGUAGE plpgsql;
-- +migrate StatementEnd
