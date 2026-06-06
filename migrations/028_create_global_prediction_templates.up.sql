CREATE TABLE global_prediction_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pool_id UUID NOT NULL REFERENCES pools(id) ON DELETE CASCADE,
    code TEXT NOT NULL,
    label TEXT NOT NULL,
    value_type TEXT NOT NULL CHECK (value_type IN ('team', 'player', 'text', 'number', 'number_range', 'boolean')),
    sport TEXT NOT NULL DEFAULT 'general',
    category TEXT NOT NULL DEFAULT 'general',
    resolution_mode TEXT NOT NULL DEFAULT 'manual',
    enabled BOOLEAN NOT NULL DEFAULT true,
    points_enabled BOOLEAN NOT NULL DEFAULT true,
    prize_enabled BOOLEAN NOT NULL DEFAULT false,
    points INT NOT NULL DEFAULT 0 CHECK (points >= 0 AND points <= 1000),
    sort_order INT NOT NULL DEFAULT 0,
    default_enabled BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (pool_id, code)
);

CREATE INDEX idx_global_prediction_templates_sport
ON global_prediction_templates(pool_id, sport, enabled, sort_order, code);
