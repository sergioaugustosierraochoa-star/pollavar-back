CREATE TABLE teams (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL UNIQUE,
    short_name TEXT NOT NULL,
    country_code TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
