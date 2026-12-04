// Copyright © 2016 - 2025 Wuhan Sesame Small Customer Service Network Technology Co., Ltd.

package common

import (
	"chatwiki/internal/app/chatwiki/define"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/lib/pq"
	"github.com/spf13/cast"
	"github.com/zhimaAi/go_tools/logs"
	"github.com/zhimaAi/go_tools/msql"
	"github.com/zhimaAi/go_tools/tool"
)

type FormEntryData map[string]any

func DecodeFormEntryData(raw string) (FormEntryData, error) {
	var data FormEntryData
	err := DecodeFormJSON(raw, &data)
	return data, err
}

// DecodeFormJSON preserves numeric literals and requires a single complete JSON value.
func DecodeFormJSON(raw string, dst any) error {
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(dst); err != nil {
		return err
	}
	_, err := decoder.Token()
	if err == io.EOF {
		return nil
	}
	if err == nil {
		return errors.New("unexpected data after JSON value")
	}
	return err
}

func formInteger(value any) (int64, error) {
	number, ok := value.(json.Number)
	if !ok {
		return cast.ToInt64(value), nil
	}
	if integer, err := number.Int64(); err == nil {
		return integer, nil
	}

	// DecodeFormJSON has already validated the number's syntax.
	literal := number.String()
	sign := ""
	if strings.HasPrefix(literal, "-") {
		sign, literal = "-", literal[1:]
	}
	exponent := 0
	if i := strings.IndexAny(literal, "eE"); i >= 0 {
		var err error
		exponent, err = strconv.Atoi(literal[i+1:])
		if err != nil && !errors.Is(err, strconv.ErrRange) {
			return 0, err
		}
		literal = literal[:i]
	}
	whole, fraction, _ := strings.Cut(literal, ".")
	digits := whole + fraction
	significant := strings.TrimLeft(digits, "0")
	if significant == "" {
		return 0, nil
	}

	// Check the decimal point position before applying the exponent or padding.
	integerDigits := len(whole) - (len(digits) - len(significant))
	if exponent <= -integerDigits {
		return 0, nil
	}
	const maxInt64Digits = 19
	if exponent > maxInt64Digits-integerDigits {
		return 0, strconv.ErrRange
	}
	integerDigits += exponent
	if integerDigits <= len(significant) {
		return strconv.ParseInt(sign+significant[:integerDigits], 10, 64)
	}
	return strconv.ParseInt(sign+significant+strings.Repeat("0", integerDigits-len(significant)), 10, 64)
}

func formScalar(fieldType string, value any) (any, error) {
	switch fieldType {
	case `string`:
		return cast.ToString(value), nil
	case `integer`:
		return formInteger(value)
	case `number`:
		if n, ok := value.(json.Number); ok {
			return n.Float64()
		}
		return cast.ToFloat64(value), nil
	case `boolean`:
		if n, ok := value.(json.Number); ok {
			decimal, err := n.Float64()
			if err != nil {
				return nil, err
			}
			return cast.ToBool(decimal), nil
		}
		return cast.ToBool(value), nil
	}
	return nil, nil
}

// ProjectFormEntryData converts only the requested keys for the rows returned by a query.
func ProjectFormEntryData(query *msql.Builder, adminUserId, formId int, fieldIds []string) {
	query.Field(`id`).Field(`(
		SELECT COALESCE(jsonb_object_agg(fields.key, form_entry_typed_value(form_entry.entry_data -> fields.key, fields.value)), '{}'::jsonb)
		FROM jsonb_each_text((
			SELECT jsonb_object_agg(f.id::text, f.type)
			FROM form_field f WHERE f.admin_user_id = $1 AND f.form_id = $2 AND f.id = ANY($3::integer[])
		)) AS fields
		WHERE form_entry.entry_data ? fields.key
	) AS entry_data`, adminUserId, formId, pq.Array(fieldIds))
}

func FormEntryQuery(adminUserId, formId, relationship int, conditions []define.FormFilterCondition) (*msql.Builder, error) {
	filter, args, err := formEntryFilter(adminUserId, formId, relationship, conditions, 0)
	if err != nil {
		return nil, err
	}
	return msql.Model(`form_entry`, define.Postgres).
		Where(`admin_user_id`, cast.ToString(adminUserId)).Where(`form_id`, cast.ToString(formId)).
		Where(`delete_time = 0`).WhereRaw(filter, args...), nil
}

var formComparisonOperators = map[string]string{
	`eq`: `=`, `gt`: `>`, `gte`: `>=`, `lt`: `<`, `lte`: `<=`, `between`: `BETWEEN`,
}

