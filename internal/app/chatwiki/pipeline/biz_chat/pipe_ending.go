// Copyright © 2016- 2025 Wuhan Sesame Small Customer Service Network Technology Co., Ltd.

package biz_chat

import (
	"chatwiki/internal/app/chatwiki/common"
	"chatwiki/internal/app/chatwiki/define"
	"chatwiki/internal/pkg/lib_define"
	"chatwiki/internal/pkg/pipeline"
	"errors"
	"fmt"
	"time"

	"github.com/gin-contrib/sse"
	"github.com/spf13/cast"
	"github.com/zhimaAi/go_tools/logs"
	"github.com/zhimaAi/go_tools/msql"
	"github.com/zhimaAi/go_tools/tool"
)

// CheckSaveRobotMsg check if ai message needs to be saved
func CheckSaveRobotMsg(in *ChatInParam, out *ChatOutParam) pipeline.PipeResult {
	if len(out.content) == 0 && len(out.replyContentList) == 0 {
		return pipeline.PipeStop // skip llm and no other reply content, no need to save ai message
	}
	return pipeline.PipeContinue
}

// SetMonitorFromLlm record llm monitoring data
func SetMonitorFromLlm(in *ChatInParam, out *ChatOutParam) pipeline.PipeResult {
	if !in.llmStartTime.IsZero() { // skip if llmStartTime not set
		in.monitor.LlmCallTime = time.Now().Sub(in.llmStartTime).Milliseconds()
	}
	in.monitor.RequestTime, in.monitor.Error = out.requestTime, out.Error
	out.Error = nil // clear llm call error
	return pipeline.PipeContinue
}

// OfficeAccountPassiveReply special handling for unauthenticated office account messages
func OfficeAccountPassiveReply(in *ChatInParam, out *ChatOutParam) pipeline.PipeResult {
	if in.params.AppType == lib_define.AppOfficeAccount && in.params.PassiveId > 0 {
		content := out.content
		// passive reply can only respond once, so only the first split finish reply is sent
		if common.IsWorkFlowFinishReplyList(out.replyContentList) {
			for _, reply := range out.replyContentList {
				if reply.SendSource != common.SendSourceWorkFlowFinish {
					continue
				}
				switch reply.ReplyType {
				case common.ReplyTypeText:
					content = reply.Description
				case common.ReplyTypeImg:
					content = fmt.Sprintf(`![%s](%s)`, reply.ThumbURL, reply.ThumbURL)
				case common.ReplyTypeVoice:
					content = reply.URL
				}
				break
			}
		}
		common.PassiveReplyLogNotify(in.params.Lang, in.params.PassiveId, in.params.Question, content)
	}
	return pipeline.PipeContinue
}

// DisposeClientBreak handle client disconnect logic.
func DisposeClientBreak(in *ChatInParam, out *ChatOutParam) pipeline.PipeResult {
	// Opt-in pause path: only interfaces that provided a cancelable ctx.
	if in.params.StopCtx != nil {
		if in.params.StopCtx.Err() == nil {
			return pipeline.PipeContinue // not disconnected
		}
		// disconnected: plain chat bot (no workflow this turn) with streaming + partial content
		if !in.workFlowExecuted && in.useStream && len(out.content) > 0 {
			return pipeline.PipeContinue
		}
		// disconnected: workflow actually invoked this turn + already-pushed reply content
		if in.workFlowExecuted && len(out.replyContentList) > 0 {
			return pipeline.PipeContinue
		}
		out.Error = errors.New(`client break`)
		return pipeline.PipeStop
	}
	// Legacy path (unchanged): non-opt-in callers stop on client break, no save.
	if in.params.IsClose != nil && *in.params.IsClose {
		out.Error = errors.New(`client break`)
		return pipeline.PipeStop
	}
	return pipeline.PipeContinue
}

// PushDebugLog push render prompt log
func PushDebugLog(in *ChatInParam, out *ChatOutParam) pipeline.PipeResult {
	out.debugLog = append(out.debugLog, map[string]string{`type`: `cur_answer`, `content`: out.content})
	in.Stream(sse.Event{Event: `debug`, Data: out.debugLog})
	return pipeline.PipeContinue
}

