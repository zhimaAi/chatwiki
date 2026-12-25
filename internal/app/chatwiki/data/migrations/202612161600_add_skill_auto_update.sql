-- +goose Up
ALTER TABLE "public"."chat_ai_web_to_skill_task"
    ADD COLUMN "auto_update_type" smallint NOT NULL DEFAULT 0,
    ADD COLUMN "auto_update_days" text NOT NULL DEFAULT '[]',
    ADD COLUMN "last_update_time" int4 NOT NULL DEFAULT 0;
COMMENT ON COLUMN "public"."chat_ai_web_to_skill_task"."auto_update_type" IS 'Auto-update schedule (0 off, 1 daily, 2 weekly, 3 monthly)';
COMMENT ON COLUMN "public"."chat_ai_web_to_skill_task"."auto_update_days" IS 'JSON array of weekdays (1 Monday to 7 Sunday) or days of the month (1 to 31)';
COMMENT ON COLUMN "public"."chat_ai_web_to_skill_task"."last_update_time" IS 'Timestamp of the last successful manual or scheduled update';
CREATE INDEX "idx_web_to_skill_auto_update" ON "public"."chat_ai_web_to_skill_task" ("id") WHERE "auto_update_type" > 0 AND "file_url" <> '';

-- +goose Down
DROP INDEX IF EXISTS "public"."idx_web_to_skill_auto_update";
ALTER TABLE "public"."chat_ai_web_to_skill_task"
    DROP COLUMN IF EXISTS "last_update_time",
    DROP COLUMN IF EXISTS "auto_update_days",
    DROP COLUMN IF EXISTS "auto_update_type";
