package domain

import (
	"strconv"
	"testing"
)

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

func TestResolveMatchAdvancementSlotsResolvesBye(t *testing.T) {
	matches := []Match{
		{ID: "bye-source", HomeTeam: Team{ID: "team-a", Name: "Alpha"}},
		{ID: "quarterfinal"},
	}
	rules := []AdvancementRule{{RuleType: AdvancementRuleBye, SourceMatchID: "bye-source", TargetMatchID: "quarterfinal", TargetSlot: "home"}}

	resolved := ResolveMatchAdvancementSlots(matches, rules, nil)

	if resolved[1].HomeTeam.ID != "team-a" {
		t.Fatalf("bye target home team = %#v, want team-a", resolved[1].HomeTeam)
	}
	if matches[1].HomeTeam.ID != "" {
		t.Fatalf("ResolveMatchAdvancementSlots should not mutate input matches: %#v", matches)
	}
}

func TestResolveMatchAdvancementSlotsSkipsUnresolvedOrAmbiguousBye(t *testing.T) {
	tests := []struct {
		name        string
		sourceMatch Match
	}{
		{name: "empty source", sourceMatch: Match{ID: "bye-source"}},
		{
			name: "two teams source",
			sourceMatch: Match{
				ID:       "bye-source",
				HomeTeam: Team{ID: "team-a"},
				AwayTeam: Team{ID: "team-b"},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			matches := []Match{test.sourceMatch, {ID: "quarterfinal"}}
			rules := []AdvancementRule{{RuleType: AdvancementRuleBye, SourceMatchID: "bye-source", TargetMatchID: "quarterfinal", TargetSlot: "home"}}

			resolved := ResolveMatchAdvancementSlots(matches, rules, nil)

			if resolved[1].HomeTeam.ID != "" {
				t.Fatalf("unresolved or ambiguous bye should not resolve target: %#v", resolved[1].HomeTeam)
			}
		})
	}
}

func TestResolveMatchAdvancementSlotsCascadesByeIntoWinnerRule(t *testing.T) {
	matches := []Match{
		{ID: "bye-source", AwayTeam: Team{ID: "team-a"}},
		{ID: "quarterfinal", AwayTeam: Team{ID: "team-b"}},
		{ID: "semifinal"},
	}
	rules := []AdvancementRule{
		{RuleType: AdvancementRuleBye, SourceMatchID: "bye-source", TargetMatchID: "quarterfinal", TargetSlot: "home"},
		{RuleType: AdvancementRuleMatchWinner, SourceMatchID: "quarterfinal", TargetMatchID: "semifinal", TargetSlot: "away"},
	}
	results := []MatchResult{{MatchID: "quarterfinal", HomeScore: 2, AwayScore: 0, ResultStatus: MatchResultStatusFinal}}

	resolved := ResolveMatchAdvancementSlots(matches, rules, results)

	if resolved[1].HomeTeam.ID != "team-a" {
		t.Fatalf("quarterfinal home team = %#v, want bye team-a", resolved[1].HomeTeam)
	}
	if resolved[2].AwayTeam.ID != "team-a" {
		t.Fatalf("semifinal away team = %#v, want cascaded winner team-a", resolved[2].AwayTeam)
	}
}

