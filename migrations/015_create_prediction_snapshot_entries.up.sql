CREATE TABLE prediction_snapshot_entries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    snapshot_id UUID NOT NULL REFERENCES prediction_snapshots(id) ON DELETE CASCADE,
    prediction_id UUID REFERENCES predictions(id) ON DELETE SET NULL,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    participant_name TEXT NOT NULL,
    has_prediction BOOLEAN NOT NULL DEFAULT false,
    home_score INT CHECK (home_score >= 0),
    away_score INT CHECK (away_score >= 0),
    outcome TEXT CHECK (outcome IN ('home', 'draw', 'away')),
    predicted_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ,
    CHECK (
        (
            has_prediction = true
            AND outcome IS NOT NULL
            AND predicted_at IS NOT NULL
            AND updated_at IS NOT NULL
            AND (
                (home_score IS NOT NULL AND away_score IS NOT NULL)
                OR (home_score IS NULL AND away_score IS NULL)
            )
        )
        OR (
            has_prediction = false
            AND prediction_id IS NULL
            AND home_score IS NULL
            AND away_score IS NULL
            AND outcome IS NULL
            AND predicted_at IS NULL
            AND updated_at IS NULL
        )
    ),
    UNIQUE (snapshot_id, user_id)
);