// SaveRobotMsg save robot message
func SaveRobotMsg(in *ChatInParam, out *ChatOutParam) pipeline.PipeResult {
	aiMessage := msql.Datas{
		`admin_user_id`:          in.params.AdminUserId,
		`customer_message_id`:    out.cMsgId,
		`robot_id`:               in.params.Robot[`id`],
		`openid`:                 in.params.Openid,
		`dialogue_id`:            in.dialogueId,
		`session_id`:             in.sessionId,
		`is_customer`:            define.MsgFromRobot,
		`request_time`:           out.requestTime,
		`recall_time`:            in.monitor.LibUseTime.RecallTime,
		`msg_type`:               out.msgType,
		`content`:                out.content,
		`reasoning_content`:      out.reasoningContent,
		`is_valid_function_call`: out.chatResp.IsValidFunctionCall,
		`menu_json`:              out.menuJson,
		`quote_file`:             out.quoteFileJson,
		`create_time`:            tool.Time2Int(),
		`update_time`:            tool.Time2Int(),
	}
	if len(in.params.Robot) > 0 {
		aiMessage[`nickname`] = `` //none
		aiMessage[`name`] = in.params.Robot[`robot_name`]
		aiMessage[`avatar`] = in.params.Robot[`robot_avatar`]
	}
	if len(out.replyContentList) > 0 { // keyword reply trigger content
		aiMessage[`reply_content_list`] = tool.JsonEncodeNoError(out.replyContentList)
	}
	if len(out.answerList) > 0 { // QA direct reply multiple answers list
		aiMessage[`answer_list`] = tool.JsonEncodeNoError(out.answerList)
	}
	if len(out.debugLog) > 0 {
		aiMessage[`debug_log`] = tool.JsonEncodeNoError(out.debugLog)
	}
	id, err := msql.Model(`chat_ai_message`, define.Postgres).Insert(aiMessage, `id`)
	if err != nil {
		out.Error = err
		in.Stream(sse.Event{Event: `error`, Data: out.Error.Error()})
		return pipeline.PipeStop
	}
	out.aiMsgId = id
	out.AiMessage = common.ToStringMap(aiMessage, `id`, id)
	in.Stream(sse.Event{Event: `ai_message`, Data: out.AiMessage})
	return pipeline.PipeContinue
}

// SaveRobotChatCache save robot chat cache
func SaveRobotChatCache(in *ChatInParam, out *ChatOutParam) pipeline.PipeResult {
	if in.saveRobotChatCache && !common.HasDynamicPromptVariable(in.params.Robot) {
		_ = common.SetRobotMessageCache(in.params.Robot[`robot_key`], in.params.Question, cast.ToString(out.aiMsgId), in.params.Robot[`cache_config`])
	}
	return pipeline.PipeContinue
}

// UpLastChatByAi update last_chat
func UpLastChatByAi(in *ChatInParam, out *ChatOutParam) pipeline.PipeResult {
	lastChat := msql.Datas{
		`last_chat_time`:    out.AiMessage[`create_time`],
		`last_chat_message`: common.MbSubstr(cast.ToString(out.AiMessage[`content`]), 0, 1000),
	}
	common.UpLastChat(in.dialogueId, in.sessionId, lastChat, define.MsgFromRobot)
	return pipeline.PipeContinue
}

// WebsocketNotifyByAi reception change notification
func WebsocketNotifyByAi(in *ChatInParam, out *ChatOutParam) pipeline.PipeResult {
	common.ReceiverChangeNotify(in.params.AdminUserId, `ai_message`, out.AiMessage)
	return pipeline.PipeContinue
}

// SaveAnswerSource save answer source
func SaveAnswerSource(in *ChatInParam, out *ChatOutParam) pipeline.PipeResult {
	if len(out.list) > 0 {
		asm := msql.Model(`chat_ai_answer_source`, define.Postgres)
		for _, one := range out.list {
			_, err := asm.Insert(msql.Datas{
				`admin_user_id`: in.params.AdminUserId,
				`message_id`:    out.aiMsgId,
				`file_id`:       one[`file_id`],
				`paragraph_id`:  one[`id`],
				`word_total`:    one[`word_total`],
				`similarity`:    one[`similarity`],
				`title`:         one[`title`],
				`type`:          one[`type`],
				`content`:       one[`content`],
				`question`:      one[`question`],
				`answer`:        one[`answer`],
				`images`:        one[`images`],
				`create_time`:   tool.Time2Int(),
				`update_time`:   tool.Time2Int(),
			})
			if err != nil {
				logs.Error(`sql:%s,err:%s`, asm.GetLastSql(), err.Error())
			}
		}
	}
	return pipeline.PipeContinue
}

// AdditionAiMessage append robot message return fields
func AdditionAiMessage(in *ChatInParam, out *ChatOutParam) pipeline.PipeResult {
	aiMessage := msql.Datas{
		`prompt_tokens`:     out.chatResp.Usage.PromptTokens,
		`completion_tokens`: out.chatResp.Usage.CompletionTokens,
		`use_model`:         in.params.Robot[`use_model`],
		`is_switch_manual`:  in.isSwitchManual,
	}
	for key, val := range out.AiMessage {
		aiMessage[key] = val
	}
	AdditionQuoteLib(in.params, out.list, &aiMessage) //quote_lib
	out.AiMessage = common.ToStringMap(aiMessage)     //reassign value
	return pipeline.PipeContinue
}

// PushAiMessage push robot message
func PushAiMessage(in *ChatInParam, out *ChatOutParam) pipeline.PipeResult {
	in.Stream(sse.Event{Event: `data`, Data: out.AiMessage})
	return pipeline.PipeContinue
}
