-- +goose Up
CREATE TABLE user_stats (
    user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    current_streak INT NOT NULL DEFAULT 0,
    last_review_at TIMESTAMPTZ,
    total_xp INT NOT NULL DEFAULT 0
);

-- +goose Down
DROP TABLE IF EXISTS user_stats;
