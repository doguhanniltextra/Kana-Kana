-- +goose Up
CREATE TABLE dict_entries (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    surface      TEXT NOT NULL,
    reading_kana TEXT NOT NULL,
    reading_roma TEXT NOT NULL,
    pos          TEXT[],
    meanings     TEXT[] NOT NULL,
    jlpt_level   SMALLINT CHECK (jlpt_level BETWEEN 1 AND 5),
    is_common    BOOLEAN NOT NULL DEFAULT false,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_dict_jlpt ON dict_entries(jlpt_level);
CREATE INDEX idx_dict_surface ON dict_entries USING gin(to_tsvector('simple', surface));

-- +goose Down
DROP TABLE IF EXISTS dict_entries;
