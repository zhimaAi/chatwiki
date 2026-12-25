-- +goose Up

CREATE TABLE "public"."chat_ai_robot_release"
(
    "id"             bigserial   PRIMARY KEY,
    "admin_user_id"  int4        NOT NULL,
    "robot_id"       int4        NOT NULL REFERENCES "public"."chat_ai_robot" ("id") ON DELETE CASCADE,
    "version"        varchar(14) NOT NULL,
    "version_desc"   varchar(500) NOT NULL,
    "publisher_id"   int4        NOT NULL,
    "publisher_name" text        NOT NULL,
    "client_ip"      text        NOT NULL,
    "user_agent"     text        NOT NULL,
    "create_time"    int8        NOT NULL,
    "snapshot"       jsonb       NOT NULL,
    UNIQUE ("robot_id", "version")
);

CREATE INDEX ON "public"."chat_ai_robot_release" ("admin_user_id", "robot_id", "id" DESC);

COMMENT ON TABLE "public"."chat_ai_robot_release" IS 'Robot configuration release history';
COMMENT ON COLUMN "public"."chat_ai_robot_release"."snapshot" IS 'Published robot configuration, multilingual settings, and read-only references to linked knowledge bases';

-- +goose Down

DROP TABLE "public"."chat_ai_robot_release";
