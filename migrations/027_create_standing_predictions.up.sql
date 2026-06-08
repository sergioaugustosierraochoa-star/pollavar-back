CREATE TABLE standing_predictions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pool_id UUID NOT NULL REFERENCES pools(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    group_id TEXT NOT NULL,
    team_ids TEXT[] NOT NULL CHECK (cardinality(team_ids) >= 2),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (pool_id, user_id, group_id)
);

CREATE INDEX idx_standing_predictions_pool_user ON standing_predictions(pool_id, user_id);
CREATE INDEX idx_standing_predictions_pool_group ON standing_predictions(pool_id, group_id);
