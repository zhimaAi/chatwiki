// Copyright © 2016 - 2025 Wuhan Sesame Small Customer Service Network Technology Co., Ltd.

package manage

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"chatwiki/internal/app/chatwiki/common"
	"chatwiki/internal/app/chatwiki/define"
	"chatwiki/internal/pkg/lib_define"
	"chatwiki/internal/pkg/lib_redis"
	"chatwiki/internal/pkg/lib_web"

	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
	"github.com/spf13/cast"
	"github.com/zhimaAi/go_tools/logs"
	"github.com/zhimaAi/go_tools/msql"
	"github.com/zhimaAi/go_tools/tool"
)

const robotReleaseMeta = "id AS version_id, version, version_desc, publisher_id, publisher_name, client_ip, user_agent, create_time"
const robotReleasePageSize = 50

var (
	errRobotReleaseMissing     = errors.New("robot release data not found")
	errRobotReleaseVersion     = errors.New("invalid or duplicate robot version")
	errRobotReleaseCard        = errors.New("robot prompt refers to an unavailable mini card")
	errRobotReleaseDraftExists = errors.New("robot draft already exists")
	errRobotReleaseModel       = errors.New("robot release model unavailable")
)

type robotReleaseSnapshot struct {
	Robot       msql.Params                      `json:"robot"`
	LangConfigs []common.RobotMultilingualConfig `json:"lang_configs"`
	Libraries   []msql.Params                    `json:"libraries"`
	GroupName   string                           `json:"group_name"`
	References  *robotReleaseReferences          `json:"references,omitempty"`
}

// References are recorded for comparison only; restoring a draft must not change live associations.
type robotReleaseReferences struct {
	Workflows         []msql.Params `json:"workflows"`
	Forms             []msql.Params `json:"forms"`
	Variables         []msql.Params `json:"variables"`
	ModelConfigs      []msql.Params `json:"model_configs"`
	MetaSchemas       []msql.Params `json:"meta_schemas,omitempty"`
	GuideWorkflowName string        `json:"guide_workflow_name"`
}

func robotReleaseError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, errRobotReleaseMissing):
		common.FmtError(c, "no_data")
	case errors.Is(err, errRobotReleaseVersion):
		common.FmtError(c, "robot_release_invalid_version")
	case errors.Is(err, errRobotReleaseDraftExists):
		common.FmtError(c, "robot_release_draft_exists")
	case errors.Is(err, errRobotReleaseModel):
		common.FmtError(c, "param_invalid", "use_model")
	case errors.Is(err, errRobotReleaseCard):
		common.FmtError(c, "param_invalid", "mini_card")
	default:
		logs.Error("robot release: %v", err)
		common.FmtError(c, "sys_err")
	}
}

func robotReleaseAccess(c *gin.Context, write bool) (adminID, robotID, rights int, ok bool) {
	adminID = GetAdminUserId(c)
	if adminID == 0 {
		return
	}
	raw := c.Query("id")
	if c.Request.Method == http.MethodPost {
		raw = c.PostForm("id")
	}
	robotID, err := strconv.Atoi(raw)
	if err != nil || robotID <= 0 {
		common.FmtError(c, "param_invalid", "id")
		return
	}
	robot, err := msql.Model("chat_ai_robot", define.Postgres).Field("id,application_type").
		Where("admin_user_id", strconv.Itoa(adminID)).Where("id", strconv.Itoa(robotID)).Find()
	if err != nil {
		robotReleaseError(c, err)
		return
	}
	applicationType := cast.ToInt(robot["application_type"])
	if len(robot) == 0 || (applicationType != define.ApplicationTypeChat && applicationType != define.ApplicationTypeClaw && applicationType != define.ApplicationTypeFlow) {
		robotReleaseError(c, errRobotReleaseMissing)
		return
	}
	rights = common.RobotConfigRights(adminID, getLoginUserId(c), robotID, common.GetLang(c))
	required := define.PermissionQueryRights
	if write {
		required = define.PermissionEditRights
	}
	ok = rights >= required
	if !ok {
		common.FmtError(c, "auth_no_permission")
	}
	return
}

func robotReleaseVersionID(c *gin.Context, raw string) (int64, bool) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		common.FmtError(c, "param_invalid", "version_id")
		return 0, false
	}
	return id, true
}

func listRobotReleaseRows(tx *sql.Tx, adminID, robotID int, beforeID int64, limit int) ([]msql.Params, error) {
	return msql.RawValues(define.Postgres, "SELECT "+robotReleaseMeta+` FROM chat_ai_robot_release
		WHERE admin_user_id=$1 AND robot_id=$2 AND ($3::bigint=0 OR id<$3) ORDER BY id DESC LIMIT $4`, tx, adminID, robotID, beforeID, limit)
}

