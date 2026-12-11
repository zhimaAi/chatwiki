-- +goose Up

-- A QA index can contain a 10000-character question and answer separated by a newline.
ALTER TABLE chat_ai_library_file_data_index
    ALTER COLUMN content TYPE VARCHAR(20001);
