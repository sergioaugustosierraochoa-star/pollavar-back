CREATE TABLE global_prediction_aliases (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pool_id UUID NOT NULL REFERENCES pools(id) ON DELETE CASCADE,
    definition_id UUID NOT NULL REFERENCES global_prediction_definitions(id) ON DELETE CASCADE,
    code TEXT NOT NULL,
    alias_text TEXT NOT NULL,
    alias_key TEXT NOT NULL,
    target_text TEXT NOT NULL,
    target_key TEXT NOT NULL,
    created_by UUID REFERENCES users(id),
    updated_by UUID REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (pool_id, definition_id, target_key, alias_key)
);

CREATE INDEX idx_global_prediction_aliases_definition
ON global_prediction_aliases(pool_id, definition_id, target_key);
