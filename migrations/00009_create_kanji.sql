-- +goose Up
CREATE TABLE kanji (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    character    CHAR(1) UNIQUE NOT NULL,
    meanings     TEXT[] NOT NULL,
    on_readings  TEXT[],
    kun_readings TEXT[],
    jlpt_level   SMALLINT CHECK (jlpt_level BETWEEN 1 AND 5),
    stroke_count SMALLINT,
    grade        SMALLINT
);

-- +goose Down
DROP TABLE IF EXISTS kanji;
