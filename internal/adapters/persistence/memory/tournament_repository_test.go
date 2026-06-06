package memory

import (
	"context"
	"errors"
	"testing"
	"time"

	"pollavar-back/internal/core/domain"
)

func TestTournamentRepositoryListReturnsClone(t *testing.T) {
	repository := NewTournamentRepository()

	tournaments, err := repository.List(context.Background())
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if len(tournaments) != 1 {
		t.Fatalf("List returned %d tournaments", len(tournaments))
	}
	if len(tournaments[0].Matches) != 0 {
		t.Fatalf("List returned %d matches, want none", len(tournaments[0].Matches))
	}
	if len(tournaments[0].AdvancementRules) != 0 {
		t.Fatalf("List returned %d advancement rules, want none", len(tournaments[0].AdvancementRules))
	}

	tournaments[0].Name = "mutated"
	tournaments[0].Groups[0].Teams[0].Name = "mutated team"
	again, err := repository.List(context.Background())
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if again[0].Name == "mutated" {
		t.Fatal("List should return a clone")
	}
	if again[0].Groups[0].Teams[0].Name == "mutated team" {
		t.Fatal("List should return cloned nested groups and teams")
	}
}

func TestTournamentRepositoryListReturnsContextError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := NewTournamentRepository().List(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("List should return context error, got %v", err)
	}
}

func TestTournamentRepositoryGetBySlug(t *testing.T) {
	repository := NewTournamentRepository()
	tournament, err := repository.GetBySlug(context.Background(), "fifa-world-cup-2026")
	if err != nil {
		t.Fatalf("GetBySlug returned error: %v", err)
	}
	if tournament.ID != "fifa-world-cup-2026" || len(tournament.Groups) != 12 {
		t.Fatalf("GetBySlug returned unexpected tournament: %#v", tournament)
	}
	if tournament.ThemeTemplate.PrimaryColor != "#007A3D" || tournament.ThemeTemplate.AccentColor != "#C8A45D" {
		t.Fatalf("GetBySlug returned unexpected theme template: %#v", tournament.ThemeTemplate)
	}
	if len(tournament.Matches) != 72 {
		t.Fatalf("len(tournament.Matches) = %d, want 72", len(tournament.Matches))
	}
	if len(tournament.AdvancementRules) != 2 {
		t.Fatalf("len(tournament.AdvancementRules) = %d, want 2", len(tournament.AdvancementRules))
	}
	firstMatch := tournament.Matches[0]
	if firstMatch.MatchNumber != 1 || firstMatch.HomeTeam.ShortName != "MEX" || firstMatch.AwayTeam.ShortName != "RSA" {
		t.Fatalf("unexpected first match: %#v", firstMatch)
	}
	wantStart := time.Date(2026, time.June, 11, 19, 0, 0, 0, time.UTC)
	if !firstMatch.StartsAt.Equal(wantStart) || firstMatch.Venue != "Mexico City Stadium" {
		t.Fatalf("unexpected first match schedule: %#v", firstMatch)
	}
	if tournament.Groups[5].Teams[2].ShortName != "SWE" || tournament.Groups[8].Teams[2].ShortName != "IRQ" || tournament.Groups[10].Teams[1].ShortName != "COD" {
		t.Fatalf("group seed order is not aligned with final draw: %#v", tournament.Groups)
	}

	tournament.Matches[0].Venue = "mutated venue"
	tournament.AdvancementRules[0].Label = "mutated rule"
	again, err := repository.GetBySlug(context.Background(), "fifa-world-cup-2026")
	if err != nil {
		t.Fatalf("GetBySlug returned error: %v", err)
	}
	if again.Matches[0].Venue == "mutated venue" {
		t.Fatal("GetBySlug should return cloned matches")
	}
	if again.AdvancementRules[0].Label == "mutated rule" {
		t.Fatal("GetBySlug should return cloned advancement rules")
	}
}

func TestTournamentRepositoryGetBySlugErrors(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	repository := NewTournamentRepository()
	if _, err := repository.GetBySlug(ctx, "fifa-world-cup-2026"); !errors.Is(err, context.Canceled) {
		t.Fatalf("GetBySlug should return context error, got %v", err)
	}
	if _, err := repository.GetBySlug(context.Background(), "missing"); !errors.Is(err, domain.ErrTournamentNotFound) {
		t.Fatalf("GetBySlug should return not found, got %v", err)
	}
}

func TestTournamentRepositorySaveGeneratedBracket(t *testing.T) {
	repository := NewTournamentRepository()
	matches := []domain.Match{{
		ID:             "round-1-match-1",
		TournamentID:   "fifa-world-cup-2026",
		StageID:        "round-1",
		StageName:      "Round 1",
		StageType:      domain.StageTypeKnockout,
		StageRoundSize: 2,
		MatchNumber:    73,
		HomeSlot:       "Seed #1",
		AwaySlot:       "Seed #2",
		Status:         "scheduled",
	}}
	rules := []domain.AdvancementRule{{
		ID:            "rule-1",
		TournamentID:  "fifa-world-cup-2026",
		RuleType:      domain.AdvancementRuleMatchWinner,
		SourceMatchID: "source-1",
		TargetMatchID: "round-1-match-1",
		TargetSlot:    "home",
		Priority:      1,
		Label:         "Ganador partido 1",
	}}

	savedMatches, savedRules, err := repository.SaveGeneratedBracket(context.Background(), "fifa-world-cup-2026", matches, rules)
	if err != nil {
		t.Fatalf("SaveGeneratedBracket returned error: %v", err)
	}
	if len(savedMatches) != 1 || len(savedRules) != 1 {
		t.Fatalf("SaveGeneratedBracket returned unexpected data: %#v %#v", savedMatches, savedRules)
	}

	savedMatches[0].Venue = "mutated"
	savedRules[0].Label = "mutated"
	tournament, err := repository.GetBySlug(context.Background(), "fifa-world-cup-2026")
	if err != nil {
		t.Fatalf("GetBySlug returned error: %v", err)
	}
	if len(tournament.Matches) != 73 || tournament.Matches[72].Venue == "mutated" {
		t.Fatalf("stored matches should include a clone of generated match: %#v", tournament.Matches[72])
	}
	if len(tournament.AdvancementRules) != 3 || tournament.AdvancementRules[2].Label == "mutated" {
		t.Fatalf("stored rules should include a clone of generated rule: %#v", tournament.AdvancementRules[2])
	}
}

