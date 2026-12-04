-- +goose Up

ALTER TABLE "public"."chat_ai_library_group"
    ADD COLUMN IF NOT EXISTS "parent_id" int4 NOT NULL DEFAULT 0,
    ADD COLUMN "description" varchar(255) NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS "chat_ai_library_group_library_id_group_type_parent_id_idx"
    ON "public"."chat_ai_library_group" ("library_id", "group_type", "parent_id");

COMMENT ON COLUMN "public"."chat_ai_library_group"."parent_id" IS '上级分组ID，0表示一级分组';
COMMENT ON COLUMN "public"."chat_ai_library_group"."description" IS '分组描述';
