// Copyright © 2016- 2025 Wuhan Sesame Small Customer Service Network Technology Co., Ltd.

package common

import (
	"chatwiki/internal/app/chatwiki/i18n"
	"encoding/json"
	"errors"
)

var chatReplyErrorDescriptionKeys = map[ChatReplyErrorCode]string{
	ChatReplyErrModelPrecheck:  "chat_reply_error_model_precheck",
	ChatReplyErrModelInfer:     "chat_reply_error_model_infer",
	ChatReplyErrChatRun:        "chat_reply_error_chat_run",
	ChatReplyErrFlowTimeout:    "chat_reply_error_flow_timeout",
	ChatReplyErrFlowNoReply:    "chat_reply_error_flow_no_reply",
	ChatReplyErrFlowRun:        "chat_reply_error_flow_run",
	ChatReplyErrAgentIterLimit: "chat_reply_error_agent_iter_limit",
	ChatReplyErrAgentRun:       "chat_reply_error_agent_run",
}

func ChatReplyErrorDescription(lang string, code ChatReplyErrorCode) string {
	key := chatReplyErrorDescriptionKeys[code]
	if key == "" {
		key = "chat_reply_error_unknown"
	}
	return i18n.Show(lang, key)
}

type ChatReplyErrorCode string

const (
	ChatReplyErrModelPrecheck  ChatReplyErrorCode = "CW_MODEL_PRECHECK"
	ChatReplyErrModelInfer     ChatReplyErrorCode = "CW_MODEL_INFER"
	ChatReplyErrChatRun        ChatReplyErrorCode = "CW_CHAT_RUN"
	ChatReplyErrFlowTimeout    ChatReplyErrorCode = "CW_FLOW_TIMEOUT"
	ChatReplyErrFlowNoReply    ChatReplyErrorCode = "CW_FLOW_NO_REPLY"
	ChatReplyErrFlowRun        ChatReplyErrorCode = "CW_FLOW_RUN"
	ChatReplyErrAgentIterLimit ChatReplyErrorCode = "CW_AGENT_ITER_LIMIT"
	ChatReplyErrAgentRun       ChatReplyErrorCode = "CW_AGENT_RUN"
)

type chatReplyError struct {
	cause error
	code  ChatReplyErrorCode
}

func (e *chatReplyError) Error() string { return e.cause.Error() }
func (e *chatReplyError) Unwrap() error { return e.cause }

// Keep structured provider details in the existing JSON logs.
func (e *chatReplyError) MarshalJSON() ([]byte, error) {
	return json.Marshal(e.cause)
}

func ChatReplyErrorCodeOf(err error, fallback ChatReplyErrorCode) ChatReplyErrorCode {
	var replyErr *chatReplyError
	if errors.As(err, &replyErr) && replyErr.code != "" {
		return replyErr.code
	}
	return fallback
}

// WithChatReplyErrorCode preserves a more specific code from an inner call.
func WithChatReplyErrorCode(err error, code ChatReplyErrorCode) error {
	if err == nil || ChatReplyErrorCodeOf(err, "") != "" {
		return err
	}
	return &chatReplyError{cause: err, code: code}
}

type localizedChatReplyError struct {
	cause   error
	message string
}

func (e *localizedChatReplyError) Error() string { return e.message }
func (e *localizedChatReplyError) Unwrap() error { return e.cause }

// WithChatReplyErrorMessage retains the original error behind a localized message.
func WithChatReplyErrorMessage(err error, message string) error {
	if err == nil {
		return nil
	}
	return &localizedChatReplyError{cause: err, message: message}
}
