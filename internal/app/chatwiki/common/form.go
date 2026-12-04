// Copyright © 2016- 2025 Wuhan Sesame Small Customer Service Network Technology Co., Ltd.

package common

import (
	"chatwiki/internal/app/chatwiki/define"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/spf13/cast"
	"github.com/zhimaAi/go_tools/logs"
	"github.com/zhimaAi/go_tools/msql"
	"github.com/zhimaAi/llm_adaptor/v2/chat"
)

func GetFormInfo(formId, adminUserId int) (msql.Params, error) {
	form, err := msql.Model(`form`, define.Postgres).
		Where(`admin_user_id`, cast.ToString(adminUserId)).
		Where(`id`, cast.ToString(formId)).
		Find()
	if err != nil {
		return nil, err
	}
	if len(form) == 0 {
		return nil, nil
	} else {
		entryCount, err := msql.Model(`form_entry`, define.Postgres).
			Where(`admin_user_id`, cast.ToString(adminUserId)).
			Where(`form_id`, cast.ToString(formId)).
			Where(`delete_time`, `0`).
			Count()
		if err != nil {
			return nil, err
		}
		form[`entry_count`] = cast.ToString(entryCount)
		return form, nil
	}
}

func GetFormEntryList(adminUserId, formId, filterId, page, size int, startTimeStamp, endTimeStamp int64) ([]map[string]any, int, error) {
	formFields, err := msql.Model(`form_field`, define.Postgres).
		Where(`admin_user_id`, cast.ToString(adminUserId)).
		Where(`form_id`, cast.ToString(formId)).
		Select()
	if err != nil {
		return nil, 0, err
	}

	var relationship int
	var conditions []define.FormFilterCondition
	if filterId > 0 {
		filter, err := msql.Model(`form_filter`, define.Postgres).
			Where(`form_id`, cast.ToString(formId)).
			Where(`id`, cast.ToString(filterId)).
			Find()
		if err != nil {
			return nil, 0, err
		}
		if len(filter) == 0 {
			return nil, 0, errors.New(`filter not found`)
		}
		filterConditions, err := msql.Model(`form_filter_condition`, define.Postgres).
			Where(`form_filter_id`, cast.ToString(filterId)).
			Select()
		if err != nil {
			return nil, 0, err
		}
		if len(filterConditions) == 0 {
			return nil, 0, errors.New(`filter condition not found`)
		}
		for _, filterCondition := range filterConditions {
			conditions = append(conditions, define.FormFilterCondition{
				FormFieldId: cast.ToInt(filterCondition[`form_field_id`]),
				Rule:        cast.ToString(filterCondition[`rule`]),
				RuleValue1:  cast.ToString(filterCondition[`rule_value1`]),
				RuleValue2:  cast.ToString(filterCondition[`rule_value2`]),
			})
		}
		relationship = cast.ToInt(filter[`type`])
	}

	m, err := FormEntryQuery(adminUserId, formId, relationship, conditions)
	if err != nil {
		return nil, 0, err
	}
	if startTimeStamp > 0 && endTimeStamp > 0 {
		m.WhereBetween(`create_time`, startTimeStamp, endTimeStamp)
	}
	fieldIds := make([]string, 0, len(formFields))
	for _, field := range formFields {
		fieldIds = append(fieldIds, field[`id`])
	}
	ProjectFormEntryData(m, adminUserId, formId, fieldIds)
	entries, total, err := m.Order(`id desc`).Paginate(page, size)
	if err != nil {
		logs.Error(`sql:%s,err:%s`, m.GetLastSql(), err.Error())
		return nil, 0, err
	}
	list := make([]map[string]any, 0, len(entries))
	for _, entry := range entries {
		data, err := DecodeFormEntryData(entry[`entry_data`])
		if err != nil {
			return nil, 0, err
		}
		row := make(map[string]any, len(formFields)+1)
		row[`id`] = entry[`id`]
		for _, field := range formFields {
			value, exists := data[field[`id`]]
			switch {
			case !exists:
				row[field[`name`]] = ``
			case value == nil:
				row[field[`name`]] = nil
			default:
				row[field[`name`]] = fmt.Sprint(value)
			}
		}
		list = append(list, row)
	}
	return list, total, nil
}

func GetFormEntryCountByFilter(adminUserId, formId, relationship int, filterConditions []define.FormFilterCondition) (int, error) {
	m, err := FormEntryQuery(adminUserId, formId, relationship, filterConditions)
	if err != nil {
		return 0, err
	}
	count, err := m.Count(`id`)
	if err != nil {
		logs.Error(`sql:%s,err:%s`, m.GetLastSql(), err.Error())
	}
	return count, err
}

