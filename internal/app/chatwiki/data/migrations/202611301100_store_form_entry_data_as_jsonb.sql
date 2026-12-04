-- +goose Up

LOCK TABLE form_field_value IN SHARE MODE;

-- Align legacy ownership before converting the values. Keep unmatched records intact.
UPDATE form_entry e SET admin_user_id = owner.admin_user_id
FROM form owner
WHERE e.form_id = owner.id AND e.admin_user_id IS DISTINCT FROM owner.admin_user_id;

UPDATE form_field f SET admin_user_id = owner.admin_user_id
FROM form owner
WHERE f.form_id = owner.id AND f.admin_user_id IS DISTINCT FROM owner.admin_user_id;

UPDATE form_field_value v SET admin_user_id = owner.admin_user_id
FROM form owner
JOIN form_entry e ON e.form_id = owner.id
JOIN form_field f ON f.form_id = owner.id
WHERE v.form_entry_id = e.id AND v.form_field_id = f.id
  AND v.admin_user_id IS DISTINCT FROM owner.admin_user_id;

ALTER TABLE form_entry ADD COLUMN entry_data jsonb NOT NULL DEFAULT '{}'::jsonb;
COMMENT ON COLUMN form_entry.entry_data IS '数据行字段值，以字段 ID 为键保存 JSON 标量';

CREATE TEMP TABLE form_entry_backfill_values ON COMMIT DROP AS
SELECT DISTINCT ON (v.form_entry_id, v.form_field_id)
    v.form_entry_id, v.form_field_id, v.type,
    CASE v.type
        WHEN 'string' THEN to_jsonb(v.string_content)
        WHEN 'integer' THEN to_jsonb(v.integer_content)
        WHEN 'number' THEN to_jsonb(v.number_content)
        WHEN 'boolean' THEN to_jsonb(v.boolean_content)
    END AS value
FROM form_field_value v
JOIN form_entry e ON e.id = v.form_entry_id
JOIN form owner ON owner.id = e.form_id
JOIN form_field f ON f.id = v.form_field_id AND f.form_id = e.form_id
ORDER BY v.form_entry_id, v.form_field_id, v.update_time DESC, v.id DESC;

-- +goose StatementBegin
DO $$
DECLARE
    invalid_value record;
BEGIN
    SELECT form_entry_id, form_field_id, type INTO invalid_value
    FROM form_entry_backfill_values
    WHERE value IS NULL OR (type = 'number' AND jsonb_typeof(value) <> 'number')
    LIMIT 1;
    IF FOUND THEN
        RAISE EXCEPTION 'Value cannot be migrated to JSONB for entry %, field %, type %',
            invalid_value.form_entry_id, invalid_value.form_field_id, invalid_value.type;
    END IF;
END $$;
-- +goose StatementEnd

WITH row_data AS (
    SELECT form_entry_id, jsonb_object_agg(form_field_id::text, value) AS entry_data
    FROM form_entry_backfill_values
    GROUP BY form_entry_id
)
UPDATE form_entry e SET entry_data = row_data.entry_data
FROM row_data WHERE e.id = row_data.form_entry_id;

-- +goose StatementBegin
CREATE FUNCTION form_entry_string_fields(raw_entry jsonb) RETURNS jsonb
LANGUAGE sql IMMUTABLE STRICT PARALLEL SAFE AS $$
    SELECT COALESCE(jsonb_object_agg(key, true), '{}'::jsonb)
    FROM jsonb_each(raw_entry) WHERE jsonb_typeof(value) = 'string'
$$;
-- +goose StatementEnd

CREATE INDEX form_entry_active_scope_id_idx ON form_entry (admin_user_id, form_id, id) WHERE delete_time = 0;
CREATE INDEX form_entry_active_data_gin_idx ON form_entry USING gin
    (entry_data jsonb_path_ops, form_entry_string_fields(entry_data) jsonb_path_ops) WHERE delete_time = 0;

