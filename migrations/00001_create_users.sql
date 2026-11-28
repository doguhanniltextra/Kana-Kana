-- +goose Up
CREATE TABLE users (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email           VARCHAR(320) UNIQUE NOT NULL,
    display_name    VARCHAR(100) NOT NULL,
    avatar_url      TEXT,
    timezone        VARCHAR(64) NOT NULL DEFAULT 'UTC',
    target_jlpt     SMALLINT CHECK (target_jlpt BETWEEN 1 AND 5),
    daily_new_cards INT NOT NULL DEFAULT 20 CHECK (daily_new_cards BETWEEN 1 AND 200),
    notify_enabled  BOOLEAN NOT NULL DEFAULT false,
    notify_hour     SMALLINT NOT NULL DEFAULT 20 CHECK (notify_hour BETWEEN 0 AND 23),
    fcm_token       TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- +goose Down
DROP TABLE IF EXISTS users;
