-- +goose Up
CREATE TABLE card_states (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    card_id     UUID NOT NULL REFERENCES cards(id) ON DELETE CASCADE,
    stability   DOUBLE PRECISION NOT NULL DEFAULT 0,
    difficulty  DOUBLE PRECISION NOT NULL DEFAULT 5,
    state       SMALLINT NOT NULL DEFAULT 0 CHECK (state BETWEEN 0 AND 3),
    due_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    reps        INT NOT NULL DEFAULT 0,
    lapses      INT NOT NULL DEFAULT 0,
    last_review TIMESTAMPTZ,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, card_id)
);

CREATE INDEX idx_card_states_due ON card_states(user_id, due_at) WHERE state > 0;

-- +goose Down
DROP TABLE IF EXISTS card_states;