func RobotReleases(c *gin.Context) {
	adminID, robotID, rights, ok := robotReleaseAccess(c, false)
	if !ok {
		return
	}
	var beforeID int64
	if raw := c.Query("before_id"); raw != "" {
		beforeID, ok = robotReleaseVersionID(c, raw)
		if !ok {
			return
		}
	}
	tx, err := robotReleaseDB(c, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		robotReleaseError(c, err)
		return
	}
	defer tx.Rollback()
	rows, err := listRobotReleaseRows(tx, adminID, robotID, beforeID, robotReleasePageSize+1)
	if err != nil {
		robotReleaseError(c, err)
		return
	}
	nextVersion, nextBeforeID := "", ""
	if beforeID == 0 {
		// Publication order need not match the numeric version order.
		var highest string
		if len(rows) > 0 {
			err = tx.QueryRow(`SELECT version FROM chat_ai_robot_release WHERE admin_user_id=$1 AND robot_id=$2
				ORDER BY string_to_array(version, '.')::int[] DESC LIMIT 1`, adminID, robotID).Scan(&highest)
			if err != nil {
				robotReleaseError(c, err)
				return
			}
		}
		nextVersion = common.NextWorkFlowVersion(highest)
		if !common.ValidateWorkFlowVersion(nextVersion) {
			nextVersion = ""
		}
	}
	if len(rows) > robotReleasePageSize {
		rows = rows[:robotReleasePageSize]
		nextBeforeID = rows[len(rows)-1]["version_id"]
	}
	online, err := readOnlineRelease(tx, adminID, robotID)
	if err != nil {
		robotReleaseError(c, err)
		return
	}
	c.String(http.StatusOK, lib_web.FmtJson(gin.H{
		"online_version_id": online["version_id"], "online_version": online["version"],
		"versions": rows, "next_version": nextVersion, "next_before_id": nextBeforeID, "can_edit": rights >= define.PermissionEditRights,
	}, nil))
}

func readOnlineRelease(tx *sql.Tx, adminID, robotID int) (msql.Params, error) {
	rows, err := msql.RawValues(define.Postgres, `SELECT release.id AS version_id, release.version
		FROM chat_ai_robot robot LEFT JOIN chat_ai_robot_release release
		ON release.admin_user_id=robot.admin_user_id AND release.robot_id=robot.id AND release.id=robot.online_release_id
		WHERE robot.admin_user_id=$1 AND robot.id=$2`, tx, adminID, robotID)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, errRobotReleaseMissing
	}
	return rows[0], nil
}

func robotReleaseDB(c *gin.Context, options *sql.TxOptions) (*sql.Tx, error) {
	db, err := msql.GetDB(define.Postgres)
	if err != nil {
		return nil, err
	}
	return db.BeginTx(c.Request.Context(), options)
}

func readRobotReleaseSource(tx *sql.Tx, adminID, robotID int, lock bool) (msql.Params, error) {
	query := "SELECT * FROM chat_ai_robot WHERE admin_user_id=$1 AND id=$2"
	if lock {
		query += " FOR UPDATE"
	}
	rows, err := msql.RawValues(define.Postgres, query, tx, adminID, robotID)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, errRobotReleaseMissing
	}
	return rows[0], nil
}

func readRobotReleaseLangs(tx *sql.Tx, adminID, robotID int) ([]msql.Params, error) {
	return msql.RawValues(define.Postgres, `SELECT lang_key, welcomes, unknown_question_prompt, tips_before_answer_switch,
		tips_before_answer_content, enable_common_question, common_question_list FROM chat_ai_robot_multilingual_config
		WHERE admin_user_id=$1 AND robot_id=$2 ORDER BY lang_key`, tx, adminID, robotID)
}

