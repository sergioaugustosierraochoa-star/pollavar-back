CREATE TABLE official_standings (
    pool_id UUID NOT NULL REFERENCES pools(id) ON DELETE CASCADE,
    tournament_id UUID NOT NULL REFERENCES tournaments(id) ON DELETE CASCADE,
    stage_id UUID NOT NULL REFERENCES stages(id) ON DELETE CASCADE,
    group_id UUID REFERENCES tournament_groups(id) ON DELETE CASCADE,
    team_id UUID NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    position INT NOT NULL CHECK (position > 0),
    reason TEXT NOT NULL DEFAULT '',
    updated_by UUID REFERENCES users(id),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (pool_id, stage_id, group_id, position),
    UNIQUE (pool_id, stage_id, group_id, team_id)
);

CREATE INDEX idx_official_standings_scope
ON official_standings(pool_id, stage_id, group_id, position);
