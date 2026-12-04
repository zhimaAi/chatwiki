-- +goose Up

CREATE TABLE "chat_ai_reply_error"
(
    "rid"                 varchar(32) PRIMARY KEY,
    "admin_user_id"       int4 NOT NULL,
    "date"                date NOT NULL,
    "error_code"          varchar(32) NOT NULL,
    "error_msg"           text NOT NULL,
    "robot_id"            int4 NOT NULL DEFAULT 0,
    "robot_name"          text NOT NULL DEFAULT '',
    "application_type"    int2 NOT NULL DEFAULT 0,
    "openid"              text NOT NULL DEFAULT '',
    "dialogue_id"         int4 NOT NULL DEFAULT 0,
    "session_id"          int4 NOT NULL DEFAULT 0,
    "customer_message_id" int8 NOT NULL DEFAULT 0,
    "create_time"         int8 NOT NULL
);

CREATE INDEX ON "chat_ai_reply_error" ("admin_user_id", "rid");
CREATE INDEX ON "chat_ai_reply_error" ("date");

COMMENT ON TABLE "chat_ai_reply_error" IS '通用回复错误记录，按 rid 和管理员归属查询';
COMMENT ON COLUMN "chat_ai_reply_error"."rid" IS '通用报错唯一查询标识，32位UUID';
COMMENT ON COLUMN "chat_ai_reply_error"."admin_user_id" IS '错误发生时所属管理员ID';
COMMENT ON COLUMN "chat_ai_reply_error"."date" IS '归属天，按服务端时区从发生时间生成，供按天清理使用';
COMMENT ON COLUMN "chat_ai_reply_error"."error_code" IS '通用错误分类码';
COMMENT ON COLUMN "chat_ai_reply_error"."error_msg" IS '完整原始错误文本';
COMMENT ON COLUMN "chat_ai_reply_error"."robot_id" IS '应用ID';
COMMENT ON COLUMN "chat_ai_reply_error"."robot_name" IS '错误发生时的应用名称';
COMMENT ON COLUMN "chat_ai_reply_error"."application_type" IS '应用类型';
COMMENT ON COLUMN "chat_ai_reply_error"."openid" IS '访客标识';
COMMENT ON COLUMN "chat_ai_reply_error"."dialogue_id" IS '对话ID';
COMMENT ON COLUMN "chat_ai_reply_error"."session_id" IS '会话ID';
COMMENT ON COLUMN "chat_ai_reply_error"."customer_message_id" IS '用户消息ID';
COMMENT ON COLUMN "chat_ai_reply_error"."create_time" IS '发生时间，Unix秒';

-- +goose Down

DROP TABLE IF EXISTS "chat_ai_reply_error";