func TestResolveMatchAdvancementSlotsResolvesTopNPerGroup(t *testing.T) {
	matches := []Match{
		{
			ID:       "group-a-1",
			StageID:  "group-stage",
			GroupID:  "group-a",
			HomeTeam: Team{ID: "team-a", Name: "Alpha"},
			AwayTeam: Team{ID: "team-b", Name: "Beta"},
		},
		{
			ID:       "group-a-2",
			StageID:  "group-stage",
			GroupID:  "group-a",
			HomeTeam: Team{ID: "team-c", Name: "Gamma"},
			AwayTeam: Team{ID: "team-d", Name: "Delta"},
		},
		{
			ID:       "group-a-3",
			StageID:  "group-stage",
			GroupID:  "group-a",
			HomeTeam: Team{ID: "team-a", Name: "Alpha"},
			AwayTeam: Team{ID: "team-c", Name: "Gamma"},
		},
		{
			ID:       "group-a-4",
			StageID:  "group-stage",
			GroupID:  "group-a",
			HomeTeam: Team{ID: "team-b", Name: "Beta"},
			AwayTeam: Team{ID: "team-d", Name: "Delta"},
		},
		{
			ID:       "group-a-5",
			StageID:  "group-stage",
			GroupID:  "group-a",
			HomeTeam: Team{ID: "team-a", Name: "Alpha"},
			AwayTeam: Team{ID: "team-d", Name: "Delta"},
		},
		{
			ID:       "group-a-6",
			StageID:  "group-stage",
			GroupID:  "group-a",
			HomeTeam: Team{ID: "team-b", Name: "Beta"},
			AwayTeam: Team{ID: "team-c", Name: "Gamma"},
		},
		{
			ID: "round-of-16",
			HomeSlotConfig: MatchSlot{
				Type:     MatchSlotGroupPosition,
				SourceID: "group-a",
				Rank:     1,
				Label:    "1A",
			},
			AwaySlotConfig: MatchSlot{
				Type:     MatchSlotGroupPosition,
				SourceID: "group-a",
				Rank:     2,
				Label:    "2A",
			},
		},
	}
	rules := []AdvancementRule{{RuleType: AdvancementRuleTopNPerGroup, FromStageID: "group-stage", Qualifiers: 2}}
	results := []MatchResult{
		{MatchID: "group-a-1", HomeScore: 2, AwayScore: 0, ResultStatus: MatchResultStatusFinal},
		{MatchID: "group-a-2", HomeScore: 0, AwayScore: 1, ResultStatus: MatchResultStatusFinal},
		{MatchID: "group-a-3", HomeScore: 1, AwayScore: 0, ResultStatus: MatchResultStatusFinal},
		{MatchID: "group-a-4", HomeScore: 2, AwayScore: 0, ResultStatus: MatchResultStatusFinal},
		{MatchID: "group-a-5", HomeScore: 0, AwayScore: 0, ResultStatus: MatchResultStatusFinal},
		{MatchID: "group-a-6", HomeScore: 2, AwayScore: 1, ResultStatus: MatchResultStatusFinal},
	}

	resolved := ResolveMatchAdvancementSlots(matches, rules, results)

	if resolved[6].HomeTeam.ID != "team-a" {
		t.Fatalf("round home team = %#v, want group winner team-a", resolved[6].HomeTeam)
	}
	if resolved[6].AwayTeam.ID != "team-b" {
		t.Fatalf("round away team = %#v, want group runner-up team-b", resolved[6].AwayTeam)
	}
}

func TestResolveMatchAdvancementSlotsSkipsIncompleteOrTiedGroup(t *testing.T) {
	matches := []Match{
		{
			ID:       "group-a-1",
			StageID:  "group-stage",
			GroupID:  "group-a",
			HomeTeam: Team{ID: "team-a"},
			AwayTeam: Team{ID: "team-b"},
		},
		{
			ID: "round-of-16",
			HomeSlotConfig: MatchSlot{
				Type:     MatchSlotGroupPosition,
				SourceID: "group-a",
				Rank:     1,
			},
		},
	}
	rules := []AdvancementRule{{RuleType: AdvancementRuleTopNPerGroup, FromStageID: "group-stage", Qualifiers: 1}}

	incomplete := ResolveMatchAdvancementSlots(matches, rules, nil)
	if incomplete[1].HomeTeam.ID != "" {
		t.Fatalf("incomplete group should not resolve slot: %#v", incomplete[1].HomeTeam)
	}

	tied := ResolveMatchAdvancementSlots(matches, rules, []MatchResult{{MatchID: "group-a-1", HomeScore: 1, AwayScore: 1, ResultStatus: MatchResultStatusFinal}})
	if tied[1].HomeTeam.ID != "" {
		t.Fatalf("tied group should not resolve slot: %#v", tied[1].HomeTeam)
	}
}

