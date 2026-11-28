-- +goose Up
CREATE TABLE notification_log (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    sent_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    type VARCHAR(32) NOT NULL DEFAULT 'review_reminder'
);

CREATE INDEX idx_notification_log_user_sent_at ON notification_log(user_id, sent_at);

-- +goose Down
DROP TABLE IF EXISTS notification_log;
