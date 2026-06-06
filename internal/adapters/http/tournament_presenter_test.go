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
