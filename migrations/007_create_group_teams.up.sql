CREATE TABLE group_teams (
    group_id UUID NOT NULL REFERENCES tournament_groups(id) ON DELETE CASCADE,
    team_id UUID NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    position_label TEXT NOT NULL,
    PRIMARY KEY (group_id, team_id)
);
