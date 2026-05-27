CREATE TABLE prediction_snapshots (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pool_id UUID NOT NULL REFERENCES pools(id) ON DELETE CASCADE,
    match_id UUID NOT NULL REFERENCES matches(id) ON DELETE CASCADE,
    generated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    row_count INT NOT NULL DEFAULT 0 CHECK (row_count >= 0),
    checksum TEXT,
    UNIQUE (pool_id, match_id)
);

CREATE INDEX idx_prediction_snapshots_pool_match ON prediction_snapshots(pool_id, match_id);
