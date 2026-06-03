CREATE TABLE pools (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tournament_id UUID NOT NULL REFERENCES tournaments(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    description TEXT,
    invite_code TEXT NOT NULL UNIQUE,
    entry_fee_cents BIGINT NOT NULL DEFAULT 0 CHECK (entry_fee_cents >= 0),
    currency TEXT NOT NULL DEFAULT 'COP',
    collection_responsible_user_id UUID REFERENCES users(id),
    prediction_close_hours_before INT NOT NULL DEFAULT 0 CHECK (prediction_close_hours_before >= 0 AND prediction_close_hours_before <= 720),
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
