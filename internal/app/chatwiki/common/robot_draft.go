// Copyright © 2016- 2025 Wuhan Sesame Small Customer Service Network Technology Co., Ltd.

package common

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/spf13/cast"
	"github.com/zhimaAi/go_tools/logs"
	"github.com/zhimaAi/go_tools/msql"
	"github.com/zhimaAi/go_tools/tool"

	"chatwiki/internal/app/chatwiki/define"
	"chatwiki/internal/app/chatwiki/i18n"
)

// Profile edits are immediate, but historical snapshots can restore these fields.
var RobotProfileFields = []string{`robot_name`, `robot_intro`, `robot_avatar`}

// RobotNonDraftFields are never restored or published from a draft.
var RobotNonDraftFields = []string{
	`group_id`, `en_name`,
	`external_config_h5`, `external_config_pc`,
	`is_top`, `sort_num`, `update_time`,
}

// RobotReleaseFields are captured in a release; RobotNonDraftFields are comparison only.
const RobotReleaseFields = `robot_name robot_intro robot_avatar group_id library_ids work_flow_ids prompt_type prompt prompt_struct prompt_role_type
model_config_id use_model temperature max_token context_pair enable_thinking reasoning_effort question_multiple_switch
rerank_status rerank_model_config_id rerank_use_model top_k similarity search_type library_search_type rrf_weight
recall_group_info_switch recall_neighbor_switch recall_neighbor_before_num recall_neighbor_after_num recall_neighbor_top_k
meta_search_switch meta_search_type meta_search_condition_list
chat_type library_multimodal_direct_reply_switch library_qa_direct_reply_switch library_qa_direct_reply_score mixture_qa_direct_reply_switch mixture_qa_direct_reply_score
enable_question_optimize optimize_question_model_config_id optimize_question_use_model optimize_question_dialogue_background
optimize_question_enable_thinking optimize_question_reasoning_effort
enable_question_guide question_guide_num question_guide_mode question_guide_prompt question_guide_workflow_key
welcomes unknown_question_prompt tips_before_answer_switch tips_before_answer_content enable_common_question common_question_list
answer_source_switch think_switch feedback_switch feedback_tags sensitive_words_switch cache_config`

type RobotDraftData struct {
	Robot              msql.Params               `json:"robot"`
	LangConfigs        []RobotMultilingualConfig `json:"lang_configs"`
	ReplaceLangConfigs bool                      `json:"replace_lang_configs,omitempty"`
	Variables          []msql.Params             `json:"variables,omitempty"`
	ReplaceVariables   bool                      `json:"replace_variables,omitempty"`
}

func newRobotDraftData() *RobotDraftData {
	return &RobotDraftData{Robot: msql.Params{}, LangConfigs: []RobotMultilingualConfig{}}
}

// HasRobotDraftData reports whether a draft carries any robot, language or variable changes.
func HasRobotDraftData(draft *RobotDraftData) bool {
	return draft != nil && (len(draft.Robot) > 0 || len(draft.LangConfigs) > 0 || draft.ReplaceLangConfigs || len(draft.Variables) > 0 || draft.ReplaceVariables)
}

// EnsureDraftLangConfigs fills legacy multilingual rows when a restored draft replaced lang_configs with empty.
func EnsureDraftLangConfigs(draft *RobotDraftData, fallbackRobot msql.Params) {
	if draft == nil || !draft.ReplaceLangConfigs || len(draft.LangConfigs) > 0 {
		return
	}
	robot := make(msql.Params, len(fallbackRobot)+len(draft.Robot))
	maps.Copy(robot, fallbackRobot)
	maps.Copy(robot, draft.Robot)
	draft.LangConfigs = BuildRobotMultilingualConfigsFromRobot(robot)
}

// GetRobotDraft returns the draft payload and its update time, nil means no draft.
func GetRobotDraft(tx *sql.Tx, adminUserId, robotId int) (*RobotDraftData, int, error) {
	if robotId <= 0 || adminUserId <= 0 {
		return nil, 0, nil
	}
	rows, err := msql.RawValues(define.Postgres, `SELECT draft_data,update_time FROM chat_ai_robot_draft
		WHERE admin_user_id=$1 AND robot_id=$2`, tx, adminUserId, robotId)
	if err != nil || len(rows) == 0 {
		return nil, 0, err
	}
	data, err := DecodeRobotDraftData(rows[0][`draft_data`])
	return data, cast.ToInt(rows[0][`update_time`]), err
}