func TestResolveMatchAdvancementSlotsIgnoresTieBelowNeededRanks(t *testing.T) {
	matches := []Match{
		{ID: "m1", StageID: "group-stage", GroupID: "group-a", HomeTeam: Team{ID: "team-a"}, AwayTeam: Team{ID: "team-b"}},
		{ID: "m2", StageID: "group-stage", GroupID: "group-a", HomeTeam: Team{ID: "team-c"}, AwayTeam: Team{ID: "team-d"}},
		{ID: "m3", StageID: "group-stage", GroupID: "group-a", HomeTeam: Team{ID: "team-a"}, AwayTeam: Team{ID: "team-c"}},
		{ID: "m4", StageID: "group-stage", GroupID: "group-a", HomeTeam: Team{ID: "team-b"}, AwayTeam: Team{ID: "team-d"}},
		{ID: "m5", StageID: "group-stage", GroupID: "group-a", HomeTeam: Team{ID: "team-a"}, AwayTeam: Team{ID: "team-d"}},
		{ID: "m6", StageID: "group-stage", GroupID: "group-a", HomeTeam: Team{ID: "team-b"}, AwayTeam: Team{ID: "team-c"}},
		{
			ID:             "round",
			HomeSlotConfig: MatchSlot{Type: MatchSlotGroupPosition, SourceID: "group-a", Rank: 1},
			AwaySlotConfig: MatchSlot{Type: MatchSlotGroupPosition, SourceID: "group-a", Rank: 2},
		},
	}
	rules := []AdvancementRule{{RuleType: AdvancementRuleTopNPerGroup, FromStageID: "group-stage", Qualifiers: 2}}
	results := []MatchResult{
		{MatchID: "m1", HomeScore: 3, AwayScore: 0, ResultStatus: MatchResultStatusFinal},
		{MatchID: "m2", HomeScore: 0, AwayScore: 0, ResultStatus: MatchResultStatusFinal},
		{MatchID: "m3", HomeScore: 2, AwayScore: 0, ResultStatus: MatchResultStatusFinal},
		{MatchID: "m4", HomeScore: 2, AwayScore: 0, ResultStatus: MatchResultStatusFinal},
		{MatchID: "m5", HomeScore: 2, AwayScore: 0, ResultStatus: MatchResultStatusFinal},
		{MatchID: "m6", HomeScore: 2, AwayScore: 0, ResultStatus: MatchResultStatusFinal},
	}

	resolved := ResolveMatchAdvancementSlots(matches, rules, results)

	if resolved[6].HomeTeam.ID != "team-a" || resolved[6].AwayTeam.ID != "team-b" {
		t.Fatalf("top two should resolve despite lower-table tie: home=%#v away=%#v", resolved[6].HomeTeam, resolved[6].AwayTeam)
	}
}

func TestResolveMatchAdvancementSlotsUsesConfiguredTiebreakers(t *testing.T) {
	matches := []Match{
		{ID: "m1", StageID: "group-stage", GroupID: "group-a", HomeTeam: Team{ID: "team-a"}, AwayTeam: Team{ID: "team-c"}},
		{ID: "m2", StageID: "group-stage", GroupID: "group-a", HomeTeam: Team{ID: "team-a"}, AwayTeam: Team{ID: "team-d"}},
		{ID: "m3", StageID: "group-stage", GroupID: "group-a", HomeTeam: Team{ID: "team-b"}, AwayTeam: Team{ID: "team-c"}},
		{ID: "m4", StageID: "group-stage", GroupID: "group-a", HomeTeam: Team{ID: "team-b"}, AwayTeam: Team{ID: "team-d"}},
		{
			ID:             "round",
			HomeSlotConfig: MatchSlot{Type: MatchSlotGroupPosition, SourceID: "group-a", Rank: 2},
		},
	}
	rules := []AdvancementRule{{RuleType: AdvancementRuleTopNPerGroup, FromStageID: "group-stage", Qualifiers: 2}}
	results := []MatchResult{
		{MatchID: "m1", HomeScore: 1, AwayScore: 0, ResultStatus: MatchResultStatusFinal},
		{MatchID: "m2", HomeScore: 0, AwayScore: 2, ResultStatus: MatchResultStatusFinal},
		{MatchID: "m3", HomeScore: 2, AwayScore: 0, ResultStatus: MatchResultStatusFinal},
		{MatchID: "m4", HomeScore: 0, AwayScore: 3, ResultStatus: MatchResultStatusFinal},
	}

	resolved := ResolveMatchAdvancementSlotsWithOptions(matches, rules, results, AdvancementResolutionOptions{
		Tiebreakers: []AdvancementTiebreaker{
			AdvancementTiebreakerPoints,
			AdvancementTiebreakerGoalDifference,
			AdvancementTiebreakerGoalsAgainst,
		},
	})

	if resolved[4].HomeTeam.ID != "team-a" {
		t.Fatalf("configured goals-against tiebreaker should resolve team-a first: %#v", resolved[4].HomeTeam)
	}
}

