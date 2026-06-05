CREATE TABLE global_prediction_definitions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pool_id UUID NOT NULL REFERENCES pools(id) ON DELETE CASCADE,
    code TEXT NOT NULL,
    label TEXT NOT NULL,
    value_type TEXT NOT NULL CHECK (value_type IN ('team', 'player', 'text', 'number', 'number_range')),
    enabled BOOLEAN NOT NULL DEFAULT true,
    points_enabled BOOLEAN NOT NULL DEFAULT true,
    prize_enabled BOOLEAN NOT NULL DEFAULT false,
    points INT NOT NULL DEFAULT 0 CHECK (points >= 0 AND points <= 1000),
    sort_order INT NOT NULL DEFAULT 0,
    closes_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (pool_id, code)
);

CREATE INDEX idx_global_prediction_definitions_pool
ON global_prediction_definitions(pool_id, sort_order, code);
