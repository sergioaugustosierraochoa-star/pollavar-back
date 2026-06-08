CREATE TABLE pool_ranking_tiebreakers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pool_id UUID NOT NULL REFERENCES pools(id) ON DELETE CASCADE,
    code TEXT NOT NULL CHECK (code IN ('exact_score', 'match_result', 'group_position_exact', 'underdog_bonus', 'global_points', 'total_event_count')),
    priority INTEGER NOT NULL CHECK (priority > 0),
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (pool_id, code),
    UNIQUE (pool_id, priority)
);

CREATE INDEX idx_pool_ranking_tiebreakers_pool_priority
ON pool_ranking_tiebreakers(pool_id, priority);
