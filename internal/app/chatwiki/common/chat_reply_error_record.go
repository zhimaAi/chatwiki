// Copyright © 2016- 2025 Wuhan Sesame Small Customer Service Network Technology Co., Ltd.

package common

import (
	"chatwiki/internal/app/chatwiki/define"
	"chatwiki/internal/app/chatwiki/i18n"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/spf13/cast"
	"github.com/zhimaAi/go_tools/logs"
	"github.com/zhimaAi/go_tools/msql"
)

var chatReplyRIDRegexp = regexp.MustCompile(`^[a-f0-9]{32}$`)

func SaveChatReplyError(record define.ChatReplyErrorRecord) error {
	m := msql.Model(define.TableChatReplyError, define.Postgres)
	_, err := m.Insert(msql.Datas{
		"rid":                 record.RID,
		"admin_user_id":       record.AdminUserID,
		"date":                time.Unix(record.CreateTime, 0).In(time.Local).Format("2006-01-02"),
		"error_code":          record.ErrorCode,
		"error_msg":           record.ErrorMsg,
		"robot_id":            record.RobotID,
		"robot_name":          record.RobotName,
		"application_type":    record.ApplicationType,
		"openid":              record.Openid,
		"dialogue_id":         record.DialogueID,
		"session_id":          record.SessionID,
		"customer_message_id": record.CustomerMessageID,
		"create_time":         record.CreateTime,
	})
	if err != nil {
		logs.Error("save chat reply error rid:%s,sql:%s,err:%v", record.RID, m.GetLastSql(), err)
	}
	return err
}

func GetChatReplyError(lang string, adminUserID int, query define.ChatReplyErrorQuery) (*define.ChatReplyErrorRecord, error) {
	rid := strings.ToLower(strings.TrimSpace(query.RID))
	if !chatReplyRIDRegexp.MatchString(rid) {
		return nil, errors.New(i18n.Show(lang, "param_invalid", "rid"))
	}
	if adminUserID <= 0 {
		return nil, errors.New(i18n.Show(lang, "no_data"))
	}
	m := msql.Model(define.TableChatReplyError, define.Postgres).
		Where("rid", rid).
		Where("admin_user_id", cast.ToString(adminUserID)).
		Field("rid,date,error_code,error_msg,robot_id,robot_name,application_type,openid,dialogue_id,session_id,customer_message_id,create_time")
	row, err := m.Find()
	if err != nil {
		logs.Error("query chat reply error rid:%s,sql:%s,err:%v", rid, m.GetLastSql(), err)
		return nil, errors.New(i18n.Show(lang, "sys_err"))
	}
	if len(row) == 0 {
		return nil, nil
	}
	record := &define.ChatReplyErrorRecord{
		RID:               row["rid"],
		Date:              row["date"],
		ErrorCode:         row["error_code"],
		ErrorDescription:  ChatReplyErrorDescription(lang, ChatReplyErrorCode(row["error_code"])),
		ErrorMsg:          row["error_msg"],
		RobotID:           cast.ToInt(row["robot_id"]),
		RobotName:         row["robot_name"],
		ApplicationType:   cast.ToInt(row["application_type"]),
		Openid:            row["openid"],
		DialogueID:        cast.ToInt(row["dialogue_id"]),
		SessionID:         cast.ToInt(row["session_id"]),
		CustomerMessageID: cast.ToInt64(row["customer_message_id"]),
		CreateTime:        cast.ToInt64(row["create_time"]),
	}
	if record.RobotID > 0 {
		robotQuery := msql.Model("chat_ai_robot", define.Postgres).
			Where("id", cast.ToString(record.RobotID)).
			Where("admin_user_id", cast.ToString(adminUserID)).
			Field("robot_name")
		robot, err := robotQuery.Find()
		if err != nil {
			logs.Error("query chat reply error robot rid:%s,sql:%s,err:%v", rid, robotQuery.GetLastSql(), err)
			return nil, errors.New(i18n.Show(lang, "sys_err"))
		}
		if len(robot) > 0 {
			name := robot["robot_name"]
			record.CurrentRobotName = &name
		}
	}
	if record.CustomerMessageID > 0 {
		messageQuery := msql.Model("chat_ai_message", define.Postgres).
			Where("id", cast.ToString(record.CustomerMessageID)).
			Where("admin_user_id", cast.ToString(adminUserID)).
			Where("is_customer", cast.ToString(define.MsgFromCustomer)).
			Field("content")
		message, err := messageQuery.Find()
		if err != nil {
			logs.Error("query chat reply error message rid:%s,sql:%s,err:%v", rid, messageQuery.GetLastSql(), err)
			return nil, errors.New(i18n.Show(lang, "sys_err"))
		}
		record.CustomerMessage = message["content"]
	}
	return record, nil
}