func UploadFormFile(adminUserId, formId int, uuid, ext string, fieldsMap map[string]msql.Params, uploadInfoMap []map[string]any) (err error) {
	title := uploadInfoMap[0]
	uploadFormErrData := &define.UploadFormFile{
		Total:   len(uploadInfoMap),
		ErrData: make([]map[string]any, 0),
	}
	errData := make([]map[string]any, 0)
	for _, item := range uploadInfoMap {
		uploadFormErrData.Processed++
		var isErr bool
		if ext == `json` {
			title = item
		}
		for field, fieldData := range fieldsMap {
			if _, ok := title[field]; !ok {
				item[`err_msg`] = `missing field:` + field
				errData = append(errData, item)
				isErr = true
				break
			}
			if cast.ToBool(fieldData[`required`]) {
				empty, err := checkIsNull(fieldData[`type`], item[field])
				if err != nil || empty {
					item[`err_msg`] = `fields required:` + field
					if err != nil {
						item[`err_msg`] = fmt.Sprintf("invalid value for field %s: %v", field, err)
					}
					errData = append(errData, item)
					isErr = true
					break
				}
			}
		}
		if isErr {
			continue
		}
		formEntryId, err := importedFormEntryID(ext, item[`id`])
		if err == nil {
			err = SaveFormEntry(adminUserId, formId, formEntryId, item)
		}
		if err != nil {
			logs.Error(err.Error())
			item[`err_msg`] = err.Error()
			errData = append(errData, item)
			continue
		}
		_ = SetUploadFormFileProc(uuid, uploadFormErrData, time.Duration(3600))
	}
	uploadFormErrData.Finish = true
	uploadFormErrData.ErrData = errData
	_ = SetUploadFormFileProc(uuid, uploadFormErrData, time.Duration(3600))
	return nil
}
func importedFormEntryID(ext string, value any) (int, error) {
	if ext != `json` {
		return cast.ToInt(value), nil
	}
	var id int64
	var err error
	if number, ok := value.(json.Number); ok {
		id, err = formInteger(number)
	} else {
		id, err = cast.ToInt64E(value)
	}
	if err != nil {
		return 0, fmt.Errorf("invalid entry ID: %w", err)
	}
	// form_entry.id is a PostgreSQL serial (integer).
	if id < math.MinInt32 || id > math.MaxInt32 {
		return 0, errors.New("entry ID out of range")
	}
	return int(id), nil
}

func checkIsNull(fieldType string, data any) (bool, error) {
	switch fieldType {
	case `string`, `number`:
		return cast.ToString(data) == "", nil
	case `integer`:
		value, err := formInteger(data)
		return value == 0, err
	case `boolean`:
		return !cast.ToBool(data), nil
	}
	return true, nil
}
func BuildFunctionTools(formIdList []string, adminUserId int) ([]chat.Tool, error) {
	var functionTools []chat.Tool
	forms, err := msql.Model(`form`, define.Postgres).
		Where(`admin_user_id`, cast.ToString(adminUserId)).
		Where(`id`, `in`, strings.Join(formIdList, `,`)).
		Select()
	if err != nil {
		return nil, err
	}
	for _, form := range forms {
		formFields, err := msql.Model(`form_field`, define.Postgres).
			Where(`admin_user_id`, cast.ToString(adminUserId)).
			Where(`form_id`, cast.ToString(form[`id`])).
			Select()
		if err != nil {
			return nil, err
		}

		properties := make(map[string]interface{})
		required := make([]string, 0)
		for _, formField := range formFields {
			properties[formField[`name`]] = map[string]interface{}{
				`type`:        AmendFuncToolsPropertiesType(formField[`type`]),
				`description`: formField[`description`],
			}
			if cast.ToBool(formField[`required`]) {
				required = append(required, formField[`name`])
			}
		}
		parameters, err := json.Marshal(map[string]any{`type`: `object`, `properties`: properties, `required`: required})
		if err != nil {
			return nil, err
		}
		functionTool := chat.Tool{
			Type: `function`,
			Function: chat.FunctionDefinition{
				Name:        form[`name`],
				Description: form[`description`] + `(Do not assign default values to any field)`,
				Parameters:  parameters,
			},
		}
		functionTools = append(functionTools, functionTool)
	}
	return functionTools, nil
}

func SaveFormData(adminUserId, robotId int, functionToolCall chat.ToolCall) error {
	if robotKey, ok := IsWorkFlowFuncCall(cast.ToString(adminUserId), functionToolCall.Function.Name); ok && robotKey != `` {
		return nil
	}
	robot, err := msql.Model(`chat_ai_robot`, define.Postgres).
		Where(`id`, cast.ToString(robotId)).
		Where(`admin_user_id`, cast.ToString(adminUserId)).
		Find()
	if err != nil {
		return err
	}
	if len(robot) == 0 {
		return errors.New(`no robot data`)
	}
	forms, err := msql.Model(`form`, define.Postgres).
		Where(`admin_user_id`, cast.ToString(adminUserId)).
		Where(`id`, `in`, robot[`form_ids`]).
		Select()
	if err != nil {
		return err
	}
	for _, form := range forms {
		if functionToolCall.Function.Name == form[`name`] {
			entryValues := make(map[string]any)
			err := DecodeFormJSON(functionToolCall.Function.Arguments, &entryValues)
			if err != nil {
				return err
			}
			err = SaveFormEntry(adminUserId, cast.ToInt(form[`id`]), 0, entryValues)
			if err != nil {
				return err
			}
		}
	}
	return nil
}