func parseReferenceIDs(raw string) []int64 {
	ids := make([]int64, 0)
	seen := make(map[int64]bool)
	for _, value := range strings.Split(raw, ",") {
		if id := cast.ToInt64(strings.TrimSpace(value)); id > 0 && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	return ids
}

func releaseMetaSchemas(tx *sql.Tx, adminID int, libIDs []int64) ([]msql.Params, error) {
	if len(libIDs) == 0 {
		return nil, nil
	}
	return msql.RawValues(define.Postgres, `SELECT DISTINCT ON (key) key, name FROM library_meta_schema
  WHERE admin_user_id=$1 AND library_id=ANY($2) ORDER BY key, id ASC`, tx, adminID, pq.Array(libIDs))
}

func resolveModelConfigName(lang string, row msql.Params) string {
	if name := strings.TrimSpace(row["config_name"]); name != "" {
		return name
	}
	if name := strings.TrimSpace(row["show_model_name"]); name != "" {
		return name
	}
	if defineName := strings.TrimSpace(row["model_define"]); defineName != "" {
		if info, ok := common.GetModelConfigByDefine(lang, defineName); ok && strings.TrimSpace(info.ModelName) != "" {
			return info.ModelName
		}
		return defineName
	}
	return ""
}

// enrichReleaseReferences backfills display metadata for read-only comparison responses
// on snapshots written before model_name/meta_schemas were captured.
func enrichReleaseReferences(tx *sql.Tx, adminID int, lang string, snapshot *robotReleaseSnapshot) error {
	if snapshot.References == nil {
		return nil
	}
	refs := snapshot.References
	missingIDs := make([]int64, 0)
	for _, item := range refs.ModelConfigs {
		if strings.TrimSpace(item["config_name"]) == "" &&
			strings.TrimSpace(item["show_model_name"]) == "" &&
			strings.TrimSpace(item["model_define"]) == "" {
			if id := cast.ToInt64(item["id"]); id > 0 {
				missingIDs = append(missingIDs, id)
			}
		}
	}
	if len(missingIDs) > 0 {
		rows, err := msql.RawValues(define.Postgres, `SELECT id, config_name, show_model_name, model_define FROM chat_ai_model_config
			WHERE admin_user_id=$1 AND id=ANY($2)`, tx, adminID, pq.Array(missingIDs))
		if err != nil {
			return err
		}
		byID := make(map[string]msql.Params, len(rows))
		for _, row := range rows {
			byID[row["id"]] = row
		}
		for _, item := range refs.ModelConfigs {
			if row, ok := byID[item["id"]]; ok {
				maps.Copy(item, row)
			}
		}
	}
	for _, item := range refs.ModelConfigs {
		defineOnly := strings.TrimSpace(item["config_name"]) == "" && strings.TrimSpace(item["show_model_name"]) == "" && strings.TrimSpace(item["model_define"]) != ""
		if defineOnly || strings.TrimSpace(item["model_name"]) == "" {
			item["model_name"] = resolveModelConfigName(lang, item)
		}
	}
	if len(refs.MetaSchemas) == 0 {
		var err error
		refs.MetaSchemas, err = releaseMetaSchemas(tx, adminID, parseReferenceIDs(snapshot.Robot["library_ids"]))
		return err
	}
	return nil
}

func makeRobotReleaseSnapshot(tx *sql.Tx, adminID int, lang string, robot msql.Params, langs []msql.Params) (robotReleaseSnapshot, error) {
	snapshot := robotReleaseSnapshot{Robot: msql.Params{}, LangConfigs: make([]common.RobotMultilingualConfig, 0, len(langs))}
	for _, key := range strings.Fields(common.RobotReleaseFields) {
		snapshot.Robot[key] = robot[key]
	}
	for _, langCfg := range langs {
		snapshot.LangConfigs = append(snapshot.LangConfigs, common.RobotMultilingualConfigFromParams(langCfg))
	}
	var err error
	libIDs := parseReferenceIDs(robot["library_ids"])
	snapshot.Libraries, err = msql.RawValues(define.Postgres, `SELECT id, library_name FROM chat_ai_library
		WHERE admin_user_id=$1 AND id=ANY($2) ORDER BY id`, tx, adminID, pq.Array(libIDs))
	if err != nil {
		return snapshot, err
	}
	if groupID := cast.ToInt(robot["group_id"]); groupID > 0 {
		groups, err := msql.RawValues(define.Postgres, "SELECT group_name FROM chat_ai_robot_group WHERE admin_user_id=$1 AND id=$2", tx, adminID, groupID)
		if err != nil {
			return snapshot, err
		}
		if len(groups) > 0 {
			snapshot.GroupName = groups[0]["group_name"]
		}
	}
	refs := &robotReleaseReferences{}
	refs.Workflows, err = msql.RawValues(define.Postgres, `SELECT id, robot_name, robot_intro FROM chat_ai_robot
		WHERE admin_user_id=$1 AND application_type=1 AND id=ANY($2) ORDER BY id`, tx, adminID, pq.Array(parseReferenceIDs(robot["work_flow_ids"])))
	if err != nil {
		return snapshot, err
	}
	refs.Forms, err = msql.RawValues(define.Postgres, `SELECT id, name, description FROM form
		WHERE admin_user_id=$1 AND delete_time=0 AND id=ANY($2) ORDER BY id`, tx, adminID, pq.Array(parseReferenceIDs(robot["form_ids"])))
	if err != nil {
		return snapshot, err
	}
	refs.Variables, err = msql.RawValues(define.Postgres, `SELECT variable_key, variable_name, variable_type,
		max_input_length, default_value, must_input, options FROM chat_ai_variables
		WHERE admin_user_id=$1 AND robot_id=$2 AND robot_key=$3 ORDER BY id`, tx, adminID, robot["id"], robot["robot_key"])
	if err != nil {
		return snapshot, err
	}
	refs.ModelConfigs, err = msql.RawValues(define.Postgres, `SELECT id, config_name, show_model_name, model_define FROM chat_ai_model_config
		WHERE admin_user_id=$1 AND id=ANY($2) ORDER BY id`, tx, adminID, pq.Array(parseReferenceIDs(strings.Join([]string{
		robot["model_config_id"], robot["rerank_model_config_id"], robot["optimize_question_model_config_id"],
	}, ","))))
	if err != nil {
		return snapshot, err
	}
	for _, row := range refs.ModelConfigs {
		row["model_name"] = resolveModelConfigName(lang, row)
	}
	refs.MetaSchemas, err = releaseMetaSchemas(tx, adminID, libIDs)
	if err != nil {
		return snapshot, err
	}
	if robot["question_guide_workflow_key"] != "" {
		workflows, err := msql.RawValues(define.Postgres, `SELECT robot_name FROM chat_ai_robot
			WHERE admin_user_id=$1 AND application_type=1 AND robot_key=$2`, tx, adminID, robot["question_guide_workflow_key"])
		if err != nil {
			return snapshot, err
		}
		if len(workflows) > 0 {
			refs.GuideWorkflowName = workflows[0]["robot_name"]
		}
	}
	snapshot.References = refs
	return snapshot, nil
}

func readRobotRelease(tx *sql.Tx, adminID, robotID int, versionID int64) (msql.Params, robotReleaseSnapshot, error) {
	var snapshot robotReleaseSnapshot
	rows, err := msql.RawValues(define.Postgres, "SELECT "+robotReleaseMeta+`,snapshot FROM chat_ai_robot_release
		WHERE admin_user_id=$1 AND robot_id=$2 AND id=$3`, tx, adminID, robotID, versionID)
	if err != nil {
		return nil, snapshot, err
	}
	if len(rows) == 0 {
		return nil, snapshot, errRobotReleaseMissing
	}
	row := rows[0]
	err = json.Unmarshal([]byte(row["snapshot"]), &snapshot)
	delete(row, "snapshot")
	return row, snapshot, err
}

func RobotReleaseDetail(c *gin.Context) {
	adminID, robotID, rights, ok := robotReleaseAccess(c, false)
	if !ok {
		return
	}
	versionID, ok := robotReleaseVersionID(c, c.Query("version_id"))
	if !ok {
		return
	}
	tx, err := robotReleaseDB(c, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		robotReleaseError(c, err)
		return
	}
	defer tx.Rollback()
	lang := common.GetLang(c)
	row, historical, err := readRobotRelease(tx, adminID, robotID, versionID)
	if err != nil {
		robotReleaseError(c, err)
		return
	}
	if err = enrichReleaseReferences(tx, adminID, lang, &historical); err != nil {
		robotReleaseError(c, err)
		return
	}
	robot, err := readRobotReleaseSource(tx, adminID, robotID, false)
	if err != nil {
		robotReleaseError(c, err)
		return
	}
	langs, err := readRobotReleaseLangs(tx, adminID, robotID)
	if err != nil {
		robotReleaseError(c, err)
		return
	}
	online, err := makeRobotReleaseSnapshot(tx, adminID, lang, robot, langs)
	if err != nil {
		robotReleaseError(c, err)
		return
	}
	current, err := readOnlineRelease(tx, adminID, robotID)
	if err != nil {
		robotReleaseError(c, err)
		return
	}
	c.String(http.StatusOK, lib_web.FmtJson(gin.H{
		"online": online, "online_version": current["version"], "online_version_id": current["version_id"], "historical": historical, "version": row,
		"robot_key": robot["robot_key"], "application_type": robot["application_type"], "can_edit": rights >= define.PermissionEditRights,
	}, nil))
}

func RestoreRobotRelease(c *gin.Context) {
	adminID, robotID, _, ok := robotReleaseAccess(c, true)
	if !ok {
		return
	}
	versionID, ok := robotReleaseVersionID(c, c.PostForm("version_id"))
	if !ok {
		return
	}
	tx, err := robotReleaseDB(c, nil)
	if err != nil {
		robotReleaseError(c, err)
		return
	}
	defer tx.Rollback()
	if err = restoreRobotRelease(tx, adminID, robotID, versionID); err == nil {
		err = tx.Commit()
	}
	if err != nil {
		robotReleaseError(c, err)
		return
	}
	c.String(http.StatusOK, lib_web.FmtJson(nil, nil))
}

func joinParamIDs(rows []msql.Params) string {
	ids := make([]string, 0, len(rows))
	seen := make(map[int]bool, len(rows))
	for _, item := range rows {
		if id := cast.ToInt(item["id"]); id > 0 && !seen[id] {
			seen[id] = true
			ids = append(ids, strconv.Itoa(id))
		}
	}
	return strings.Join(ids, ",")
}

// The database filters ownership; retain the snapshot's order rather than the query order.
func validReferenceIDs(ids []int64, rows []msql.Params) string {
	valid := make(map[string]bool, len(rows))
	for _, row := range rows {
		valid[row["id"]] = true
	}
	result := make([]string, 0, len(rows))
	for _, id := range ids {
		if key := strconv.FormatInt(id, 10); valid[key] {
			result = append(result, key)
		}
	}
	return strings.Join(result, ",")
}

func filterDraftReferences(tx *sql.Tx, adminID int, robot, fields msql.Params) error {
	if raw, ok := fields["library_ids"]; ok {
		ids := parseReferenceIDs(common.DraftLibraryIDs(raw, robot))
		fields["library_ids"] = ""
		if len(ids) > 0 {
			rows, err := msql.RawValues(define.Postgres, `SELECT id FROM chat_ai_library
    WHERE admin_user_id=$1 AND id=ANY($2)`, tx, adminID, pq.Array(ids))
			if err != nil {
				return err
			}
			fields["library_ids"] = validReferenceIDs(ids, rows)
		}
	}
	if raw, ok := fields["work_flow_ids"]; ok {
		ids := parseReferenceIDs(raw)
		fields["work_flow_ids"] = ""
		if len(ids) > 0 {
			rows, err := msql.RawValues(define.Postgres, `SELECT id FROM chat_ai_robot
    WHERE admin_user_id=$1 AND application_type=$2 AND id=ANY($3)`, tx, adminID, define.ApplicationTypeFlow, pq.Array(ids))
			if err != nil {
				return err
			}
			fields["work_flow_ids"] = validReferenceIDs(ids, rows)
		}
	}
	return nil
}

func restoreRobotRelease(tx *sql.Tx, adminID, robotID int, versionID int64) error {
	robot, err := readRobotReleaseSource(tx, adminID, robotID, true)
	if err != nil {
		return err
	}
	_, snapshot, err := readRobotRelease(tx, adminID, robotID, versionID)
	if err != nil {
		return err
	}
	draft := snapshot.restoredDraft()
	if err := filterDraftReferences(tx, adminID, robot, draft.Robot); err != nil {
		return err
	}
	if draft.ReplaceVariables {
		draft.Variables = common.NormalizeDraftChatVariables(adminID, robotID, robot["robot_key"], draft.Variables)
	}
	return common.WriteRobotDraft(tx, adminID, robotID, tool.Time2Int(), draft)
}

// A full restore clears workflows missing from legacy snapshots; a preview patch does not.
func (snapshot robotReleaseSnapshot) restoredDraft() *common.RobotDraftData {
	draft := snapshot.draft()
	if _, ok := draft.Robot["work_flow_ids"]; !ok {
		draft.Robot["work_flow_ids"] = ""
	}
	return draft
}

func (snapshot robotReleaseSnapshot) draft() *common.RobotDraftData {
	robot := make(msql.Params, len(snapshot.Robot)+2)
	maps.Copy(robot, snapshot.Robot)
	for _, key := range common.RobotNonDraftFields {
		delete(robot, key)
	}
	if _, ok := robot["library_ids"]; !ok {
		robot["library_ids"] = joinParamIDs(snapshot.Libraries)
	}
	if _, ok := robot["work_flow_ids"]; !ok && snapshot.References != nil {
		robot["work_flow_ids"] = joinParamIDs(snapshot.References.Workflows)
	}
	draft := &common.RobotDraftData{Robot: robot, LangConfigs: slices.Clone(snapshot.LangConfigs), ReplaceLangConfigs: true}
	common.EnsureDraftLangConfigs(draft, nil)
	if snapshot.References != nil {
		draft.ReplaceVariables = true
		draft.Variables = common.NormalizeDraftChatVariables(0, 0, "", snapshot.References.Variables)
	}
	return draft
}

func inheritReleaseFields(draft *common.RobotDraftData, robot msql.Params) {
	for _, key := range strings.Fields(common.RobotReleaseFields) {
		if _, exists := draft.Robot[key]; !exists && !tool.InArrayString(key, common.RobotNonDraftFields) {
			draft.Robot[key] = robot[key]
		}
	}
}

// SaveRobotPreviewDraft applies the chat editor's narrow patch to a server-owned baseline.
func SaveRobotPreviewDraft(c *gin.Context) {
	adminID, robotID, _, ok := robotReleaseAccess(c, true)
	if !ok {
		return
	}
	var versionID int64
	if raw := c.PostForm("version_id"); raw != "" {
		versionID, ok = robotReleaseVersionID(c, raw)
		if !ok {
			return
		}
	}
	tx, err := robotReleaseDB(c, nil)
	if err != nil {
		robotReleaseError(c, err)
		return
	}
	defer tx.Rollback()
	robot, err := readRobotReleaseSource(tx, adminID, robotID, true)
	if err != nil {
		robotReleaseError(c, err)
		return
	}
	draft, _, err := common.GetRobotDraft(tx, adminID, robotID)
	if err != nil {
		robotReleaseError(c, err)
		return
	}
	if versionID > 0 {
		if common.HasRobotDraftData(draft) && c.PostForm("replace_draft") != "1" {
			robotReleaseError(c, errRobotReleaseDraftExists)
			return
		}
		_, snapshot, err := readRobotRelease(tx, adminID, robotID, versionID)
		if err != nil {
			robotReleaseError(c, err)
			return
		}
		draft = snapshot.draft()
		if err := filterDraftReferences(tx, adminID, robot, draft.Robot); err != nil {
			robotReleaseError(c, err)
			return
		}
	} else if draft == nil {
		draft = &common.RobotDraftData{Robot: msql.Params{}, LangConfigs: []common.RobotMultilingualConfig{}}
	}
	for key, value := range draft.Robot {
		switch key {
		case "prompt", "prompt_struct", "prompt_type", "model_config_id", "use_model":
			robot[key] = value
		}
	}
	patch, err := common.RobotPreviewEdits(c, robot)
	if err != nil {
		c.String(http.StatusOK, lib_web.FmtJson(nil, err))
		return
	}
	maps.Copy(draft.Robot, patch)
	if !common.HasRobotDraftData(draft) {
		// Explicitly saving an unchanged live configuration still creates a draft.
		inheritReleaseFields(draft, robot)
	}
	if err := common.WriteRobotDraft(tx, adminID, robotID, tool.Time2Int(), draft); err != nil {
		robotReleaseError(c, err)
		return
	}
	if err := tx.Commit(); err != nil {
		robotReleaseError(c, err)
		return
	}
	common.FmtOk(c, nil)
}

type robotReleasePublish struct {
	version, desc, publisher, ip, userAgent, lang string
	publisherID                                   int
	rollbackID                                    int64
}

func PublishRobot(c *gin.Context) {
	adminID, robotID, _, ok := robotReleaseAccess(c, true)
	if !ok {
		return
	}
	userAgent := []rune(c.Request.UserAgent())
	release := robotReleasePublish{
		version: strings.TrimSpace(c.PostForm("version")), desc: strings.TrimSpace(c.PostForm("version_desc")),
		publisherID: getLoginUserId(c), ip: lib_web.GetClientIP(c), userAgent: string(userAgent[:min(len(userAgent), 1000)]),
		lang: common.GetLang(c),
	}
	if raw := c.PostForm("version_id"); raw != "" {
		release.rollbackID, ok = robotReleaseVersionID(c, raw)
		if !ok {
			return
		}
		if release.version != "" || release.desc != "" {
			common.FmtError(c, "param_invalid", "version_id")
			return
		}
	} else {
		if !common.ValidateWorkFlowVersion(release.version) {
			robotReleaseError(c, errRobotReleaseVersion)
			return
		}
		if release.desc == "" || utf8.RuneCountInString(release.desc) > 500 {
			common.FmtError(c, "robot_release_invalid_description")
			return
		}
		user, err := GetUserInfo(strconv.Itoa(release.publisherID))
		if err != nil {
			robotReleaseError(c, err)
			return
		}
		release.publisher = user["user_name"]
		if release.publisher == "" {
			release.publisher = lib_define.UnknownUser
		}
	}
	tx, err := robotReleaseDB(c, nil)
	if err != nil {
		robotReleaseError(c, err)
		return
	}
	defer tx.Rollback()
	before, changed, beforeLangs, langChanges, err := publishRobotRelease(tx, adminID, robotID, release)
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		robotReleaseError(c, err)
		return
	}
	robotKey := before["robot_key"]
	lib_redis.DelCacheData(define.Redis, &common.RobotCacheBuildHandler{RobotKey: robotKey})
	lang := common.GetLang(c)
	if len(changed) > 0 {
		common.SaveRobotConfigChangeLog(lang, adminID, release.publisherID, int64(robotID), robotKey, common.RobotChangeModuleRobotSetting, before, changed)
	}
	if langChanges != nil {
		common.SaveRobotConfigChangeLogDetail(lang, adminID, release.publisherID, int64(robotID), robotKey,
			common.RobotChangeModuleLangConfig, cast.ToInt(before["application_type"]), buildRobotLangConfigChangeDetails(lang, beforeLangs, langChanges))
	}
	info, _ := common.GetRobotInfo(robotKey)
	common.FmtOk(c, common.RobotInfoWithDraft(info))
}

