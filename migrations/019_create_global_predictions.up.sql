CREATE TABLE global_predictions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pool_id UUID NOT NULL REFERENCES pools(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    definition_id UUID NOT NULL REFERENCES global_prediction_definitions(id) ON DELETE CASCADE,
    code TEXT NOT NULL,
    value_type TEXT NOT NULL CHECK (value_type IN ('team', 'player', 'text', 'number', 'number_range', 'boolean')),
    value_text TEXT,
    value_number INT,
    range_min INT,
    range_max INT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (pool_id, user_id, definition_id),
    CHECK (
        (value_type IN ('team', 'player', 'text') AND value_text IS NOT NULL AND value_number IS NULL AND range_min IS NULL AND range_max IS NULL)
        OR (value_type = 'number' AND value_text IS NULL AND value_number IS NOT NULL AND value_number >= 0 AND range_min IS NULL AND range_max IS NULL)
        OR (value_type = 'boolean' AND value_text IS NULL AND value_number IN (0, 1) AND range_min IS NULL AND range_max IS NULL)
        OR (value_type = 'number_range' AND value_text IS NULL AND value_number IS NULL AND range_min IS NOT NULL AND range_min >= 0 AND range_max IS NOT NULL AND range_max >= range_min)
    )
);

CREATE INDEX idx_global_predictions_pool_user
ON global_predictions(pool_id, user_id);

CREATE INDEX idx_global_predictions_pool_definition
ON global_predictions(pool_id, definition_id);