func TestResolveMatchAdvancementSlotsKeepsUnresolvedWhenConfiguredTiebreakersTie(t *testing.T) {
	matches := []Match{
		{ID: "m1", StageID: "group-stage", GroupID: "group-a", HomeTeam: Team{ID: "team-a"}, AwayTeam: Team{ID: "team-c"}},
		{ID: "m2", StageID: "group-stage", GroupID: "group-a", HomeTeam: Team{ID: "team-b"}, AwayTeam: Team{ID: "team-d"}},
		{
			ID:             "round",
			HomeSlotConfig: MatchSlot{Type: MatchSlotGroupPosition, SourceID: "group-a", Rank: 1},
		},
	}
	rules := []AdvancementRule{{RuleType: AdvancementRuleTopNPerGroup, FromStageID: "group-stage", Qualifiers: 1}}
	results := []MatchResult{
		{MatchID: "m1", HomeScore: 2, AwayScore: 0, ResultStatus: MatchResultStatusFinal},
		{MatchID: "m2", HomeScore: 1, AwayScore: 0, ResultStatus: MatchResultStatusFinal},
	}

	resolved := ResolveMatchAdvancementSlotsWithOptions(matches, rules, results, AdvancementResolutionOptions{
		Tiebreakers: []AdvancementTiebreaker{AdvancementTiebreakerPoints},
	})

	if resolved[2].HomeTeam.ID != "" {
		t.Fatalf("slot should stay unresolved when configured tiebreakers still tie: %#v", resolved[2].HomeTeam)
	}
}

func TestResolveMatchAdvancementSlotsKeepsUnresolvedWithInvalidTiebreakers(t *testing.T) {
	matches := []Match{
		{ID: "m1", StageID: "group-stage", GroupID: "group-a", HomeTeam: Team{ID: "team-a"}, AwayTeam: Team{ID: "team-b"}},
		{
			ID:             "round",
			HomeSlotConfig: MatchSlot{Type: MatchSlotGroupPosition, SourceID: "group-a", Rank: 1},
		},
	}
	rules := []AdvancementRule{{RuleType: AdvancementRuleTopNPerGroup, FromStageID: "group-stage", Qualifiers: 1}}
	results := []MatchResult{{MatchID: "m1", HomeScore: 2, AwayScore: 0, ResultStatus: MatchResultStatusFinal}}

	resolved := ResolveMatchAdvancementSlotsWithOptions(matches, rules, results, AdvancementResolutionOptions{
		Tiebreakers: []AdvancementTiebreaker{"goal_diference"},
	})

	if resolved[1].HomeTeam.ID != "" {
		t.Fatalf("slot should stay unresolved when explicit tiebreakers are invalid: %#v", resolved[1].HomeTeam)
	}
}

func TestResolveMatchAdvancementSlotsUsesOfficialStandingsBeforeAutomaticTiebreakers(t *testing.T) {
	matches := []Match{
		{ID: "m1", StageID: "group-stage", GroupID: "group-a", HomeTeam: Team{ID: "team-a"}, AwayTeam: Team{ID: "team-b"}},
		{ID: "round", HomeSlotConfig: MatchSlot{Type: MatchSlotGroupPosition, SourceID: "group-a", Rank: 1}},
	}
	rules := []AdvancementRule{{RuleType: AdvancementRuleTopNPerGroup, FromStageID: "group-stage", Qualifiers: 1}}
	results := []MatchResult{{MatchID: "m1", HomeScore: 3, AwayScore: 0, ResultStatus: MatchResultStatusFinal}}

	resolved := ResolveMatchAdvancementSlotsWithOptions(matches, rules, results, AdvancementResolutionOptions{
		OfficialStandings: []OfficialStanding{
			{StageID: "group-stage", GroupID: "group-a", Team: Team{ID: "team-b"}, Position: 1},
			{StageID: "group-stage", GroupID: "group-a", Team: Team{ID: "team-a"}, Position: 2},
		},
	})

	if resolved[1].HomeTeam.ID != "team-b" {
		t.Fatalf("manual official standing should win over automatic result: %#v", resolved[1].HomeTeam)
	}
}

