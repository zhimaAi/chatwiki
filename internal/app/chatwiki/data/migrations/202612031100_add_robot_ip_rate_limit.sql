-- +goose Up

ALTER TABLE "public"."chat_ai_robot_rate_limit_conf"
    ADD COLUMN "ip_switch_status" int2 NOT NULL DEFAULT 0,
    ADD COLUMN "ip_five_minute_limit" int8 NOT NULL DEFAULT 10,
    ADD COLUMN "ip_five_minute_reply_type" int2 NOT NULL DEFAULT 1,
    ADD COLUMN "ip_five_minute_reply_content" text NOT NULL DEFAULT '',
    ADD COLUMN "ip_daily_limit" int8 NOT NULL DEFAULT 100,
    ADD COLUMN "ip_daily_reply_type" int2 NOT NULL DEFAULT 0,
    ADD COLUMN "ip_daily_reply_content" text NOT NULL DEFAULT '';

COMMENT ON COLUMN "public"."chat_ai_robot_rate_limit_conf"."ip_switch_status" IS 'IP限流开关:0关,1开';
COMMENT ON COLUMN "public"."chat_ai_robot_rate_limit_conf"."ip_five_minute_limit" IS '同一IP 5分钟消息上限';
COMMENT ON COLUMN "public"."chat_ai_robot_rate_limit_conf"."ip_five_minute_reply_type" IS 'IP 5分钟限流处理:0不回复,1回复指定文案';
COMMENT ON COLUMN "public"."chat_ai_robot_rate_limit_conf"."ip_five_minute_reply_content" IS 'IP 5分钟限流回复文案';
COMMENT ON COLUMN "public"."chat_ai_robot_rate_limit_conf"."ip_daily_limit" IS '同一IP自然日消息上限';
COMMENT ON COLUMN "public"."chat_ai_robot_rate_limit_conf"."ip_daily_reply_type" IS 'IP天级限流处理:0不回复,1回复指定文案';
COMMENT ON COLUMN "public"."chat_ai_robot_rate_limit_conf"."ip_daily_reply_content" IS 'IP天级限流回复文案';

-- +goose Down

ALTER TABLE "public"."chat_ai_robot_rate_limit_conf"
    DROP COLUMN "ip_switch_status",
    DROP COLUMN "ip_five_minute_limit",
    DROP COLUMN "ip_five_minute_reply_type",
    DROP COLUMN "ip_five_minute_reply_content",
    DROP COLUMN "ip_daily_limit",
    DROP COLUMN "ip_daily_reply_type",
    DROP COLUMN "ip_daily_reply_content";
