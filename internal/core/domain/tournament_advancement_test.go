package domain

import "testing"

func TestResolveMatchAdvancementSlotsResolvesWinnerAndLoser(t *testing.T) {
	matches := []Match{
		{
			ID:       "semifinal-1",
			HomeTeam: Team{ID: "team-a", Name: "Alpha", ShortName: "ALP"},
			AwayTeam: Team{ID: "team-b", Name: "Beta", ShortName: "BET"},
		},
		{ID: "final", HomeSlot: "W semifinal-1"},
		{ID: "third-place", AwaySlot: "L semifinal-1"},
	}
	rules := []AdvancementRule{
		{RuleType: AdvancementRuleMatchWinner, SourceMatchID: "semifinal-1", TargetMatchID: "final", TargetSlot: "home"},
		{RuleType: AdvancementRuleMatchLoser, SourceMatchID: "semifinal-1", TargetMatchID: "third-place", TargetSlot: "away"},
	}
	results := []MatchResult{{MatchID: "semifinal-1", HomeScore: 2, AwayScore: 1, ResultStatus: MatchResultStatusFinal}}

	resolved := ResolveMatchAdvancementSlots(matches, rules, results)

	if resolved[1].HomeTeam.ID != "team-a" {
		t.Fatalf("final home team = %#v, want team-a", resolved[1].HomeTeam)
	}
	if resolved[2].AwayTeam.ID != "team-b" {
		t.Fatalf("third place away team = %#v, want team-b", resolved[2].AwayTeam)
	}
	if matches[1].HomeTeam.ID != "" || matches[2].AwayTeam.ID != "" {
		t.Fatalf("ResolveMatchAdvancementSlots should not mutate input matches: %#v", matches)
	}
}

func TestResolveMatchAdvancementSlotsCascadesWinners(t *testing.T) {
	matches := []Match{
		{ID: "quarterfinal", HomeTeam: Team{ID: "team-a"}, AwayTeam: Team{ID: "team-b"}},
		{ID: "semifinal"},
		{ID: "final"},
	}
	rules := []AdvancementRule{
		{RuleType: AdvancementRuleMatchWinner, SourceMatchID: "quarterfinal", TargetMatchID: "semifinal", TargetSlot: "home"},
		{RuleType: AdvancementRuleMatchWinner, SourceMatchID: "semifinal", TargetMatchID: "final", TargetSlot: "away"},
	}
	results := []MatchResult{
		{MatchID: "quarterfinal", HomeScore: 3, AwayScore: 0, ResultStatus: MatchResultStatusFinal},
		{MatchID: "semifinal", HomeScore: 1, AwayScore: 0, ResultStatus: MatchResultStatusFinal},
	}

	resolved := ResolveMatchAdvancementSlots(matches, rules, results)

	if resolved[2].AwayTeam.ID != "team-a" {
		t.Fatalf("final away team = %#v, want cascaded team-a", resolved[2].AwayTeam)
	}
}

func TestResolveMatchAdvancementSlotsSkipsDrawOrNonFinalResults(t *testing.T) {
	matches := []Match{
		{ID: "source", HomeTeam: Team{ID: "team-a"}, AwayTeam: Team{ID: "team-b"}},
		{ID: "target"},
	}
	rules := []AdvancementRule{{RuleType: AdvancementRuleMatchWinner, SourceMatchID: "source", TargetMatchID: "target", TargetSlot: "home"}}

	drawResolved := ResolveMatchAdvancementSlots(matches, rules, []MatchResult{{MatchID: "source", HomeScore: 1, AwayScore: 1, ResultStatus: MatchResultStatusFinal}})
	if drawResolved[1].HomeTeam.ID != "" {
		t.Fatalf("draw should not resolve target: %#v", drawResolved[1])
	}
	draftResolved := ResolveMatchAdvancementSlots(matches, rules, []MatchResult{{MatchID: "source", HomeScore: 2, AwayScore: 1, ResultStatus: "draft"}})
	if draftResolved[1].HomeTeam.ID != "" {
		t.Fatalf("non-final result should not resolve target: %#v", draftResolved[1])
	}
}

func TestResolveMatchAdvancementSlotsKeepsFirstRuleForConflictingTarget(t *testing.T) {
	matches := []Match{
		{ID: "semifinal-1", HomeTeam: Team{ID: "team-a"}, AwayTeam: Team{ID: "team-b"}},
		{ID: "semifinal-2", HomeTeam: Team{ID: "team-c"}, AwayTeam: Team{ID: "team-d"}},
		{ID: "final"},
	}
	rules := []AdvancementRule{
		{RuleType: AdvancementRuleMatchWinner, SourceMatchID: "semifinal-1", TargetMatchID: "final", TargetSlot: "home"},
		{RuleType: AdvancementRuleMatchWinner, SourceMatchID: "semifinal-2", TargetMatchID: "final", TargetSlot: "home"},
	}
	results := []MatchResult{
		{MatchID: "semifinal-1", HomeScore: 2, AwayScore: 0, ResultStatus: MatchResultStatusFinal},
		{MatchID: "semifinal-2", HomeScore: 3, AwayScore: 0, ResultStatus: MatchResultStatusFinal},
	}

	resolved := ResolveMatchAdvancementSlots(matches, rules, results)

	if resolved[2].HomeTeam.ID != "team-a" {
		t.Fatalf("final home team = %#v, want first rule winner team-a", resolved[2].HomeTeam)
	}
}
