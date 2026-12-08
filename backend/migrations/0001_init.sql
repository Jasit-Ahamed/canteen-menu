CREATE TABLE IF NOT EXISTS menu_items (
    id         BIGSERIAL PRIMARY KEY,
    meal       TEXT NOT NULL CHECK (meal IN ('breakfast', 'lunch', 'dinner')),
    name       TEXT NOT NULL,
    type       TEXT NOT NULL CHECK (type IN ('veg','non-veg')),
    image_url  TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (meal, name)
);

CREATE TABLE IF NOT EXISTS item_days (
    item_id    BIGINT REFERENCES menu_items(id) ON DELETE CASCADE,
    day        TEXT NOT NULL,
    PRIMARY KEY (item_id, day)
);

CREATE TABLE IF NOT EXISTS users (
    id            BIGSERIAL PRIMARY KEY,
    full_name     TEXT NOT NULL,
    email         TEXT NOT NULL UNIQUE,
    student_id    TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role          TEXT NOT NULL DEFAULT 'student',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
