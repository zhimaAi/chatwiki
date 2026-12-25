-- +goose Up

-- Read-only preflight: copy the WITH query below, starting at WITH candidates.
-- Replace its final SELECT * FROM fixes with this summary to avoid exposing values:
-- SELECT admin_user_id, form_id, field_id, field_type, count(*) AS changed,
--        count(*) FILTER (WHERE new_value IS NULL) AS removed,
--        count(*) FILTER (WHERE needs_backup) AS backed_up
-- FROM fixes GROUP BY admin_user_id, form_id, field_id, field_type;

-- Keep the configuration and entries stable, including soft-deleted rows.
LOCK TABLE form_field IN SHARE MODE;
LOCK TABLE form_entry IN SHARE ROW EXCLUSIVE MODE;

CREATE TEMP TABLE form_entry_type_fixes ON COMMIT DROP AS
WITH candidates AS (
    SELECT e.admin_user_id, e.form_id, e.id AS entry_id, f.id AS field_id, f.type AS field_type,
        item.value AS original_value, jsonb_typeof(item.value) AS source_type
    FROM form_entry e
    CROSS JOIN LATERAL jsonb_each(e.entry_data) AS item
    JOIN form_field f ON f.admin_user_id = e.admin_user_id
        AND f.form_id = e.form_id AND f.id::text = item.key
    WHERE CASE f.type
        -- JSONB uses number for both integers and decimals. Canonicalize 1.0 to 1 too.
        WHEN 'integer' THEN CASE WHEN jsonb_typeof(item.value) = 'number' THEN
            scale(item.value::numeric) > 0 OR item.value::numeric NOT BETWEEN -9223372036854775808 AND 9223372036854775807
            ELSE true END
        WHEN 'number' THEN jsonb_typeof(item.value) <> 'number'
        WHEN 'boolean' THEN jsonb_typeof(item.value) <> 'boolean'
        WHEN 'string' THEN jsonb_typeof(item.value) <> 'string'
        ELSE false
    END
), tokens AS (
    SELECT c.*, CASE WHEN source_type = 'string' THEN
        lower(translate(btrim(original_value #>> '{}', E' \t\r\n\f\013　'),
            '０１２３４５６７８９＋－．Ｅｅ', '0123456789+-.Ee'))
    END AS token
    FROM candidates c
), prefixes AS (
    -- Non-capturing groups make substring return the entire signed decimal prefix.
    -- An incomplete exponent ends the prefix before the "e".
    SELECT t.*, substring(token FROM '^[+-]?(?:[0-9]+(?:[.][0-9]*)?|[.][0-9]+)(?:e[+-]?[0-9]+)?') AS num_prefix
    FROM tokens t
), parsed AS MATERIALIZED (
    SELECT admin_user_id, form_id, entry_id, field_id, field_type, original_value, source_type, token,
        CASE source_type
            WHEN 'number' THEN original_value::numeric
            WHEN 'boolean' THEN CASE WHEN original_value = 'true'::jsonb THEN 1 ELSE 0 END
            WHEN 'string' THEN CASE
                -- Only a missing prefix defaults to zero. Overflow must remain a failed conversion.
                WHEN num_prefix IS NULL AND field_type IN ('number', 'integer') THEN 0
                -- Boolean fields require a complete numeric token, never a mixed value like "123abc".
                WHEN (field_type <> 'boolean' OR num_prefix = token)
                    AND pg_input_is_valid(num_prefix, 'numeric') THEN num_prefix::numeric
            END
        END AS n
    FROM prefixes
), converted AS (
    SELECT admin_user_id, form_id, entry_id, field_id, field_type, original_value, source_type,
        CASE field_type
            WHEN 'string' THEN CASE WHEN source_type IN ('number', 'boolean')
                THEN to_jsonb(original_value #>> '{}') END
            WHEN 'integer' THEN CASE
                WHEN trunc(n) BETWEEN -9223372036854775808 AND 9223372036854775807
                THEN to_jsonb(trunc(n)::bigint) END
            -- Check the application's float range, but never round through float8.
            WHEN 'number' THEN CASE WHEN pg_input_is_valid(n::text, 'double precision')
                THEN to_jsonb(n) END
            WHEN 'boolean' THEN CASE
                WHEN n IS NOT NULL THEN to_jsonb(n <> 0)
                WHEN token IN ('true', 't', 'yes', 'y', 'on', '是', '真', '开') THEN 'true'::jsonb
                WHEN token IN ('false', 'f', 'no', 'n', 'off', '否', '假', '关') THEN 'false'::jsonb
            END
        END AS new_value
    FROM parsed
), fixes AS (
    -- Back up by source and target type even when the text is unchanged, e.g. "123" to 123.
    SELECT admin_user_id, form_id, entry_id, field_id, field_type, original_value, new_value,
        (new_value IS NULL
            OR (source_type = 'string' AND field_type IN ('number', 'integer', 'boolean'))
            OR (source_type = 'number' AND field_type IN ('integer', 'boolean'))) AS needs_backup
    FROM converted
)
SELECT * FROM fixes;

-- SQL NULL in converted_value means removed. A non-NULL value was written successfully.
-- The archive and business data commit together. Leave previous backups intact on retry.
-- +goose StatementBegin
DO $$
DECLARE
    backup_count bigint;
    saved_count bigint;
BEGIN
    SELECT count(*) INTO backup_count FROM form_entry_type_fixes WHERE needs_backup;
    IF backup_count > 0 THEN
        CREATE TABLE IF NOT EXISTS form_entry_type_backup_202612160930 (
            id bigserial PRIMARY KEY,
            admin_user_id integer NOT NULL,
            form_id integer NOT NULL,
            entry_id integer NOT NULL,
            field_id integer NOT NULL,
            field_type varchar(100) NOT NULL,
            original_value jsonb NOT NULL,
            create_time integer NOT NULL,
            update_time integer NOT NULL
        );
        -- Earlier archives contained only failed conversions.
        ALTER TABLE form_entry_type_backup_202612160930 ADD COLUMN IF NOT EXISTS converted_value jsonb;

        INSERT INTO form_entry_type_backup_202612160930
            (admin_user_id, form_id, entry_id, field_id, field_type, original_value, converted_value, create_time, update_time)
        SELECT admin_user_id, form_id, entry_id, field_id, field_type, original_value, new_value,
            extract(epoch FROM now())::integer, extract(epoch FROM now())::integer
        FROM form_entry_type_fixes WHERE needs_backup;
        GET DIAGNOSTICS saved_count = ROW_COUNT;
        IF saved_count <> backup_count THEN
            RAISE EXCEPTION 'Archived % of % form values', saved_count, backup_count;
        END IF;
        RAISE NOTICE 'Archived % original form values in form_entry_type_backup_202612160930', saved_count;
    END IF;
END $$;
-- +goose StatementEnd

-- One update per entry, even when it has both convertible and unconvertible values.
WITH patches AS (
    SELECT admin_user_id, form_id, entry_id,
        COALESCE(jsonb_object_agg(field_id::text, new_value) FILTER (WHERE new_value IS NOT NULL), '{}'::jsonb) AS data,
        COALESCE(array_agg(field_id::text) FILTER (WHERE new_value IS NULL), '{}'::text[]) AS removed_keys
    FROM form_entry_type_fixes
    GROUP BY admin_user_id, form_id, entry_id
)
UPDATE form_entry e SET entry_data = (e.entry_data - patches.removed_keys) || patches.data
FROM patches WHERE e.id = patches.entry_id AND e.form_id = patches.form_id AND e.admin_user_id = patches.admin_user_id;

-- A missing key yields SQL NULL, distinct from a stored JSON null.
-- +goose StatementBegin
DO $$
DECLARE
    invalid_record record;
BEGIN
    SELECT fix.* INTO invalid_record
    FROM form_entry_type_fixes fix
    LEFT JOIN form_entry e ON e.id = fix.entry_id AND e.form_id = fix.form_id AND e.admin_user_id = fix.admin_user_id
    WHERE e.id IS NULL
       OR (e.entry_data -> fix.field_id::text) IS DISTINCT FROM fix.new_value
       OR (fix.new_value IS NOT NULL AND jsonb_typeof(fix.new_value) <>
           CASE WHEN fix.field_type = 'integer' THEN 'number' ELSE fix.field_type END)
    LIMIT 1;
    IF FOUND THEN
        RAISE EXCEPTION 'Failed to verify form %, entry %, field %, expected %',
            invalid_record.form_id, invalid_record.entry_id, invalid_record.field_id, invalid_record.field_type;
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down

-- Keep the archive. Do not overwrite newer edits. Full restoration requires a pre-migration backup.
SELECT 1;
