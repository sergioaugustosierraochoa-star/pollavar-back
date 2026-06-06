package httpadapter

import (
	"testing"
	"time"

	"pollavar-back/internal/core/domain"
)

func TestMapMatchOmitsMissingTeams(t *testing.T) {
	startsAt := time.Date(2026, time.June, 11, 19, 0, 0, 0, time.UTC)

	response := mapMatch(domain.Match{
		ID:           "match-1",
		TournamentID: "tournament-1",
		StageID:      "stage-1",
		GroupID:      "group-a",
		GroupName:    "A",
		MatchNumber:  1,
		HomeSlot:     "A1",
		AwaySlot:     "A2",
		StartsAt:     startsAt,
		Venue:        "Mexico City Stadium",
		Status:       "scheduled",
	})

	if response.HomeTeam != nil || response.AwayTeam != nil {
		t.Fatalf("teams = %#v/%#v, want nil teams", response.HomeTeam, response.AwayTeam)
	}
	if response.StartsAt != startsAt || response.HomeSlot != "A1" || response.AwaySlot != "A2" {
		t.Fatalf("unexpected response: %#v", response)
	}
	if response.HomeSlotConfig.Label != "A1" || response.AwaySlotConfig.Label != "A2" {
		t.Fatalf("unexpected slot response: %#v %#v", response.HomeSlotConfig, response.AwaySlotConfig)
	}
}

func TestMapTournamentIncludesAdvancementRules(t *testing.T) {
	response := mapTournament(domain.Tournament{
		ID: "tournament-1",
		Tiebreakers: []domain.AdvancementTiebreaker{
			domain.AdvancementTiebreakerPoints,
			domain.AdvancementTiebreakerGoalDifference,
			domain.AdvancementTiebreakerGoalsAgainst,
		},
		AdvancementRules: []domain.AdvancementRule{
			{
				ID:                "rule-1",
				TournamentID:      "tournament-1",
				FromStageID:       "stage-group",
				FromStageName:     "Group Stage",
				RuleType:          "top_n_per_group",
				Qualifiers:        2,
				SourceMatchID:     "match-49",
				SourceMatchNumber: 49,
				TargetMatchID:     "match-57",
				TargetMatchNumber: 57,
				Priority:          1,
				Label:             "Clasifican los dos primeros",
			},
		},
	})

	if len(response.AdvancementRules) != 1 {
		t.Fatalf("len(response.AdvancementRules) = %d, want 1", len(response.AdvancementRules))
	}
	if len(response.Tiebreakers) != 3 || response.Tiebreakers[2] != string(domain.AdvancementTiebreakerGoalsAgainst) {
		t.Fatalf("unexpected tiebreakers response: %#v", response.Tiebreakers)
	}
	rule := response.AdvancementRules[0]
	if rule.RuleType != "top_n_per_group" || rule.FromStageName != "Group Stage" || rule.Qualifiers != 2 || rule.SourceMatchNumber != 49 || rule.TargetMatchNumber != 57 || rule.Label != "Clasifican los dos primeros" {
		t.Fatalf("unexpected advancement rule response: %#v", rule)
	}
}