func TestTournamentRepositoryUpdateMatchSlotOverrideMovesTeamAndLeavesHole(t *testing.T) {
	repository := NewTournamentRepository()
	_, _, err := repository.SaveGeneratedBracket(context.Background(), "fifa-world-cup-2026", []domain.Match{
		{
			ID:             "semi-1",
			TournamentID:   "fifa-world-cup-2026",
			StageID:        "semifinals",
			StageName:      "Semifinals",
			StageType:      domain.StageTypeKnockout,
			StageRoundSize: 4,
			MatchNumber:    101,
			HomeTeam:       domain.Team{ID: "MEX", Name: "Mexico"},
			AwayTeam:       domain.Team{ID: "CAN", Name: "Canada"},
			Status:         "scheduled",
		},
		{
			ID:             "semi-2",
			TournamentID:   "fifa-world-cup-2026",
			StageID:        "semifinals",
			StageName:      "Semifinals",
			StageType:      domain.StageTypeKnockout,
			StageRoundSize: 4,
			MatchNumber:    102,
			HomeTeam:       domain.Team{ID: "USA", Name: "USA"},
			AwayTeam:       domain.Team{ID: "JPN", Name: "Japan"},
			Status:         "scheduled",
		},
	}, nil)
	if err != nil {
		t.Fatalf("SaveGeneratedBracket returned error: %v", err)
	}

	tournament, err := repository.UpdateMatchSlotOverride(context.Background(), domain.MatchSlotOverride{
		TournamentID: "fifa-world-cup-2026",
		MatchID:      "semi-2",
		HomeTeamID:   "MEX",
		AwayTeamID:   "JPN",
		ActorUserID:  "admin-id",
		Reason:       "manual bracket correction",
	})
	if err != nil {
		t.Fatalf("UpdateMatchSlotOverride returned error: %v", err)
	}

	matches := matchesByID(tournament.Matches)
	if matches["semi-1"].HomeTeam.ID != "" {
		t.Fatalf("semi-1 home team should be empty after move: %#v", matches["semi-1"].HomeTeam)
	}
	if matches["semi-2"].HomeTeam.ID != "MEX" || matches["semi-2"].AwayTeam.ID != "JPN" {
		t.Fatalf("semi-2 teams were not updated: %#v", matches["semi-2"])
	}
}

func TestTournamentRepositoryUpdateMatchSlotOverrideRejectsUnknownTeamWithoutMutation(t *testing.T) {
	repository := NewTournamentRepository()
	_, _, err := repository.SaveGeneratedBracket(context.Background(), "fifa-world-cup-2026", []domain.Match{{
		ID:             "semi-1",
		TournamentID:   "fifa-world-cup-2026",
		StageID:        "semifinals",
		StageName:      "Semifinals",
		StageType:      domain.StageTypeKnockout,
		StageRoundSize: 4,
		MatchNumber:    101,
		HomeTeam:       domain.Team{ID: "MEX", Name: "Mexico"},
		AwayTeam:       domain.Team{ID: "CAN", Name: "Canada"},
		Status:         "scheduled",
	}}, nil)
	if err != nil {
		t.Fatalf("SaveGeneratedBracket returned error: %v", err)
	}

	if _, err := repository.UpdateMatchSlotOverride(context.Background(), domain.MatchSlotOverride{
		TournamentID: "fifa-world-cup-2026",
		MatchID:      "semi-1",
		HomeTeamID:   "unknown-team",
		ActorUserID:  "admin-id",
		Reason:       "manual bracket correction",
	}); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("UpdateMatchSlotOverride error = %v, want ErrInvalidInput", err)
	}

	tournament, err := repository.GetByID(context.Background(), "fifa-world-cup-2026")
	if err != nil {
		t.Fatalf("GetByID returned error: %v", err)
	}
	if matchesByID(tournament.Matches)["semi-1"].HomeTeam.ID != "MEX" {
		t.Fatalf("semi-1 should not mutate after invalid override: %#v", matchesByID(tournament.Matches)["semi-1"])
	}
}

func matchesByID(matches []domain.Match) map[string]domain.Match {
	indexed := make(map[string]domain.Match, len(matches))
	for _, match := range matches {
		indexed[match.ID] = match
	}
	return indexed
}

func TestTournamentRepositorySaveGeneratedBracketErrors(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	repository := NewTournamentRepository()
	if _, _, err := repository.SaveGeneratedBracket(ctx, "fifa-world-cup-2026", []domain.Match{{ID: "match-id"}}, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("SaveGeneratedBracket context error = %v", err)
	}
	if _, _, err := repository.SaveGeneratedBracket(context.Background(), "", []domain.Match{{ID: "match-id"}}, nil); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("SaveGeneratedBracket invalid input error = %v", err)
	}
	if _, _, err := repository.SaveGeneratedBracket(context.Background(), "missing", []domain.Match{{ID: "match-id"}}, nil); !errors.Is(err, domain.ErrTournamentNotFound) {
		t.Fatalf("SaveGeneratedBracket missing tournament error = %v", err)
	}
}
