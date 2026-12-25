// Copyright © 2016- 2025 Wuhan Sesame Small Customer Service Network Technology Co., Ltd.

package common

import (
	"chatwiki/internal/app/chatwiki/define"
	"chatwiki/internal/app/chatwiki/i18n"
	"chatwiki/internal/pkg/lib_define"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gin-contrib/sse"
	"github.com/spf13/cast"
	"github.com/zhimaAi/go_tools/curl"
	"github.com/zhimaAi/go_tools/logs"
	"github.com/zhimaAi/go_tools/msql"
	"github.com/zhimaAi/go_tools/tool"
)

func GetLibraryRobotInfo(adminUserId, libraryId int) ([]msql.Params, error) {
	robotInfo, err := msql.Model(`chat_ai_robot`, define.Postgres).
		Where(`admin_user_id`, cast.ToString(adminUserId)).
		Field(`id,robot_key,robot_name,robot_intro,robot_avatar,application_type,library_ids,normal_library_id`).
		Order(`id desc`).
		Select()
	if err != nil {
		return nil, err
	}
	robotData := []msql.Params{}
	if len(robotInfo) == 0 {
		return []msql.Params{}, nil
	}
	for _, item := range robotInfo {
		libraryIds := strings.Split(cast.ToString(item[`library_ids`]), ",")
		if tool.InArrayString(cast.ToString(libraryId), libraryIds) || cast.ToInt(item[`normal_library_id`]) == libraryId {
			robotData = append(robotData, item)
		}
	}
	return robotData, nil
}

func GetFormRobotInfo(adminUserId, formId int) ([]msql.Params, error) {
	robotInfo, err := msql.Model(`chat_ai_robot`, define.Postgres).
		Where(`admin_user_id`, cast.ToString(adminUserId)).
		Field(`id,robot_key,robot_name,robot_intro,robot_avatar,application_type,form_ids`).
		Order(`id desc`).
		Select()
	if err != nil {
		return nil, err
	}
	robotData := []msql.Params{}
	if len(robotInfo) == 0 {
		return []msql.Params{}, nil
	}
	for _, item := range robotInfo {
		formIds := strings.Split(cast.ToString(item[`form_ids`]), ",")
		if tool.InArrayString(cast.ToString(formId), formIds) {
			robotData = append(robotData, item)
		}
	}
	return robotData, nil
}

type responseSaveRobot struct {
	Res  int    `json:"res"`
	Msg  string `json:"msg"`
	Data struct {
		Id       string `json:"id"`
		RobotKey string `json:"robot_key"`
	} `json:"data"`
}

func RobotAutoAdd(lang string, token string, adminUserId int) (msql.Params, error) {
	var (
		res responseSaveRobot
		err error
	)

	robotInfo := map[string]string{`robot_name`: lib_define.DefaultRobot}

	req := curl.Post(fmt.Sprintf(`http://127.0.0.1:%s/manage/saveRobot`, define.Config.WebService[`port`])).
		Header(`token`, token).Header(`lang`, lang)
	for key, item := range robotInfo {
		req.Param(key, item)
	}
	if err = req.ToJSON(&res); err != nil {
		logs.Error(err.Error())
	}
	if cast.ToInt(res.Res) != define.StatusOK {
		return nil, fmt.Errorf(`%s`, cast.ToString(res.Msg))
	}
	return msql.Params{
		`id`:         cast.ToString(res.Data.Id),
		`robot_key`:  res.Data.RobotKey,
		`robot_name`: robotInfo[`robot_name`],
	}, nil
}

type RobotMessagesCacheBuildHandler struct{ RobotKey string }

func (h *RobotMessagesCacheBuildHandler) GetCacheKey() string {
	return fmt.Sprintf(`chatwiki.robot_messages.%s`, h.RobotKey)
}
func robotMessageCacheKey(robot msql.Params, question string) string {
	r := RobotMessagesCacheBuildHandler{RobotKey: robot[`robot_key`]}
	key := r.GetCacheKey()
	if id := robot[`online_release_id`]; id != "" {
		// A request that was already running during a release must not seed the new cache.
		key += "." + id + "." + robot[`published_time`]
	}
	return key + "." + tool.MD5(strings.TrimSpace(question))
}

func SetRobotMessageCache(robot msql.Params, question, messageId string) error {
	var (
		expireTime  = 86400
		err         error
		cacheConfig = map[string]any{}
	)
	if err = tool.JsonDecode(robot[`cache_config`], &cacheConfig); err != nil {
		logs.Error(err.Error())
		return err
	}
	if cast.ToInt(cacheConfig[`cache_switch`]) == define.SwitchOff {
		return nil
	}
	if cast.ToInt(cacheConfig[`valid_time`]) > 0 {
		expireTime = cast.ToInt(cacheConfig[`valid_time`])
	}

	cacheKey := robotMessageCacheKey(robot, question)

	// Use Redis Set operation to set cache
	if err := define.Redis.Set(context.Background(), cacheKey, messageId, time.Second*time.Duration(expireTime)).Err(); err != nil {
		return err
	}
	return nil
}

