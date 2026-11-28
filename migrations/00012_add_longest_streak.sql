-- +goose Up
ALTER TABLE user_stats ADD COLUMN longest_streak INT NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE user_stats DROP COLUMN IF EXISTS longest_streak;
