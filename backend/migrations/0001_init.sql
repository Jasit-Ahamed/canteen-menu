CREATE TABLE IF NOT EXISTS menu_items (
    id         BIGSERIAL PRIMARY KEY,
    day        TEXT NOT NULL,
    name       TEXT NOT NULL,
    type       TEXT NOT NULL CHECK (type IN ('veg','non-veg')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (day, name)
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