func formEntryFilter(adminUserId, formId, relationship int, conditions []define.FormFilterCondition, offset int) (string, []any, error) {
	if len(conditions) == 0 {
		return ``, nil, nil
	}
	join := ` AND `
	if relationship == 2 {
		join = ` OR `
	} else if relationship != 1 {
		return ``, nil, fmt.Errorf("invalid form filter relationship %d", relationship)
	}
	var args []any
	bind := func(value any) string {
		args = append(args, value)
		return `$` + strconv.Itoa(offset+len(args))
	}
	clauses := make([]string, 0, len(conditions))
	for _, condition := range conditions {
		fieldType, rule, _ := strings.Cut(condition.Rule, `_`)
		fieldId := condition.FormFieldId
		if fieldId < 0 || (fieldId == 0 && fieldType != `integer`) {
			return ``, nil, fmt.Errorf("invalid form filter field %d", fieldId)
		}
		key := strconv.Itoa(fieldId)
		raw := func() string { return `entry_data -> ` + bind(key) + `::text` }
		expression := func() string {
			return `form_entry_typed_value(` + raw() + `, ` + bind(fieldType) + `::text)`
		}
		value := condition.RuleValue1
		var clause string
		switch fieldType {
		case `string`:
			switch rule {
			case `empty`:
				// Only the empty string can convert to an empty string.
				clause = `entry_data @> jsonb_build_object(` + bind(key) + `::text, ''::text)`
			case `eq`:
				// A number or boolean can only convert to a numeric string, "true" or "false".
				// Use raw string containment for all exact matches and evaluate conversion where needed.
				clause = `(entry_data @> jsonb_build_object(` + bind(key) + `::text, ` + bind(value) + `::text) OR ((` +
					bind(value) + `::text IN ('true', 'false') OR ` + bind(value) + `::text ~ '^-?[0-9]+([.][0-9]+)?([eE][+-]?[0-9]+)?$') AND ` +
					`(` + expression() + ` #>> '{}') = ` + bind(value) + `::text))`
			case `neq`, `not_empty`, `contain`, `not_contain`:
				operator := `<>`
				switch rule {
				case `not_empty`:
					value = ``
				case `contain`:
					operator, value = `LIKE`, `%`+value+`%`
				case `not_contain`:
					operator, value = `NOT LIKE`, `%`+value+`%`
				}
				clause = `(` + expression() + ` #>> '{}') ` + operator + ` ` + bind(value)
			}
		case `boolean`:
			if rule == `true` || rule == `false` {
				clause = expression() + ` = to_jsonb(` + bind(rule == `true`) + `::boolean)`
			}
		case `integer`, `number`:
			operator := formComparisonOperators[rule]
			if operator == `` {
				break
			}
			convertOperand := func(value string) string {
				return `form_entry_typed_value(to_jsonb(` + bind(value) + `::text), ` + bind(fieldType) + `::text)`
			}
			operand := func(value string) string {
				sql := `(SELECT ` + convertOperand(value) + `)`
				if fieldId == 0 {
					sql += `::bigint`
				}
				return sql
			}
			if fieldId != 0 && fieldType == `integer` && rule == `eq` {
				// Use GIN for raw matches and only convert rows that store a string at this key.
				clause = `(entry_data @> (SELECT jsonb_build_object(` + bind(key) + `::text, v.value)` +
					` FROM (SELECT ` + convertOperand(value) + ` AS value) v WHERE v.value IS NOT NULL) OR (` +
					`form_entry_string_fields(entry_data) @> jsonb_build_object(` + bind(key) + `::text, true)` +
					` AND ` + expression() + ` = ` + operand(value) + `))`
				break
			}
			lhs := `id`
			if fieldId != 0 {
				lhs = expression()
			}
			clause = lhs + ` ` + operator + ` ` + operand(value)
			if rule == `between` {
				clause += ` AND ` + operand(condition.RuleValue2)
			}
		}
		if clause == `` {
			return ``, nil, fmt.Errorf("unsupported form filter rule %q", condition.Rule)
		}
		if fieldId != 0 {
			// Saved rules can outlive a field definition. Only current, scoped fields can match.
			clause += ` AND EXISTS (SELECT 1 FROM form_field WHERE id = ` + bind(fieldId) +
				` AND admin_user_id = ` + bind(adminUserId) + ` AND form_id = ` + bind(formId) + ` AND type = ` + bind(fieldType) + `)`
		}
		clauses = append(clauses, `(`+clause+`)`)
	}
	return `(` + strings.Join(clauses, join) + `)`, args, nil
}

func SaveFormEntry(adminUserId, formId, formEntryId int, entryValues map[string]any) error {
	return writeFormEntries(adminUserId, formId, formEntryId, entryValues, 0, nil)
}