func TestResolveMatchAdvancementSlotsIgnoresNonConsecutiveOfficialStandings(t *testing.T) {
	matches := []Match{
		{ID: "m1", StageID: "group-stage", GroupID: "group-a", HomeTeam: Team{ID: "team-a"}, AwayTeam: Team{ID: "team-b"}},
		{ID: "round", HomeSlotConfig: MatchSlot{Type: MatchSlotGroupPosition, SourceID: "group-a", Rank: 1}},
	}
	rules := []AdvancementRule{{RuleType: AdvancementRuleTopNPerGroup, FromStageID: "group-stage", Qualifiers: 1}}
	results := []MatchResult{{MatchID: "m1", HomeScore: 1, AwayScore: 1, ResultStatus: MatchResultStatusFinal}}

	resolved := ResolveMatchAdvancementSlotsWithOptions(matches, rules, results, AdvancementResolutionOptions{
		OfficialStandings: []OfficialStanding{
			{StageID: "group-stage", GroupID: "group-a", Team: Team{ID: "team-a"}, Position: 2},
			{StageID: "group-stage", GroupID: "group-a", Team: Team{ID: "team-b"}, Position: 3},
		},
	})

	if resolved[1].HomeTeam.ID != "" {
		t.Fatalf("non-consecutive official standings should not resolve slot: %#v", resolved[1].HomeTeam)
	}
}

func TestResolveMatchAdvancementSlotsResolvesBestGroupRank(t *testing.T) {
	matches := make([]Match, 0)
	results := make([]MatchResult, 0)
	groupAMatches, groupAResults := advancementGroupMatches("group-a", []string{"team-a", "team-b", "team-c", "team-d"}, [][2]int{{2, 0}, {1, 0}, {2, 0}, {1, 0}, {0, 0}, {1, 0}})
	groupBMatches, groupBResults := advancementGroupMatches("group-b", []string{"team-e", "team-f", "team-g", "team-h"}, [][2]int{{2, 0}, {2, 1}, {1, 0}, {1, 0}, {0, 0}, {1, 0}})
	groupCMatches, groupCResults := advancementGroupMatches("group-c", []string{"team-i", "team-j", "team-k", "team-l"}, [][2]int{{2, 0}, {0, 0}, {2, 0}, {1, 0}, {1, 0}, {1, 1}})
	matches = append(matches, groupAMatches...)
	matches = append(matches, groupBMatches...)
	matches = append(matches, groupCMatches...)
	results = append(results, groupAResults...)
	results = append(results, groupBResults...)
	results = append(results, groupCResults...)
	matches = append(matches, Match{
		ID:             "round",
		HomeSlotConfig: MatchSlot{Type: MatchSlotBestGroupRank, Rank: 1, Label: "Best 3rd #1"},
		AwaySlotConfig: MatchSlot{Type: MatchSlotBestGroupRank, Rank: 2, Label: "Best 3rd #2"},
	})
	rules := []AdvancementRule{{RuleType: AdvancementRuleBestGroupRank, FromStageID: "group-stage", SourceRank: 3, Qualifiers: 2}}

	resolved := ResolveMatchAdvancementSlots(matches, rules, results)

	lastMatch := resolved[len(resolved)-1]
	if lastMatch.HomeTeam.ID != "team-g" {
		t.Fatalf("best third rank 1 = %#v, want team-g", lastMatch.HomeTeam)
	}
	if lastMatch.AwayTeam.ID != "team-c" {
		t.Fatalf("best third rank 2 = %#v, want team-c", lastMatch.AwayTeam)
	}
}

func TestResolveMatchAdvancementSlotsSkipsBestGroupRankTieAtCutoff(t *testing.T) {
	matches := make([]Match, 0)
	results := make([]MatchResult, 0)
	groupAMatches, groupAResults := advancementGroupMatches("group-a", []string{"team-a", "team-b", "team-c", "team-d"}, [][2]int{{2, 0}, {1, 0}, {2, 0}, {1, 0}, {0, 0}, {1, 0}})
	groupBMatches, groupBResults := advancementGroupMatches("group-b", []string{"team-e", "team-f", "team-g", "team-h"}, [][2]int{{2, 0}, {1, 0}, {2, 0}, {1, 0}, {0, 0}, {1, 0}})
	matches = append(matches, groupAMatches...)
	matches = append(matches, groupBMatches...)
	results = append(results, groupAResults...)
	results = append(results, groupBResults...)
	matches = append(matches, Match{
		ID:             "round",
		HomeSlotConfig: MatchSlot{Type: MatchSlotBestGroupRank, Rank: 1},
	})
	rules := []AdvancementRule{{RuleType: AdvancementRuleBestGroupRank, FromStageID: "group-stage", SourceRank: 3, Qualifiers: 1}}

	resolved := ResolveMatchAdvancementSlots(matches, rules, results)

	if resolved[len(resolved)-1].HomeTeam.ID != "" {
		t.Fatalf("best group rank should not resolve when cutoff is tied: %#v", resolved[len(resolved)-1].HomeTeam)
	}
}

