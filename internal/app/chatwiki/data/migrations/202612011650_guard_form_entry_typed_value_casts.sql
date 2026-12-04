-- +goose Up

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION form_entry_typed_value(raw_value jsonb, field_type text) RETURNS jsonb
LANGUAGE sql STABLE PARALLEL SAFE AS $$
    -- Guard the cast input so inlining cannot fold a cast of an invalid constant.
    SELECT CASE field_type
        WHEN 'string' THEN CASE jsonb_typeof(raw_value)
            WHEN 'string' THEN raw_value
            WHEN 'number' THEN to_jsonb(raw_value #>> '{}')
            WHEN 'boolean' THEN to_jsonb(raw_value #>> '{}')
        END
        WHEN 'integer' THEN CASE jsonb_typeof(raw_value)
            WHEN 'number' THEN to_jsonb((CASE
                WHEN raw_value::numeric = trunc(raw_value::numeric)
                    AND raw_value::numeric BETWEEN '-9223372036854775808'::numeric AND '9223372036854775807'::numeric
                THEN raw_value
            END)::bigint)
            WHEN 'string' THEN to_jsonb((CASE
                WHEN pg_input_is_valid(raw_value #>> '{}', 'bigint') THEN raw_value #>> '{}'
            END)::bigint)
        END
        WHEN 'number' THEN CASE
            WHEN abs((CASE
                WHEN pg_input_is_valid(raw_value #>> '{}', 'double precision') THEN raw_value #>> '{}'
            END)::double precision) < 'Infinity'::double precision
            THEN to_jsonb((CASE
                WHEN pg_input_is_valid(raw_value #>> '{}', 'double precision') THEN raw_value #>> '{}'
            END)::double precision)
        END
        WHEN 'boolean' THEN CASE jsonb_typeof(raw_value)
            WHEN 'boolean' THEN raw_value
            WHEN 'number' THEN CASE raw_value WHEN '0'::jsonb THEN 'false'::jsonb WHEN '1'::jsonb THEN 'true'::jsonb END
            WHEN 'string' THEN to_jsonb((CASE
                WHEN pg_input_is_valid(raw_value #>> '{}', 'boolean') THEN raw_value #>> '{}'
            END)::boolean)
        END
    END
$$;
-- +goose StatementEnd

-- +goose Down

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION form_entry_typed_value(raw_value jsonb, field_type text) RETURNS jsonb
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
