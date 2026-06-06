CREATE TABLE matches (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tournament_id UUID NOT NULL REFERENCES tournaments(id) ON DELETE CASCADE,
    stage_id UUID NOT NULL REFERENCES stages(id) ON DELETE CASCADE,
    group_id UUID REFERENCES tournament_groups(id) ON DELETE SET NULL,
    match_number INT,
    home_team_id UUID REFERENCES teams(id),
    away_team_id UUID REFERENCES teams(id),
    home_slot TEXT,
    away_slot TEXT,
    home_slot_type TEXT CHECK (home_slot_type IS NULL OR home_slot_type IN ('team', 'seed', 'group_position', 'best_group_rank', 'ranking_top_n', 'match_winner', 'match_loser', 'bye', 'placeholder')),
    home_slot_source_id TEXT,
    home_slot_rank INT CHECK (home_slot_rank IS NULL OR home_slot_rank > 0),
    away_slot_type TEXT CHECK (away_slot_type IS NULL OR away_slot_type IN ('team', 'seed', 'group_position', 'best_group_rank', 'ranking_top_n', 'match_winner', 'match_loser', 'bye', 'placeholder')),
    away_slot_source_id TEXT,
    away_slot_rank INT CHECK (away_slot_rank IS NULL OR away_slot_rank > 0),
    starts_at TIMESTAMPTZ,
    venue TEXT,
    status TEXT NOT NULL DEFAULT 'scheduled',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_matches_tournament ON matches(tournament_id);
CREATE UNIQUE INDEX idx_matches_tournament_match_number_unique ON matches(tournament_id, match_number);
