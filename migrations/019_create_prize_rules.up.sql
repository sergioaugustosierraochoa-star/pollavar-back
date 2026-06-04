CREATE TABLE prize_rules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pool_id UUID NOT NULL REFERENCES pools(id) ON DELETE CASCADE,
    prize_type TEXT NOT NULL DEFAULT 'ranking' CHECK (prize_type = 'ranking'),
    position INT NOT NULL CHECK (position BETWEEN 1 AND 20),
    percentage NUMERIC(6, 3) NOT NULL CHECK (percentage > 0 AND percentage <= 100),
    fixed_amount_cents BIGINT CHECK (fixed_amount_cents IS NULL OR fixed_amount_cents >= 0),
    currency TEXT NOT NULL DEFAULT 'COP',
    description TEXT NOT NULL CHECK (length(btrim(description)) > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT prize_rules_ranking_fixed_amount_empty CHECK (
        prize_type <> 'ranking' OR fixed_amount_cents IS NULL
    ),
    CONSTRAINT prize_rules_unique_pool_type_position UNIQUE (pool_id, prize_type, position)
);