func TestResolveMatchAdvancementSlotsUsesBestGroupRankSourceRule(t *testing.T) {
	matches := make([]Match, 0)
	results := make([]MatchResult, 0)
	groupAMatches, groupAResults := advancementGroupMatches("group-a", []string{"team-a", "team-b", "team-c", "team-d"}, [][2]int{{2, 0}, {1, 0}, {2, 0}, {1, 0}, {0, 0}, {1, 0}})
	groupBMatches, groupBResults := advancementGroupMatches("group-b", []string{"team-e", "team-f", "team-g", "team-h"}, [][2]int{{2, 0}, {2, 1}, {1, 0}, {1, 0}, {0, 0}, {1, 0}})
	matches = append(matches, groupAMatches...)
	matches = append(matches, groupBMatches...)
	results = append(results, groupAResults...)
	results = append(results, groupBResults...)
	matches = append(matches, Match{
		ID:             "round",
		HomeSlotConfig: MatchSlot{Type: MatchSlotBestGroupRank, SourceID: "best-fourths", Rank: 1},
	})
	rules := []AdvancementRule{
		{ID: "best-thirds", RuleType: AdvancementRuleBestGroupRank, FromStageID: "group-stage", SourceRank: 3, Qualifiers: 1},
		{ID: "best-fourths", RuleType: AdvancementRuleBestGroupRank, FromStageID: "group-stage", SourceRank: 4, Qualifiers: 1},
	}

	resolved := ResolveMatchAdvancementSlots(matches, rules, results)

	if resolved[len(resolved)-1].HomeTeam.ID != "team-h" {
		t.Fatalf("best fourth slot should use matching source rule: %#v", resolved[len(resolved)-1].HomeTeam)
	}
}

func TestResolveMatchAdvancementSlotsResolvesRankingTopN(t *testing.T) {
	matches := []Match{
		{ID: "league-1", StageID: "league", HomeTeam: Team{ID: "team-a"}, AwayTeam: Team{ID: "team-b"}},
		{ID: "league-2", StageID: "league", HomeTeam: Team{ID: "team-c"}, AwayTeam: Team{ID: "team-d"}},
		{ID: "league-3", StageID: "league", HomeTeam: Team{ID: "team-a"}, AwayTeam: Team{ID: "team-c"}},
		{ID: "league-4", StageID: "league", HomeTeam: Team{ID: "team-b"}, AwayTeam: Team{ID: "team-d"}},
		{
			ID:             "semifinal",
			HomeSlotConfig: MatchSlot{Type: MatchSlotRankingTopN, Rank: 1, Label: "Ranking #1"},
			AwaySlotConfig: MatchSlot{Type: MatchSlotRankingTopN, Rank: 2, Label: "Ranking #2"},
		},
	}
	rules := []AdvancementRule{{RuleType: AdvancementRuleRankingTopN, FromStageID: "league", Qualifiers: 2}}
	results := []MatchResult{
		{MatchID: "league-1", HomeScore: 2, AwayScore: 0, ResultStatus: MatchResultStatusFinal},
		{MatchID: "league-2", HomeScore: 1, AwayScore: 0, ResultStatus: MatchResultStatusFinal},
		{MatchID: "league-3", HomeScore: 2, AwayScore: 1, ResultStatus: MatchResultStatusFinal},
		{MatchID: "league-4", HomeScore: 0, AwayScore: 1, ResultStatus: MatchResultStatusFinal},
	}

	resolved := ResolveMatchAdvancementSlots(matches, rules, results)

	if resolved[4].HomeTeam.ID != "team-a" {
		t.Fatalf("ranking top 1 = %#v, want team-a", resolved[4].HomeTeam)
	}
	if resolved[4].AwayTeam.ID != "team-c" {
		t.Fatalf("ranking top 2 = %#v, want team-c", resolved[4].AwayTeam)
	}
}

