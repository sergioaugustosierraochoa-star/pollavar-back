CREATE TABLE point_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pool_id UUID NOT NULL REFERENCES pools(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    prediction_id UUID REFERENCES predictions(id) ON DELETE CASCADE,
    rule_code TEXT NOT NULL,
    points INT NOT NULL,
    explanation TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_point_events_pool_user ON point_events(pool_id, user_id);
CREATE UNIQUE INDEX idx_point_events_pool_prediction_rule
ON point_events(pool_id, prediction_id, rule_code)
WHERE prediction_id IS NOT NULL;
