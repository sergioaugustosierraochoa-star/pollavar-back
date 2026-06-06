CREATE TABLE global_prediction_definitions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pool_id UUID NOT NULL REFERENCES pools(id) ON DELETE CASCADE,
    code TEXT NOT NULL,
    label TEXT NOT NULL,
    value_type TEXT NOT NULL CHECK (value_type IN ('team', 'player', 'text', 'number', 'number_range', 'boolean')),
    enabled BOOLEAN NOT NULL DEFAULT true,
    points_enabled BOOLEAN NOT NULL DEFAULT true,
    prize_enabled BOOLEAN NOT NULL DEFAULT false,
    prize_type TEXT NOT NULL DEFAULT 'none' CHECK (prize_type IN ('none', 'fixed', 'percentage')),
    prize_fixed_amount_cents BIGINT NOT NULL DEFAULT 0 CHECK (prize_fixed_amount_cents >= 0),
    prize_percentage NUMERIC(6, 3) NOT NULL DEFAULT 0 CHECK (prize_percentage >= 0 AND prize_percentage <= 100),
    prize_share_policy TEXT NOT NULL DEFAULT 'split_equal' CHECK (prize_share_policy IN ('split_equal')),
    points INT NOT NULL DEFAULT 0 CHECK (points >= 0 AND points <= 1000),
    sort_order INT NOT NULL DEFAULT 0,
    closes_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT global_prediction_definitions_prize_config CHECK (
        (
            prize_enabled = false
            AND prize_type = 'none'
            AND prize_fixed_amount_cents = 0
            AND prize_percentage = 0
        )
        OR (
            prize_enabled = true
            AND prize_type = 'fixed'
            AND prize_fixed_amount_cents > 0
            AND prize_percentage = 0
        )
        OR (
            prize_enabled = true
            AND prize_type = 'percentage'
            AND prize_fixed_amount_cents = 0
            AND prize_percentage > 0
        )
    ),
    UNIQUE (pool_id, code)
);

CREATE INDEX idx_global_prediction_definitions_pool
ON global_prediction_definitions(pool_id, sort_order, code);
