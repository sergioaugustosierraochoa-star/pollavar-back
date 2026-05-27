CREATE TABLE prize_rules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pool_id UUID NOT NULL REFERENCES pools(id) ON DELETE CASCADE,
    prize_type TEXT NOT NULL DEFAULT 'ranking',
    position INT,
    percentage NUMERIC(6, 3),
    fixed_amount_cents BIGINT,
    currency TEXT NOT NULL DEFAULT 'COP',
    description TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
