CREATE TABLE teams (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL UNIQUE,
    short_name TEXT NOT NULL,
    country_code TEXT,
    logo_url TEXT,
    primary_color TEXT,
    secondary_color TEXT,
    kind TEXT NOT NULL DEFAULT 'national_team' CHECK (kind IN ('national_team', 'club', 'custom')),
    CHECK (primary_color IS NULL OR primary_color ~ '^#[0-9A-Fa-f]{6}$'),
    CHECK (secondary_color IS NULL OR secondary_color ~ '^#[0-9A-Fa-f]{6}$'),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