func TestResolveMatchAdvancementSlotsSkipsIncompleteOrTiedRankingTopN(t *testing.T) {
	matches := []Match{
		{ID: "league-1", StageID: "league", HomeTeam: Team{ID: "team-a"}, AwayTeam: Team{ID: "team-b"}},
		{ID: "league-2", StageID: "league", HomeTeam: Team{ID: "team-c"}, AwayTeam: Team{ID: "team-d"}},
		{
			ID:             "semifinal",
			HomeSlotConfig: MatchSlot{Type: MatchSlotRankingTopN, Rank: 1},
		},
	}
	rules := []AdvancementRule{{RuleType: AdvancementRuleRankingTopN, FromStageID: "league", Qualifiers: 1}}

	incomplete := ResolveMatchAdvancementSlots(matches, rules, []MatchResult{
		{MatchID: "league-1", HomeScore: 2, AwayScore: 0, ResultStatus: MatchResultStatusFinal},
	})
	if incomplete[2].HomeTeam.ID != "" {
		t.Fatalf("incomplete ranking should not resolve slot: %#v", incomplete[2].HomeTeam)
	}

	tied := ResolveMatchAdvancementSlots(matches, rules, []MatchResult{
		{MatchID: "league-1", HomeScore: 1, AwayScore: 0, ResultStatus: MatchResultStatusFinal},
		{MatchID: "league-2", HomeScore: 1, AwayScore: 0, ResultStatus: MatchResultStatusFinal},
	})
	if tied[2].HomeTeam.ID != "" {
		t.Fatalf("tied ranking cutoff should not resolve slot: %#v", tied[2].HomeTeam)
	}
}

func TestResolveMatchAdvancementSlotsUsesRankingTopNSourceRule(t *testing.T) {
	matches := []Match{
		{ID: "league-1", StageID: "league-a", HomeTeam: Team{ID: "team-a"}, AwayTeam: Team{ID: "team-b"}},
		{ID: "league-2", StageID: "league-b", HomeTeam: Team{ID: "team-c"}, AwayTeam: Team{ID: "team-d"}},
		{
			ID:             "final",
			HomeSlotConfig: MatchSlot{Type: MatchSlotRankingTopN, SourceID: "league-b-top", Rank: 1},
		},
	}
	rules := []AdvancementRule{
		{ID: "league-a-top", RuleType: AdvancementRuleRankingTopN, FromStageID: "league-a", Qualifiers: 1},
		{ID: "league-b-top", RuleType: AdvancementRuleRankingTopN, FromStageID: "league-b", Qualifiers: 1},
	}
	results := []MatchResult{
		{MatchID: "league-1", HomeScore: 4, AwayScore: 0, ResultStatus: MatchResultStatusFinal},
		{MatchID: "league-2", HomeScore: 2, AwayScore: 0, ResultStatus: MatchResultStatusFinal},
	}

	resolved := ResolveMatchAdvancementSlots(matches, rules, results)

	if resolved[2].HomeTeam.ID != "team-c" {
		t.Fatalf("ranking slot should use matching source rule: %#v", resolved[2].HomeTeam)
	}
}

func advancementGroupMatches(groupID string, teamIDs []string, scores [][2]int) ([]Match, []MatchResult) {
	pairIndexes := [][2]int{{0, 1}, {2, 3}, {0, 2}, {1, 3}, {0, 3}, {1, 2}}
	matches := make([]Match, 0, len(pairIndexes))
	results := make([]MatchResult, 0, len(pairIndexes))
	for index, pair := range pairIndexes {
		matchID := groupID + "-match-" + strconv.Itoa(index+1)
		matches = append(matches, Match{
			ID:       matchID,
			StageID:  "group-stage",
			GroupID:  groupID,
			HomeTeam: Team{ID: teamIDs[pair[0]]},
			AwayTeam: Team{ID: teamIDs[pair[1]]},
		})
		results = append(results, MatchResult{
			MatchID:      matchID,
			HomeScore:    scores[index][0],
			AwayScore:    scores[index][1],
			ResultStatus: MatchResultStatusFinal,
		})
	}
	return matches, results
}
