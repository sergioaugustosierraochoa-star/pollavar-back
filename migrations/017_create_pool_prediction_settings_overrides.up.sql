CREATE TABLE pool_prediction_settings_overrides (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pool_id UUID NOT NULL REFERENCES pools(id) ON DELETE CASCADE,
    scope_type TEXT NOT NULL CHECK (scope_type IN ('stage', 'match')),
    stage_id UUID REFERENCES stages(id) ON DELETE CASCADE,
    match_id UUID REFERENCES matches(id) ON DELETE CASCADE,
    prediction_mode TEXT CHECK (prediction_mode IS NULL OR prediction_mode IN ('score', 'outcome', 'score_with_outcome')),
    match_result_scoring_mode TEXT CHECK (match_result_scoring_mode IS NULL OR match_result_scoring_mode IN ('exclusive', 'cumulative')),
    underdog_bonus_enabled BOOLEAN,
    underdog_bonus_points INT CHECK (underdog_bonus_points IS NULL OR (underdog_bonus_points >= 0 AND underdog_bonus_points <= 1000)),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (
        (scope_type = 'stage' AND stage_id IS NOT NULL AND match_id IS NULL)
        OR (scope_type = 'match' AND match_id IS NOT NULL AND stage_id IS NULL)
    ),
    CHECK (
        prediction_mode IS NOT NULL
        OR match_result_scoring_mode IS NOT NULL
        OR underdog_bonus_enabled IS NOT NULL
        OR underdog_bonus_points IS NOT NULL
    )
);

CREATE UNIQUE INDEX idx_pool_prediction_settings_overrides_stage_unique
    ON pool_prediction_settings_overrides(pool_id, stage_id)
    WHERE scope_type = 'stage';

CREATE UNIQUE INDEX idx_pool_prediction_settings_overrides_match_unique
    ON pool_prediction_settings_overrides(pool_id, match_id)
    WHERE scope_type = 'match';

CREATE INDEX idx_pool_prediction_settings_overrides_pool
    ON pool_prediction_settings_overrides(pool_id);
