-- +goose Up

ALTER TABLE "public"."chat_ai_robot" ADD COLUMN "recall_group_info_switch" bool NOT NULL DEFAULT false;
COMMENT ON COLUMN "public"."chat_ai_robot"."recall_group_info_switch" IS '召回分段中拼接所属分组信息';
