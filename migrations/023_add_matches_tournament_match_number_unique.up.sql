CREATE UNIQUE INDEX idx_matches_tournament_match_number_unique
ON matches(tournament_id, match_number);
