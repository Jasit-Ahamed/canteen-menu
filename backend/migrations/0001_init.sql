CREATE TABLE IF NOT EXISTS menu_items (
    id         BIGSERIAL PRIMARY KEY,
    day        TEXT NOT NULL,
    meal       TEXT NOT NULL DEFAULT 'breakfast',
    name       TEXT NOT NULL,
    type       TEXT NOT NULL CHECK (type IN ('veg','non-veg')),
    image_url  TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE menu_items DROP CONSTRAINT IF EXISTS menu_items_day_name_key;
CREATE UNIQUE INDEX IF NOT EXISTS menu_items_day_meal_name_key
    ON menu_items (day, meal, name);

CREATE TABLE IF NOT EXISTS users (
    id            BIGSERIAL PRIMARY KEY,
    full_name     TEXT NOT NULL,
    email         TEXT NOT NULL UNIQUE,
    student_id    TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role          TEXT NOT NULL DEFAULT 'student',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
