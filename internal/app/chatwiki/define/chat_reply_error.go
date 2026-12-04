// Copyright © 2016- 2025 Wuhan Sesame Small Customer Service Network Technology Co., Ltd.

package define

const TableChatReplyError = "chat_ai_reply_error"

type ChatReplyErrorQuery struct {
	RID string `form:"rid" json:"rid" binding:"required"`
}

type ChatReplyErrorRecord struct {
	RID               string  `json:"rid"`
	AdminUserID       int     `json:"-"`
	Date              string  `json:"date"`
	ErrorCode         string  `json:"error_code"`
	ErrorDescription  string  `json:"error_description"`
	ErrorMsg          string  `json:"error_msg"`
	RobotID           int     `json:"robot_id"`
	RobotName         string  `json:"robot_name"`
	CurrentRobotName  *string `json:"current_robot_name,omitempty"`
	ApplicationType   int     `json:"application_type"`
	Openid            string  `json:"openid"`
	DialogueID        int     `json:"dialogue_id"`
	SessionID         int     `json:"session_id"`
	CustomerMessageID int64   `json:"customer_message_id"`
	CustomerMessage   string  `json:"customer_message"`
	CreateTime        int64   `json:"create_time"`
}