// DecodeRobotDraftData also accepts legacy drafts with non-string robot fields.
func DecodeRobotDraftData(raw string) (*RobotDraftData, error) {
	raw = strings.TrimSpace(raw)
	if len(raw) == 0 {
		return newRobotDraftData(), nil
	}
	var payload struct {
		Robot              map[string]any            `json:"robot"`
		LangConfigs        []RobotMultilingualConfig `json:"lang_configs"`
		ReplaceLangConfigs bool                      `json:"replace_lang_configs"`
		Variables          []map[string]any          `json:"variables"`
		ReplaceVariables   bool                      `json:"replace_variables"`
		Libraries          []map[string]any          `json:"libraries"`
		References         *struct {
			Workflows []map[string]any `json:"workflows"`
			Variables []map[string]any `json:"variables"`
		} `json:"references"`
	}
	if err := tool.JsonDecodeUseNumber(raw, &payload); err != nil {
		return nil, err
	}
	data := newRobotDraftData()
	for key, val := range payload.Robot {
		data.Robot[key] = cast.ToString(val)
	}
	data.LangConfigs = NormalizeRobotMultilingualConfigs(payload.LangConfigs)
	data.ReplaceLangConfigs = payload.ReplaceLangConfigs
	data.ReplaceVariables = payload.ReplaceVariables
	rawVars := payload.Variables
	if len(rawVars) == 0 && payload.References != nil && payload.References.Variables != nil {
		rawVars = payload.References.Variables
		data.ReplaceVariables = true
	}
	if data.ReplaceVariables {
		data.Variables = make([]msql.Params, 0, len(rawVars))
	}
	for _, item := range rawVars {
		row := make(msql.Params, len(item))
		for k, v := range item {
			row[k] = cast.ToString(v)
		}
		data.Variables = append(data.Variables, row)
	}
	if _, ok := data.Robot[`library_ids`]; !ok && (len(payload.Libraries) > 0 || payload.References != nil) {
		data.Robot[`library_ids`] = draftReferenceIDs(payload.Libraries)
	}
	if _, ok := data.Robot[`work_flow_ids`]; !ok && payload.References != nil {
		data.Robot[`work_flow_ids`] = draftReferenceIDs(payload.References.Workflows)
	}
	return data, nil
}

func draftReferenceIDs(items []map[string]any) string {
	ids := make([]string, 0, len(items))
	for _, item := range items {
		if id := cast.ToInt(item[`id`]); id > 0 {
			ids = append(ids, strconv.Itoa(id))
		}
	}
	return strings.Join(ids, `,`)
}

// WriteRobotDraft stores the only draft; the caller holds the tenant's robot row lock.
func WriteRobotDraft(tx *sql.Tx, adminUserId, robotId, updateTime int, data *RobotDraftData) error {
	payload, err := json.Marshal(data)
	if err != nil {
		return err
	}
	result, err := tx.Exec(`INSERT INTO chat_ai_robot_draft (admin_user_id,robot_id,draft_data,create_time,update_time)
		VALUES ($1,$2,$3,$4,$4) ON CONFLICT (robot_id) DO UPDATE
		SET draft_data=EXCLUDED.draft_data, update_time=EXCLUDED.update_time
		WHERE chat_ai_robot_draft.admin_user_id=EXCLUDED.admin_user_id`, adminUserId, robotId, string(payload), updateTime)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err == nil && count != 1 {
		err = fmt.Errorf("cannot write draft for robot %d", robotId)
	}
	return err
}

