// Copyright © 2016- 2025 Wuhan Sesame Small Customer Service Network Technology Co., Ltd.

package common

import (
	"regexp"
	"strings"
	"time"

	"chatwiki/internal/app/chatwiki/define"
	"chatwiki/internal/app/chatwiki/i18n"
	"github.com/spf13/cast"
	"github.com/zhimaAi/go_tools/logs"
	"github.com/zhimaAi/go_tools/msql"
	"github.com/zhimaAi/go_tools/tool"
)

const (
	// SystemVarKeyCurrentTime is the backend key of the built-in "current time" system variable.
	// It is an English identifier so that the frontend can localize the display name via i18n.
	SystemVarKeyCurrentTime = "current_time"
	// SystemVarKeyCurrentDate is the backend key of the built-in "current date" system variable.
	SystemVarKeyCurrentDate = "current_date"
	SystemVarKeyOpenid      = "openid"
	// SystemVarPlaceholderCurrentTime is the literal placeholder inserted into the prompt.
	// It is an English protocol string exchanged between backend and frontend through the
	// GetChatVariables interface; the frontend inserts it as-is and the backend replaces it.
	// Keep it identical to what the frontend receives from the placeholder field.
	SystemVarPlaceholderCurrentTime = "【system_var:current_time】"
	// SystemVarPlaceholderCurrentDate is the literal placeholder of the "current date" system variable.
	SystemVarPlaceholderCurrentDate = "【system_var:current_date】"
	SystemVarPlaceholderOpenid      = "【system_var:openid】"
)

// SystemVariable describes a built-in system variable injected by the backend.
// Unlike chat variables, system variables require no user input and are not persisted.
// Name/Key are English identifiers; the localized display name is rendered by the frontend.
type SystemVariable struct {
	Key         string
	Name        string
	Type        string
	Placeholder string // literal placeholder exchanged with the frontend
}

// GetBuiltinSystemVariables returns all built-in system variables with localized names.
func GetBuiltinSystemVariables(lang string) []SystemVariable {
	return []SystemVariable{
		{Key: SystemVarKeyCurrentTime, Name: i18n.Show(lang, "system_var_current_time"), Type: "system_time", Placeholder: SystemVarPlaceholderCurrentTime},
		{Key: SystemVarKeyCurrentDate, Name: i18n.Show(lang, "system_var_current_date"), Type: "system_time", Placeholder: SystemVarPlaceholderCurrentDate},
		{Key: SystemVarKeyOpenid, Name: i18n.Show(lang, "system_var_openid"), Type: "system_openid", Placeholder: SystemVarPlaceholderOpenid},
	}
}

// buildCurrentTimeValue generates the current time in a language-dependent format.
// The format layout is resolved per lang via i18n (key "system_var_time_format"),
// e.g. zh-CN: "2026年10月12日 16时10分", en-US: "October 12, 2026 16:10".
// The layout follows the Go reference time (2006-01-02 15:04:05).
func buildCurrentTimeValue(lang string) string {
	return time.Now().Format(i18n.Show(lang, `system_var_time_format`))
}

// buildCurrentDateValue generates the current date in a language-dependent format.
// The format layout is resolved per lang via i18n (key "system_var_date_format"),
// e.g. zh-CN: "2026年10月12日", en-US: "October 12, 2026".
func buildCurrentDateValue(lang string) string {
	return time.Now().Format(i18n.Show(lang, `system_var_date_format`))
}

var chatPromptVariablePattern = regexp.MustCompile(`【chat_variable:[^【】\r\n]+】`)

func activeRobotPromptTemplate(robot msql.Params) string {
	if cast.ToInt(robot["application_type"]) != define.ApplicationTypeClaw && cast.ToInt(robot["prompt_type"]) == define.PromptTypeStruct {
		return robot["prompt_struct"]
	}
	return robot["prompt"]
}

// HasDynamicPromptVariable reports whether the configured prompt depends on the current request.
func HasDynamicPromptVariable(robot msql.Params) bool {
	prompt := activeRobotPromptTemplate(robot)
	return strings.Contains(prompt, SystemVarPlaceholderOpenid) ||
		strings.Contains(prompt, SystemVarPlaceholderCurrentTime) ||
		strings.Contains(prompt, SystemVarPlaceholderCurrentDate) ||
		chatPromptVariablePattern.MatchString(prompt)
}

// ReplaceSystemVariables replaces system variable placeholders in both the custom prompt
// and the structured prompt_struct with values for the current chat request.
// It is independent from ReplaceChatVariables (which handles user-fillable session variables),
// keeping each function focused on a single variable domain.
func ReplaceSystemVariables(params *define.ChatRequestParam, prompt *string, promptStruct *string) {
	replacements := []string{
		SystemVarPlaceholderCurrentTime, buildCurrentTimeValue(params.Lang),
		SystemVarPlaceholderCurrentDate, buildCurrentDateValue(params.Lang),
	}
	if strings.Contains(activeRobotPromptTemplate(params.Robot), SystemVarPlaceholderOpenid) {
		replacements = append(replacements, SystemVarPlaceholderOpenid, params.Openid)
	}
	replacer := strings.NewReplacer(replacements...)
	*prompt = replacer.Replace(*prompt)
	// structured prompt
	sp := StructPrompt{}
	if err := tool.JsonDecodeUseNumber(*promptStruct, &sp); err != nil {
		logs.Error("promptStruct:%s,err:%v", *promptStruct, err)
		return
	}
	sp.Role.Describe = replacer.Replace(sp.Role.Describe)
	sp.Task.Describe = replacer.Replace(sp.Task.Describe)
	sp.Constraints.Describe = replacer.Replace(sp.Constraints.Describe)
	sp.Skill.Describe = replacer.Replace(sp.Skill.Describe)
	sp.Output.Describe = replacer.Replace(sp.Output.Describe)
	sp.Tone.Describe = replacer.Replace(sp.Tone.Describe)
	for i := range sp.Custom {
		sp.Custom[i].Describe = replacer.Replace(sp.Custom[i].Describe)
	}
	*promptStruct = tool.JsonEncodeNoError(sp)
}

// GetSystemVariablePlaceholder exposes the placeholder literal of a given system variable
// to the frontend, avoiding hard-coded divergence between frontend insertion and backend replacement.
func GetSystemVariablePlaceholder(key string) string {
	placeholders := map[string]string{
		SystemVarKeyCurrentTime: SystemVarPlaceholderCurrentTime,
		SystemVarKeyCurrentDate: SystemVarPlaceholderCurrentDate,
		SystemVarKeyOpenid:      SystemVarPlaceholderOpenid,
	}
	return placeholders[key]
}