func publishRobotRelease(tx *sql.Tx, adminID, robotID int, release robotReleasePublish) (before msql.Params, changed msql.Datas, beforeLangs []msql.Params, langChanges []common.RobotMultilingualConfig, err error) {
	before, err = readRobotReleaseSource(tx, adminID, robotID, true)
	if err != nil {
		return
	}
	rollback := release.rollbackID > 0
	if !rollback {
		var exists bool
		err = tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM chat_ai_robot_release
			WHERE admin_user_id=$1 AND robot_id=$2 AND version=$3)`, adminID, robotID, release.version).Scan(&exists)
		if err != nil {
			return
		}
		if exists {
			err = errRobotReleaseVersion
			return
		}
	}
	draft, draftTime, err := common.GetRobotDraft(tx, adminID, robotID)
	if err != nil {
		return
	}
	beforeLangs, err = readRobotReleaseLangs(tx, adminID, robotID)
	if err != nil {
		return
	}
	versionID := release.rollbackID
	if rollback {
		var snapshot robotReleaseSnapshot
		_, snapshot, err = readRobotRelease(tx, adminID, robotID, versionID)
		if err != nil || cast.ToInt64(before["online_release_id"]) == versionID {
			return
		}
		if common.HasRobotDraftData(draft) {
			// Drafts may be deltas against the live row. Freeze inherited values before moving it.
			inheritReleaseFields(draft, before)
			if len(draft.LangConfigs) == 0 && !draft.ReplaceLangConfigs {
				for _, config := range beforeLangs {
					draft.LangConfigs = append(draft.LangConfigs, common.RobotMultilingualConfigFromParams(config))
				}
				draft.ReplaceLangConfigs = true
			}
			if err = draft.InheritVariables(tx, adminID, robotID, before["robot_key"]); err != nil {
				return
			}
			if err = common.WriteRobotDraft(tx, adminID, robotID, draftTime, draft); err != nil {
				return
			}
		}
		draft = snapshot.restoredDraft()
	}
	if !common.HasRobotDraftData(draft) {
		err = errRobotReleaseMissing
		return
	}
	isWorkflow := cast.ToInt(before["application_type"]) == define.ApplicationTypeFlow
	if !isWorkflow {
		model, name := before["model_config_id"], before["use_model"]
		if value, ok := draft.Robot["model_config_id"]; ok {
			model = value
		}
		if value, ok := draft.Robot["use_model"]; ok {
			name = value
		}
		if !common.CheckModelIsValid(adminID, cast.ToInt(model), name, common.Llm) {
			err = errRobotReleaseModel
			return
		}
		if before["form_ids"] != "" && common.CheckSupportFuncCall(define.LangEnUs, adminID, cast.ToInt(model), name) != nil {
			err = errRobotReleaseModel
			return
		}
	}
	now := tool.Time2Int()
	changed, langChanges, err = applyRobotReleaseConfig(tx, adminID, robotID, now, before, draft, rollback, isWorkflow)
	if err != nil {
		return
	}
	if !rollback {
		var online msql.Params
		online, err = readRobotReleaseSource(tx, adminID, robotID, false)
		if err != nil {
			return
		}
		onlineLangs := beforeLangs
		if langChanges != nil {
			onlineLangs, err = readRobotReleaseLangs(tx, adminID, robotID)
			if err != nil {
				return
			}
		}
		var snapshot robotReleaseSnapshot
		snapshot, err = makeRobotReleaseSnapshot(tx, adminID, release.lang, online, onlineLangs)
		if err != nil {
			return
		}
		var payload []byte
		payload, err = json.Marshal(snapshot)
		if err != nil {
			return
		}
		err = tx.QueryRow(`INSERT INTO chat_ai_robot_release
			(admin_user_id,robot_id,version,version_desc,publisher_id,publisher_name,client_ip,user_agent,create_time,snapshot)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id`, adminID, robotID, release.version, release.desc, release.publisherID,
			release.publisher, release.ip, release.userAgent, now, string(payload)).Scan(&versionID)
		if err != nil {
			return
		}
		if _, err = tx.Exec("DELETE FROM chat_ai_robot_draft WHERE admin_user_id=$1 AND robot_id=$2", adminID, robotID); err != nil {
			return
		}
	}
	_, err = tx.Exec("UPDATE chat_ai_robot SET online_release_id=$3,published_time=$4 WHERE admin_user_id=$1 AND id=$2", adminID, robotID, versionID, now)
	return
}

func applyRobotReleaseConfig(tx *sql.Tx, adminID, robotID, now int, before msql.Params, draft *common.RobotDraftData, rollback, isWorkflow bool) (changed msql.Datas, langChanges []common.RobotMultilingualConfig, err error) {
	if err = filterDraftReferences(tx, adminID, before, draft.Robot); err != nil {
		return
	}
	changed = msql.Datas{}
	for _, key := range strings.Fields(common.RobotReleaseFields) {
		if tool.InArrayString(key, common.RobotNonDraftFields) {
			continue
		}
		if value, ok := draft.Robot[key]; ok {
			changed[key] = value
			if value == "" {
				// The database helper returns an empty string for SQL NULL.
				switch key {
				case "chat_type", "library_qa_direct_reply_switch", "library_qa_direct_reply_score",
					"mixture_qa_direct_reply_switch", "mixture_qa_direct_reply_score", "enable_question_guide",
					"enable_question_optimize", "enable_common_question", "unknown_question_prompt", "common_question_list":
					changed[key] = nil
				}
			}
		}
	}
	onlineFields := maps.Clone(changed)
	if !rollback { // An existing snapshot already carries its exact legacy projection.
		for _, config := range draft.LangConfigs {
			if legacy, ok := common.BuildLegacyRobotFieldsFromMultilingualConfig(config); ok {
				maps.Copy(onlineFields, legacy)
			}
		}
	}
	if len(onlineFields) > 0 {
		args := []any{adminID, robotID, now}
		set := []string{"update_time=$3"}
		for key, value := range onlineFields {
			args = append(args, value)
			set = append(set, fmt.Sprintf("%s=$%d", key, len(args)))
		}
		if _, err = tx.Exec("UPDATE chat_ai_robot SET "+strings.Join(set, ",")+" WHERE admin_user_id=$1 AND id=$2", args...); err != nil {
			return
		}
	}
	if prompt, ok := changed["prompt"]; ok && !isWorkflow {
		if err = syncRobotReleaseMiniCards(tx, adminID, robotID, now, cast.ToString(prompt)); err != nil {
			return
		}
	}
	if draft.ReplaceLangConfigs || len(draft.LangConfigs) > 0 {
		langChanges = append([]common.RobotMultilingualConfig{}, draft.LangConfigs...)
		if _, err = tx.Exec("DELETE FROM chat_ai_robot_multilingual_config WHERE admin_user_id=$1 AND robot_id=$2", adminID, robotID); err != nil {
			return
		}
		for _, config := range langChanges {
			_, err = tx.Exec(`INSERT INTO chat_ai_robot_multilingual_config
				(admin_user_id,robot_id,lang_key,welcomes,unknown_question_prompt,tips_before_answer_switch,
				tips_before_answer_content,enable_common_question,common_question_list,create_time,update_time)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$10)`, adminID, robotID, config.LangKey, config.Welcomes, config.UnknownQuestionPrompt,
				config.TipsBeforeAnswerSwitch, config.TipsBeforeAnswerContent, config.EnableCommonQuestion, config.CommonQuestionList, now)
			if err != nil {
				return
			}
		}
	}
	if draft.ReplaceVariables {
		robotKey := before["robot_key"]
		if _, err = tx.Exec("DELETE FROM chat_ai_variables WHERE admin_user_id=$1 AND robot_id=$2 AND robot_key=$3", adminID, robotID, robotKey); err != nil {
			return
		}
		for _, item := range common.NormalizeDraftChatVariables(adminID, robotID, robotKey, draft.Variables) {
			if _, err = tx.Exec(`INSERT INTO chat_ai_variables
				(admin_user_id,robot_id,robot_key,variable_type,variable_key,variable_name,
				max_input_length,default_value,must_input,options,create_time,update_time)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$11)`,
				adminID, robotID, robotKey, item["variable_type"], item["variable_key"], item["variable_name"],
				cast.ToInt(item["max_input_length"]), item["default_value"], cast.ToInt(item["must_input"]), item["options"], now); err != nil {
				return
			}
		}
	}
	return
}

func syncRobotReleaseMiniCards(tx *sql.Tx, adminID, robotID, now int, prompt string) error {
	ids := common.ExtractMiniCardIDsFromShortPrompt(prompt)
	if ids == nil {
		ids = []int{}
	}
	var count int
	if len(ids) > 0 {
		err := tx.QueryRow("SELECT count(*) FROM admin_mini_card WHERE admin_user_id=$1 AND id=ANY($2) AND delete_time=0",
			adminID, pq.Array(ids)).Scan(&count)
		if err != nil {
			return err
		}
		if count != len(ids) {
			return errRobotReleaseCard
		}
	}
	target := common.AdminMiniCardTargetRobotPrompt
	if _, err := tx.Exec(`UPDATE admin_mini_card_relation SET delete_time=$4,update_time=$4
		WHERE admin_user_id=$1 AND target_type=$2 AND target_id=$3 AND delete_time=0 AND NOT (mini_card_id=ANY($5))`,
		adminID, target, robotID, now, pq.Array(ids)); err != nil {
		return err
	}
	if len(ids) == 0 {
		return nil
	}
	_, err := tx.Exec(`INSERT INTO admin_mini_card_relation (admin_user_id,mini_card_id,target_type,target_id,create_time,update_time)
		SELECT $1,card_id,$2::varchar,$3,$4,$4 FROM unnest($5::bigint[]) AS card_id
		WHERE NOT EXISTS (SELECT 1 FROM admin_mini_card_relation WHERE admin_user_id=$1 AND target_type=$2
		AND target_id=$3 AND mini_card_id=card_id AND delete_time=0)`, adminID, target, robotID, now, pq.Array(ids))
	return err
}