// mutateRobotDraft serializes regular draft edits with release, restore and rollback.
func mutateRobotDraft(adminUserId, robotId int, edit func(*sql.Tx, *RobotDraftData) error) error {
	tx, err := msql.Begin(define.Postgres)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var lockedId int
	if err = tx.QueryRow("SELECT id FROM chat_ai_robot WHERE admin_user_id=$1 AND id=$2 FOR UPDATE", adminUserId, robotId).Scan(&lockedId); err != nil {
		return err
	}
	if edit == nil {
		_, err = tx.Exec("DELETE FROM chat_ai_robot_draft WHERE admin_user_id=$1 AND robot_id=$2", adminUserId, robotId)
	} else {
		var draft *RobotDraftData
		draft, _, err = GetRobotDraft(tx, adminUserId, robotId)
		if err != nil {
			return err
		}
		if draft == nil {
			draft = newRobotDraftData()
		}
		if err = edit(tx, draft); err == nil {
			err = WriteRobotDraft(tx, adminUserId, robotId, tool.Time2Int(), draft)
		}
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}

// SaveRobotDraftRobotConfig updates only the robot configuration part of the draft.
func SaveRobotDraftRobotConfig(adminUserId, robotId int, robot msql.Params) error {
	return mutateRobotDraft(adminUserId, robotId, func(_ *sql.Tx, draft *RobotDraftData) error {
		for key, value := range robot {
			draft.Robot[key] = value
		}
		return nil
	})
}

// SaveRobotDraftLangConfigs merges multilingual configs into the draft by lang_key.
func SaveRobotDraftLangConfigs(adminUserId, robotId int, build func([]RobotMultilingualConfig) ([]RobotMultilingualConfig, error)) error {
	return mutateRobotDraft(adminUserId, robotId, func(tx *sql.Tx, draft *RobotDraftData) error {
		if len(draft.LangConfigs) == 0 && !draft.ReplaceLangConfigs {
			published, err := msql.RawValues(define.Postgres, `SELECT * FROM chat_ai_robot_multilingual_config
				WHERE admin_user_id=$1 AND robot_id=$2 ORDER BY id`, tx, adminUserId, robotId)
			if err != nil {
				return err
			}
			for _, one := range published {
				draft.LangConfigs = append(draft.LangConfigs, RobotMultilingualConfigFromParams(one))
			}
		}
		configs, err := build(draft.LangConfigs)
		if err != nil {
			return err
		}
		for _, config := range NormalizeRobotMultilingualConfigs(configs) {
			replaced := false
			for i, existing := range draft.LangConfigs {
				if existing.LangKey == config.LangKey {
					draft.LangConfigs[i] = config
					replaced = true
					break
				}
			}
			if !replaced {
				draft.LangConfigs = append(draft.LangConfigs, config)
			}
		}
		return nil
	})
}

// InheritVariables freezes live variables under the robot lock unless explicitly replaced (including an empty list).
func (draft *RobotDraftData) InheritVariables(tx *sql.Tx, adminUserId, robotId int, robotKey string) error {
	if draft.ReplaceVariables {
		return nil
	}
	live, err := msql.RawValues(define.Postgres, `SELECT * FROM chat_ai_variables
  WHERE admin_user_id=$1 AND robot_id=$2 AND robot_key=$3 ORDER BY id ASC`, tx, adminUserId, robotId, robotKey)
	if err != nil {
		return err
	}
	draft.Variables = NormalizeDraftChatVariables(adminUserId, robotId, robotKey, live)
	draft.ReplaceVariables = true
	return nil
}

func SaveRobotDraftVariables(adminUserId, robotId int, robotKey string, edit func([]msql.Params) ([]msql.Params, error)) error {
	return mutateRobotDraft(adminUserId, robotId, func(tx *sql.Tx, draft *RobotDraftData) error {
		if err := draft.InheritVariables(tx, adminUserId, robotId, robotKey); err != nil {
			return err
		}
		next, err := edit(draft.Variables)
		if err != nil {
			return err
		}
		draft.Variables = NormalizeDraftChatVariables(adminUserId, robotId, robotKey, next)
		return nil
	})
}

// SyncRobotDraftField updates an existing draft in-place when update returns true, without creating a new draft.
func SyncRobotDraftField(adminUserId, robotId int, update func(*RobotDraftData) bool) error {
	tx, err := msql.Begin(define.Postgres)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var lockedId int
	if err = tx.QueryRow("SELECT id FROM chat_ai_robot WHERE admin_user_id=$1 AND id=$2 FOR UPDATE", adminUserId, robotId).Scan(&lockedId); err != nil {
		return err
	}
	draft, _, err := GetRobotDraft(tx, adminUserId, robotId)
	if err != nil || draft == nil {
		return err
	}
	if !update(draft) {
		return nil
	}
	if err = WriteRobotDraft(tx, adminUserId, robotId, tool.Time2Int(), draft); err != nil {
		return err
	}
	return tx.Commit()
}

func RobotMultilingualConfigFromParams(one msql.Params) RobotMultilingualConfig {
	return RobotMultilingualConfig{
		LangKey:                 one[`lang_key`],
		Welcomes:                one[`welcomes`],
		UnknownQuestionPrompt:   one[`unknown_question_prompt`],
		TipsBeforeAnswerSwitch:  cast.ToBool(one[`tips_before_answer_switch`]),
		TipsBeforeAnswerContent: one[`tips_before_answer_content`],
		EnableCommonQuestion:    cast.ToBool(one[`enable_common_question`]),
		CommonQuestionList:      one[`common_question_list`],
	}
}

func UndoRobotDraft(adminUserId, robotId int) error {
	return mutateRobotDraft(adminUserId, robotId, nil)
}

// DraftLibraryIDs keeps the robot's dedicated libraries even for snapshots predating them.
func DraftLibraryIDs(raw string, robot msql.Params) string {
	ids := strings.Split(strings.Trim(raw, ","), ",")
	for _, key := range []string{"default_library_id", "normal_library_id"} {
		if id := robot[key]; cast.ToInt64(id) > 0 && !tool.InArrayString(id, ids) {
			ids = append(ids, id)
		}
	}
	return strings.TrimPrefix(strings.Join(ids, ","), ",")
}

// RobotInfoWithDraft returns robot info with draft fields for admin responses.
func RobotInfoWithDraft(info msql.Params) map[string]any {
	result := make(map[string]any, len(info)+4)
	for key, val := range info {
		result[key] = val
	}
	if _, ok := result[`published_time`]; !ok {
		result[`published_time`] = `0`
	}
	result[`has_draft`] = false
	result[`draft_update_time`] = 0
	result[`draft_data`] = nil
	draft, updateTime, err := GetRobotDraft(nil, cast.ToInt(info[`admin_user_id`]), cast.ToInt(info[`id`]))
	if err != nil || !HasRobotDraftData(draft) {
		return result
	}
	// Repair the response for existing drafts without updating their timestamps.
	if raw, ok := draft.Robot["library_ids"]; ok {
		draft.Robot["library_ids"] = DraftLibraryIDs(raw, info)
	}
	EnsureDraftLangConfigs(draft, info)
	result[`has_draft`] = true
	result[`draft_update_time`] = updateTime
	result[`draft_data`] = draft
	return result
}

// RobotConfigRights returns the actor's effective rights on a tenant's robot.
func RobotConfigRights(adminUserId, userId, robotId int, lang string) int {
	if userId <= 0 || adminUserId <= 0 {
		return 0
	}
	if userId == adminUserId {
		return define.PermissionManageRights
	}
	rights := 0
	_, permissions := GetAllPermissionManage(adminUserId, strconv.Itoa(userId), define.IdentityTypeUser, define.ObjectTypeRobot, lang)
	for _, item := range permissions {
		id := cast.ToInt(item[`object_id`])
		if cast.ToInt(item[`object_type`]) == define.ObjectTypeRobot && (id == robotId || id == define.ObjectTypeAll) {
			rights = max(rights, cast.ToInt(item[`operate_rights`]))
		}
	}
	return rights
}

// RobotPreviewSelection is shared by the chat pipeline and its permission preflight.
func RobotPreviewSelection(c *gin.Context) (version string, draft bool) {
	return c.PostForm(`preview_version_id`), cast.ToBool(c.PostForm(`is_draft`)) || cast.ToBool(c.Query(`is_draft`))
}

// ApplyRobotPreviewForChat applies the authorized preview in place and returns its variable definitions.
func ApplyRobotPreviewForChat(c *gin.Context, robot msql.Params, version string, isDraft bool) ([]msql.Params, error) {
	lang := GetLang(c)
	token := c.GetHeader(`token`)
	if token == "" {
		token = c.Query(`token`)
	}
	if token == "" {
		token = c.PostForm(`token`)
	}
	data, err := ParseToken(token)
	if err != nil {
		return nil, errors.New(i18n.Show(lang, `auth_no_permission`))
	}
	userId := cast.ToInt(data[`user_id`])
	adminUserId := cast.ToInt(data[`parent_id`])
	if adminUserId <= 0 {
		adminUserId = userId
	}
	robotId := cast.ToInt(robot[`id`])
	if userId <= 0 || adminUserId != cast.ToInt(robot[`admin_user_id`]) {
		return nil, errors.New(i18n.Show(lang, `auth_no_permission`))
	}
	rights := RobotConfigRights(adminUserId, userId, robotId, lang)
	if rights < define.PermissionQueryRights {
		return nil, errors.New(i18n.Show(lang, `auth_no_permission`))
	}
	var draft *RobotDraftData
	if version == "" {
		draft, _, err = GetRobotDraft(nil, adminUserId, robotId)
	} else {
		versionId, parseErr := strconv.ParseInt(version, 10, 64)
		if parseErr != nil || versionId <= 0 || isDraft {
			return nil, errors.New(i18n.Show(lang, `param_invalid`, `preview_version_id`))
		}
		var rows []msql.Params
		rows, err = msql.RawValues(define.Postgres, `SELECT snapshot FROM chat_ai_robot_release
			WHERE admin_user_id=$1 AND robot_id=$2 AND id=$3`, nil, adminUserId, robotId, versionId)
		if err == nil {
			if len(rows) == 0 {
				return nil, errors.New(i18n.Show(lang, `no_data`))
			}
			draft, err = DecodeRobotDraftData(rows[0][`snapshot`])
			if err == nil {
				draft.ReplaceLangConfigs = true
			}
		}
	}
	if err != nil {
		logs.Error("robot preview: %v", err)
		return nil, errors.New(i18n.Show(lang, `sys_err`))
	}
	if draft != nil {
		for _, key := range strings.Fields(RobotReleaseFields) {
			if val, ok := draft.Robot[key]; ok && !tool.InArrayString(key, RobotNonDraftFields) {
				robot[key] = val
			}
		}
		EnsureDraftLangConfigs(draft, robot)
		if len(draft.LangConfigs) > 0 || draft.ReplaceLangConfigs {
			// ApplyRobotMultilingualConfig expects string-valued rows, including booleans.
			rows := make([]msql.Params, 0, len(draft.LangConfigs))
			for _, config := range draft.LangConfigs {
				rows = append(rows, msql.Params{
					`lang_key`: config.LangKey, `welcomes`: config.Welcomes,
					`unknown_question_prompt`: config.UnknownQuestionPrompt, `common_question_list`: config.CommonQuestionList,
					`tips_before_answer_content`: config.TipsBeforeAnswerContent,
					`tips_before_answer_switch`:  cast.ToString(config.TipsBeforeAnswerSwitch),
					`enable_common_question`:     cast.ToString(config.EnableCommonQuestion),
				})
			}
			robot[`multi_lang_configs`] = tool.JsonEncodeNoError(rows)
		}
	}
	patch, err := RobotPreviewEdits(c, robot)
	if err != nil {
		return nil, err
	}
	if len(patch) > 0 && rights < define.PermissionEditRights {
		return nil, errors.New(i18n.Show(lang, `auth_no_permission`))
	}
	for key, val := range patch {
		robot[key] = val
	}
	if draft != nil && draft.ReplaceVariables {
		return NormalizeDraftChatVariables(adminUserId, robotId, robot[`robot_key`], draft.Variables), nil
	}
	return nil, nil
}

// RobotPreviewEdits validates just the model and persona controls offered in chat.
// The base must be the selected version (plus live form associations), never request data.
func RobotPreviewEdits(c *gin.Context, base msql.Params) (msql.Params, error) {
	lang := GetLang(c)
	adminUserId := cast.ToInt(base[`admin_user_id`])
	patch := msql.Params{}
	model, changeModel := c.GetPostForm(`preview_model_config_id`)
	useModel, changeUseModel := c.GetPostForm(`preview_use_model`)
	if changeModel || changeUseModel {
		modelId, err := strconv.Atoi(model)
		useModel = strings.TrimSpace(useModel)
		if err != nil || modelId <= 0 || !CheckModelIsValid(adminUserId, modelId, useModel, Llm) {
			return nil, errors.New(i18n.Show(lang, `param_invalid`, `use_model`))
		}
		if base[`form_ids`] != "" {
			if err := CheckSupportFuncCall(lang, adminUserId, modelId, useModel); err != nil {
				return nil, err
			}
		}
		patch[`model_config_id`], patch[`use_model`] = strconv.Itoa(modelId), useModel
	}
	prompt, changePrompt := c.GetPostForm(`preview_prompt`)
	promptType, changeType := c.GetPostForm(`preview_prompt_type`)
	promptStruct, changeStruct := c.GetPostForm(`preview_prompt_struct`)
	if changePrompt || changeType || changeStruct {
		if !changeType {
			promptType = base[`prompt_type`]
		}
		typeId, err := strconv.Atoi(promptType)
		if err != nil {
			return nil, errors.New(i18n.Show(lang, `param_invalid`, `prompt_type`))
		}
		if !changeStruct {
			promptStruct = base[`prompt_struct`]
		}
		promptStruct, err = CheckPromptConfig(lang, typeId, strings.TrimSpace(promptStruct))
		if err != nil {
			return nil, err
		}
		if changePrompt {
			prompt = strings.TrimSpace(prompt)
			ok, err := ValidateAdminMiniCards(adminUserId, ExtractMiniCardIDsFromShortPrompt(prompt))
			if err != nil {
				logs.Error("robot preview mini cards: %v", err)
				return nil, errors.New(i18n.Show(lang, `sys_err`))
			}
			if !ok {
				return nil, errors.New(i18n.Show(lang, `param_invalid`, `mini_card`))
			}
			patch[`prompt`] = prompt
		}
		patch[`prompt_type`], patch[`prompt_struct`] = strconv.Itoa(typeId), promptStruct
	}
	return patch, nil
}
