CREATE TABLE pool_ranking_manual_tiebreakers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pool_id UUID NOT NULL REFERENCES pools(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    priority INTEGER NOT NULL CHECK (priority > 0),
    reason TEXT NOT NULL,
    updated_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (pool_id, user_id),
    UNIQUE (pool_id, priority)
);

CREATE INDEX idx_pool_ranking_manual_tiebreakers_pool_priority
    ON pool_ranking_manual_tiebreakers (pool_id, priority);
