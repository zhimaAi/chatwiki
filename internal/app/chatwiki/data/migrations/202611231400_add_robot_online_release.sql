-- +goose Up

ALTER TABLE "public"."chat_ai_robot"
    ADD COLUMN "online_release_id" bigint;

UPDATE "public"."chat_ai_robot" AS robot
SET "online_release_id" = latest.id
FROM (
    SELECT DISTINCT ON (admin_user_id, robot_id) robot_id, admin_user_id, id
    FROM "public"."chat_ai_robot_release"
    ORDER BY admin_user_id, robot_id, id DESC
) AS latest
WHERE robot.id = latest.robot_id AND robot.admin_user_id = latest.admin_user_id;

COMMENT ON COLUMN "public"."chat_ai_robot"."online_release_id" IS 'Current live configuration version. NULL for legacy configurations without a release record.';

-- +goose Down

ALTER TABLE "public"."chat_ai_robot" DROP COLUMN "online_release_id";
