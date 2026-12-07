CREATE TABLE IF NOT EXISTS menu_items (
    id         BIGSERIAL PRIMARY KEY,
    day        TEXT NOT NULL,
    name       TEXT NOT NULL,
    type       TEXT NOT NULL CHECK (type IN ('veg','non-veg')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (day, name)
);
