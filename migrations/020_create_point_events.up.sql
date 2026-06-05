CREATE TABLE point_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pool_id UUID NOT NULL REFERENCES pools(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    prediction_id UUID REFERENCES predictions(id) ON DELETE CASCADE,
    standing_prediction_id UUID REFERENCES standing_predictions(id) ON DELETE CASCADE,
    global_prediction_id UUID REFERENCES global_predictions(id) ON DELETE CASCADE,
    rule_code TEXT NOT NULL,
    points INT NOT NULL,
    explanation TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (
        (prediction_id IS NOT NULL AND standing_prediction_id IS NULL AND global_prediction_id IS NULL)
        OR (prediction_id IS NULL AND standing_prediction_id IS NOT NULL AND global_prediction_id IS NULL)
        OR (prediction_id IS NULL AND standing_prediction_id IS NULL AND global_prediction_id IS NOT NULL)
    )
);

CREATE INDEX idx_point_events_pool_user ON point_events(pool_id, user_id);
CREATE UNIQUE INDEX idx_point_events_pool_prediction_rule
ON point_events(pool_id, prediction_id, rule_code)
WHERE prediction_id IS NOT NULL;
CREATE UNIQUE INDEX idx_point_events_pool_standing_prediction_rule
ON point_events(pool_id, standing_prediction_id, rule_code)
WHERE standing_prediction_id IS NOT NULL;
CREATE UNIQUE INDEX idx_point_events_pool_global_prediction_rule
ON point_events(pool_id, global_prediction_id, rule_code)
WHERE global_prediction_id IS NOT NULL;