func UpdateFormEntries(adminUserId, formId int, entryValues map[string]any, relationship int, conditions []define.FormFilterCondition) error {
	if len(conditions) == 0 {
		return errors.New("form entry update requires filter conditions")
	}
	return writeFormEntries(adminUserId, formId, 0, entryValues, relationship, conditions)
}

func writeFormEntries(adminUserId, formId, formEntryId int, entryValues map[string]any, relationship int, conditions []define.FormFilterCondition) error {
	const fieldsSQL = `SELECT id, name, type, required FROM form_field WHERE admin_user_id = $1 AND form_id = $2 ORDER BY id FOR SHARE`
	tx, err := msql.Begin(define.Postgres)
	if err != nil {
		logs.Error(`sql:%s,err:%s`, fieldsSQL, err.Error())
		return err
	}
	defer tx.Rollback()
	fields, err := msql.RawValues(define.Postgres, fieldsSQL, tx, adminUserId, formId)
	if err != nil {
		logs.Error(`sql:%s,err:%s`, fieldsSQL, err.Error())
		return err
	}
	insert := formEntryId <= 0 && len(conditions) == 0
	data := make(FormEntryData, len(fields))
	for _, field := range fields {
		value, supplied := entryValues[field[`name`]]
		if !supplied {
			if !insert {
				continue
			}
			if cast.ToBool(field[`required`]) {
				return fmt.Errorf("lack param field %s", field[`name`])
			}
		}
		typed, err := formScalar(field[`type`], value)
		if err != nil {
			return fmt.Errorf("invalid value for field %s: %w", field[`name`], err)
		}
		if typed != nil {
			data[field[`id`]] = typed
		}
	}
	encoded, err := tool.JsonEncode(data)
	if err != nil {
		return err
	}
	query := `INSERT INTO form_entry (entry_data, create_time, update_time, admin_user_id, form_id) VALUES ($1::jsonb, $2, $2, $3, $4)`
	args := []any{encoded, tool.Time2Int(), adminUserId, formId}
	if !insert {
		query = `UPDATE form_entry SET entry_data = entry_data || $1::jsonb, update_time = $2 WHERE admin_user_id = $3 AND form_id = $4 AND delete_time = 0`
		if formEntryId > 0 {
			query += ` AND id = $5`
			args = append(args, formEntryId)
		} else {
			filter, filterArgs, err := formEntryFilter(adminUserId, formId, relationship, conditions, len(args))
			if err != nil {
				return err
			}
			query += ` AND ` + filter
			args = append(args, filterArgs...)
		}
	}
	result, err := msql.RawExec(define.Postgres, query, tx, args...)
	if err != nil {
		logs.Error(`sql:%s,err:%s`, query, err.Error())
		return err
	}
	if formEntryId > 0 {
		affected, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if affected == 0 {
			return errors.New("form entry not found")
		}
	}
	if err := tx.Commit(); err != nil {
		logs.Error(`sql:%s,err:%s`, query, err.Error())
		return err
	}
	return nil
}

func DeleteFormField(adminUserId, formId, fieldId int) error {
	m := msql.Model(`form_field`, define.Postgres)
	if err := m.Begin(); err != nil {
		logs.Error(`sql:BEGIN form field deletion,err:%s`, err.Error())
		return err
	}
	defer m.Rollback()
	if _, err := m.Where(`admin_user_id`, cast.ToString(adminUserId)).
		Where(`form_id`, cast.ToString(formId)).Where(`id`, cast.ToString(fieldId)).Delete(); err != nil {
		logs.Error(`sql:%s,err:%s`, m.GetLastSql(), err.Error())
		return err
	}
	key := strconv.Itoa(fieldId)
	if _, err := m.Table(`form_entry`).Where(`admin_user_id`, cast.ToString(adminUserId)).
		Where(`form_id`, cast.ToString(formId)).WhereRaw(`entry_data ? $1::text`, key).
		Update2(`entry_data = entry_data - $1::text`, key); err != nil {
		logs.Error(`sql:%s,err:%s`, m.GetLastSql(), err.Error())
		return err
	}
	count, err := m.Table(`form_filter_condition`).Where(`form_field_id`, key).Delete()
	if err != nil {
		logs.Error(`sql:%s,err:%s`, m.GetLastSql(), err.Error())
		return err
	}
	if count > 0 {
		if _, err := m.Table(`form_filter`).Where(`form_id`, cast.ToString(formId)).
			Where(`NOT EXISTS (SELECT 1 FROM form_filter_condition WHERE form_filter_id = form_filter.id)`).Delete(); err != nil {
			logs.Error(`sql:%s,err:%s`, m.GetLastSql(), err.Error())
			return err
		}
	}
	return m.Commit()
}
