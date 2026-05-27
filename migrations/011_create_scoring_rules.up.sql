CREATE TABLE scoring_rules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pool_id UUID NOT NULL REFERENCES pools(id) ON DELETE CASCADE,
    code TEXT NOT NULL,
    points INT NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT true,
    UNIQUE (pool_id, code)
);
