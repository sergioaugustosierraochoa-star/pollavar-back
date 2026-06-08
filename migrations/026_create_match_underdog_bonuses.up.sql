CREATE TABLE match_underdog_bonuses (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pool_id UUID NOT NULL REFERENCES pools(id) ON DELETE CASCADE,
    match_id UUID NOT NULL REFERENCES matches(id) ON DELETE CASCADE,
    enabled BOOLEAN NOT NULL DEFAULT false,
    underdog_outcome TEXT CHECK (underdog_outcome IN ('home', 'draw', 'away')),
    source TEXT NOT NULL DEFAULT 'manual',
    home_probability NUMERIC(6, 3) CHECK (home_probability IS NULL OR (home_probability >= 0 AND home_probability <= 100)),
    draw_probability NUMERIC(6, 3) CHECK (draw_probability IS NULL OR (draw_probability >= 0 AND draw_probability <= 100)),
    away_probability NUMERIC(6, 3) CHECK (away_probability IS NULL OR (away_probability >= 0 AND away_probability <= 100)),
    locked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (pool_id, match_id),
    CHECK (
        (enabled = false)
        OR (enabled = true AND underdog_outcome IS NOT NULL)
    )
);

CREATE INDEX idx_match_underdog_bonuses_pool ON match_underdog_bonuses(pool_id);
