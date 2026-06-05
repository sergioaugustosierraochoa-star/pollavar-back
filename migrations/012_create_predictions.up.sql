CREATE TABLE predictions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pool_id UUID NOT NULL REFERENCES pools(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    match_id UUID NOT NULL REFERENCES matches(id) ON DELETE CASCADE,
    home_score INT CHECK (home_score >= 0),
    away_score INT CHECK (away_score >= 0),
    outcome TEXT NOT NULL CHECK (outcome IN ('home', 'draw', 'away')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (
        (home_score IS NOT NULL AND away_score IS NOT NULL)
        OR (home_score IS NULL AND away_score IS NULL)
    ),
    UNIQUE (pool_id, user_id, match_id)
);

CREATE INDEX idx_predictions_pool_user ON predictions(pool_id, user_id);
