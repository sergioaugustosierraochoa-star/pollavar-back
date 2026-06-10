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
    prediction_mode TEXT NOT NULL DEFAULT 'score_with_outcome' CHECK (prediction_mode IN ('score', 'outcome', 'score_with_outcome')),
    match_result_scoring_mode TEXT NOT NULL DEFAULT 'exclusive' CHECK (match_result_scoring_mode IN ('exclusive', 'cumulative')),
    ranking_tie_policy TEXT NOT NULL DEFAULT 'split_equal' CHECK (ranking_tie_policy IN ('split_equal', 'automatic', 'manual')),
    prize_pool_percentage NUMERIC(6,3) NOT NULL DEFAULT 100 CHECK (prize_pool_percentage > 0 AND prize_pool_percentage <= 100),
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
