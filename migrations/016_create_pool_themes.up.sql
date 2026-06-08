CREATE TABLE pool_themes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pool_id UUID NOT NULL REFERENCES pools(id) ON DELETE CASCADE,
    display_name TEXT NOT NULL,
    logo_url TEXT,
    banner_url TEXT,
    mascot_url TEXT,
    primary_color TEXT NOT NULL DEFAULT '#0F766E',
    secondary_color TEXT NOT NULL DEFAULT '#111827',
    accent_color TEXT NOT NULL DEFAULT '#F59E0B',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (pool_id),
    CHECK (primary_color ~ '^#[0-9A-Fa-f]{3}([0-9A-Fa-f]{3})?$'),
    CHECK (secondary_color ~ '^#[0-9A-Fa-f]{3}([0-9A-Fa-f]{3})?$'),
    CHECK (accent_color ~ '^#[0-9A-Fa-f]{3}([0-9A-Fa-f]{3})?$')
);

INSERT INTO pool_themes (
    pool_id,
    display_name,
    primary_color,
    secondary_color,
    accent_color,
    created_at,
    updated_at
)
SELECT
    id,
    name,
    '#0F766E',
    '#111827',
    '#F59E0B',
    created_at,
    updated_at
FROM pools
ON CONFLICT (pool_id) DO NOTHING;
