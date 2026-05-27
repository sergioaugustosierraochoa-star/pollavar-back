CREATE TABLE tournament_teams (
    tournament_id UUID NOT NULL REFERENCES tournaments(id) ON DELETE CASCADE,
    team_id UUID NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    seed_label TEXT,
    PRIMARY KEY (tournament_id, team_id)
);
