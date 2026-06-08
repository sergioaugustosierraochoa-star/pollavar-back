CREATE TABLE advancement_rules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tournament_id UUID NOT NULL REFERENCES tournaments(id) ON DELETE CASCADE,
    from_stage_id UUID REFERENCES stages(id) ON DELETE CASCADE,
    to_stage_id UUID REFERENCES stages(id) ON DELETE CASCADE,
    rule_type TEXT NOT NULL CHECK (rule_type IN ('top_n_per_group', 'best_group_rank', 'ranking_top_n', 'match_winner', 'match_loser', 'bye')),
    rank INT CHECK (rank IS NULL OR rank > 0),
    qualifiers INT CHECK (qualifiers IS NULL OR qualifiers > 0),
    source_rank INT CHECK (source_rank IS NULL OR source_rank > 0),
    source_match_id UUID REFERENCES matches(id) ON DELETE CASCADE,
    target_match_id UUID REFERENCES matches(id) ON DELETE CASCADE,
    target_slot TEXT CHECK (target_slot IS NULL OR target_slot IN ('home', 'away')),
    priority INT NOT NULL DEFAULT 0,
    label TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_advancement_rules_tournament ON advancement_rules(tournament_id, priority, rule_type);
CREATE INDEX idx_advancement_rules_from_stage ON advancement_rules(from_stage_id);
CREATE INDEX idx_advancement_rules_to_stage ON advancement_rules(to_stage_id);
CREATE INDEX idx_advancement_rules_source_match ON advancement_rules(source_match_id);