func HitRobotMessageCache(robot msql.Params, question string) (bool, string) {
	var (
		messageId   string
		err         error
		cacheConfig = map[string]any{}
	)
	if err = tool.JsonDecode(robot[`cache_config`], &cacheConfig); err != nil {
		logs.Error(err.Error())
		return false, ``
	}
	if cast.ToInt(cacheConfig[`cache_switch`]) == define.SwitchOff {
		return false, ``
	}

	cacheKey := robotMessageCacheKey(robot, question)

	// Use Redis Get operation to get cache
	if messageId, err = define.Redis.Get(context.Background(), cacheKey).Result(); err != nil {
		return false, ``
	}
	return cast.ToInt(messageId) > 0, messageId
}

func BuildLibraryMessagesFromCache(robotKey, messageId string) ([]msql.Params, bool, error) {
	// Hybrid and knowledge base matching
	// Query data from chat_ai_message table
	messageInfo, err := msql.Model("chat_ai_message", define.Postgres).
		Where("id", messageId).
		Field(`quote_file,content`).
		Find()
	if err != nil {
		logs.Error(`query message cache failed: %v`, err)
		return nil, false, err
	}
	if len(messageInfo[`content`]) == 0 {
		return nil, false, nil
	}
	// Parse quote_file as json array
	var quoteFile = make([]msql.Params, 0)
	if err := tool.JsonDecode(cast.ToString(messageInfo["quote_file"]), &quoteFile); err != nil {
		logs.Error(`parse quote_file failed: %v`, err)
		return nil, true, err
	}
	if len(quoteFile) <= 0 {
		return nil, true, nil
	}
	// If there are referenced files, query file data
	fileData, err := msql.Model(`chat_ai_answer_source`, define.Postgres).Alias(`s`).
		Join(`chat_ai_library_file_data d`, `d.id=s.paragraph_id`, `inner`).
		Where(`d.delete_time`, `0`).
		Where(`s.message_id`, messageId).Field(`d.*,s.similarity`).Select()
	if err != nil {
		logs.Error(`query referenced file data failed: %v`, err)
		return nil, true, err
	}
	for i, one := range fileData {
		fileInfo, _ := GetLibFileInfo(cast.ToInt(one[`file_id`]), 0)
		fileData[i][`file_name`] = fileInfo[`file_name`]
	}
	// Return data
	return changeListContent(fileData), true, nil
}

func ResponseMessagesFromCache(messageId string, useStream bool, chanStream chan sse.Event) (ChatResponse, int64, error) {
	chatResp := ChatResponse{}
	requestStartTime := time.Now()
	// Query data from chat_ai_message table
	content, err := msql.Model("chat_ai_message", define.Postgres).
		Where("id", messageId).
		Value(`content`)
	if err != nil {
		logs.Error(`query message cache failed: %v`, err)
		return chatResp, 0, err
	}
	if len(content) == 0 {
		return chatResp, 0, errors.New(`the message cache does not exist`)
	}
	requestTime := time.Now().Sub(requestStartTime).Milliseconds()
	chanStream <- sse.Event{Event: `request_time`, Data: requestTime}
	// If using streaming output
	if useStream {
		chanStream <- sse.Event{Event: `sending`, Data: content}
	}
	chatResp.SetResult(content)
	// Return data
	return chatResp, requestTime, nil
}

func CleanRobotMessageCache(id, robotKey string) error {
	// Build cache key, containing MD5 of robotKey and question
	r := RobotMessagesCacheBuildHandler{RobotKey: robotKey}
	allQuestionCacheKey := fmt.Sprintf(`%s.%s`, r.GetCacheKey(), `*`)
	// logs.Info("Delete cache key: %s", allQuestionCacheKey)
	iter := define.Redis.Scan(context.Background(), 0, allQuestionCacheKey, 0).Iterator()
	for iter.Next(context.Background()) {
		// logs.Info("Got key:%s", iter.Val())
		parts := strings.Split(iter.Val(), ".")
		lastPart := parts[len(parts)-1]
		if IsMd5Str(lastPart) {
			// Use Redis Del operation to delete cache
			if err := define.Redis.Del(context.Background(), iter.Val()).Err(); err != nil {
				logs.Error(`delete cache failed: %s, %v`, iter.Val(), err)
			}
		}
	}
	return nil
}

func CheckMaxRobotNum(lang string, adminUserId, addNum, applicationType int) error {
	limit := define.MaxRobotNum
	m := msql.Model(`chat_ai_robot`, define.Postgres).
		Where(`admin_user_id`, cast.ToString(adminUserId))
	if applicationType == define.ApplicationTypeClaw {
		limit = define.MaxClawBotNum
		m.Where(`application_type`, cast.ToString(define.ApplicationTypeClaw))
	} else {
		m.Where(`application_type`, `<>`, cast.ToString(define.ApplicationTypeClaw))
	}
	count, err := m.Count()
	if err != nil {
		logs.Error(err.Error())
		return errors.New(i18n.Show(lang, `sys_err`))
	}
	if count+addNum > limit {
		return errors.New(i18n.Show(lang, `max_robot_num`, limit))
	}
	return nil
}
