CREATE TABLE password_resets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    used_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (token_hash <> ''),
    CHECK (expires_at > created_at)
);

CREATE INDEX idx_password_resets_user_pending
    ON password_resets (user_id, expires_at)
    WHERE used_at IS NULL;
