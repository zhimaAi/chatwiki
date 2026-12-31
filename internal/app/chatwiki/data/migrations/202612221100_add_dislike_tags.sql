-- +goose Up

ALTER TABLE "public"."chat_ai_robot"
    ADD COLUMN "feedback_tags" text NOT NULL DEFAULT '[]';
COMMENT ON COLUMN "public"."chat_ai_robot"."feedback_tags" IS 'Dislike feedback tags (JSON)';

ALTER TABLE "public"."message_feedback"
    ADD COLUMN "tags" text NOT NULL DEFAULT '[]';
COMMENT ON COLUMN "public"."message_feedback"."tags" IS 'Dislike feedback tags (JSON)';

-- +goose Down

ALTER TABLE "public"."message_feedback" DROP COLUMN "tags";
ALTER TABLE "public"."chat_ai_robot" DROP COLUMN "feedback_tags";