-- +goose StatementBegin
CREATE FUNCTION form_entry_typed_value(raw_value jsonb, field_type text) RETURNS jsonb
LANGUAGE sql STABLE PARALLEL SAFE AS $$
    SELECT CASE field_type
        WHEN 'string' THEN CASE jsonb_typeof(raw_value)
            WHEN 'string' THEN raw_value
            WHEN 'number' THEN to_jsonb(raw_value #>> '{}')
            WHEN 'boolean' THEN to_jsonb(raw_value #>> '{}')
        END
        WHEN 'integer' THEN CASE jsonb_typeof(raw_value)
            WHEN 'number' THEN CASE
                WHEN raw_value::numeric = trunc(raw_value::numeric)
                    AND raw_value::numeric BETWEEN '-9223372036854775808'::numeric AND '9223372036854775807'::numeric
                THEN to_jsonb(raw_value::bigint)
            END
            WHEN 'string' THEN CASE
                WHEN pg_input_is_valid(raw_value #>> '{}', 'bigint') THEN to_jsonb((raw_value #>> '{}')::bigint)
            END
        END
        WHEN 'number' THEN CASE
            WHEN pg_input_is_valid(raw_value #>> '{}', 'double precision') THEN CASE
                WHEN abs((raw_value #>> '{}')::double precision) < 'Infinity'::double precision
                THEN to_jsonb((raw_value #>> '{}')::double precision)
            END
        END
        WHEN 'boolean' THEN CASE jsonb_typeof(raw_value)
            WHEN 'boolean' THEN raw_value
            WHEN 'number' THEN CASE raw_value WHEN '0'::jsonb THEN 'false'::jsonb WHEN '1'::jsonb THEN 'true'::jsonb END
            WHEN 'string' THEN CASE
                WHEN pg_input_is_valid(raw_value #>> '{}', 'boolean') THEN to_jsonb((raw_value #>> '{}')::boolean)
            END
        END
    END
$$;
-- +goose StatementEnd

-- +goose Down

LOCK TABLE form_entry IN ACCESS EXCLUSIVE MODE;
LOCK TABLE form_field_value IN SHARE ROW EXCLUSIVE MODE;

-- Recover values according to the current field definition.
CREATE TEMP TABLE form_entry_rollback_values ON COMMIT DROP AS
SELECT owner.admin_user_id, e.id AS form_entry_id, f.id AS form_field_id, converted.value, e.create_time, e.update_time,
    f.type
FROM form_entry e
JOIN form owner ON owner.id = e.form_id
CROSS JOIN LATERAL jsonb_each(e.entry_data) item
JOIN form_field f ON f.id = item.key::integer AND f.form_id = e.form_id
CROSS JOIN LATERAL (SELECT form_entry_typed_value(item.value, f.type) AS value) converted;

-- A rollback must not silently turn an invalid value into 0, false, or an empty string.
-- Abort before deleting the legacy rows when the current field type cannot represent a value.
-- +goose StatementBegin
DO $$
DECLARE
    invalid_value record;
BEGIN
    SELECT form_entry_id, form_field_id, type INTO invalid_value
    FROM form_entry_rollback_values
    WHERE value IS NULL
    LIMIT 1;
    IF FOUND THEN
        RAISE EXCEPTION 'Value cannot be restored for entry %, field %, current type %',
            invalid_value.form_entry_id, invalid_value.form_field_id, invalid_value.type;
    END IF;
END $$;
-- +goose StatementEnd

DELETE FROM form_field_value v USING form_entry e, form owner
WHERE v.form_entry_id = e.id AND owner.id = e.form_id;

-- JSONB can contain text that exceeds the old B-tree index entry size.
DROP INDEX IF EXISTS form_field_value_admin_user_id_form_entry_id_form_field_id__idx;
CREATE INDEX IF NOT EXISTS form_field_value_entry_field_idx ON form_field_value (form_entry_id, form_field_id, admin_user_id);

INSERT INTO form_field_value (admin_user_id, form_entry_id, form_field_id, type,
    string_content, integer_content, number_content, boolean_content, create_time, update_time)
SELECT admin_user_id, form_entry_id, form_field_id, type,
    CASE WHEN type = 'string' THEN value #>> '{}' ELSE '' END,
    CASE WHEN type = 'integer' THEN value::bigint ELSE 0 END,
    CASE WHEN type = 'number' THEN value::double precision ELSE 0 END,
    CASE WHEN type = 'boolean' THEN value::boolean ELSE false END,
    create_time, update_time
FROM form_entry_rollback_values;

DROP INDEX form_entry_active_scope_id_idx;
DROP INDEX form_entry_active_data_gin_idx;
DROP FUNCTION form_entry_string_fields(jsonb);
DROP FUNCTION form_entry_typed_value(jsonb, text);
ALTER TABLE form_entry DROP COLUMN entry_data;
