package domain

import (
	"strconv"
	"testing"
)

func TestGenerateKnockoutStageUsesConfigurableSlots(t *testing.T) {
	slots := make([]MatchSlot, 0, 6)
	for index := 1; index <= 6; index++ {
		slots = append(slots, MatchSlot{Type: MatchSlotRankingTopN, Rank: index, Label: "Seed #" + strconv.Itoa(index)})
	}

	matches, err := GenerateKnockoutStage(KnockoutStageConfig{
		TournamentID:     "tournament-1",
		StageID:          "playoff",
		StageName:        "Playoff",
		MatchIDPrefix:    "playoff-match",
		MatchNumberStart: 101,
		Slots:            slots,
	})

	if err != nil {
		t.Fatalf("GenerateKnockoutStage returned error: %v", err)
	}
	if len(matches) != 3 {
		t.Fatalf("len(matches) = %d, want 3", len(matches))
	}
	first := matches[0]
	if first.ID != "playoff-match-1" || first.MatchNumber != 101 {
		t.Fatalf("unexpected first match identity: %#v", first)
	}
	if first.StageRoundSize != 6 || first.StageType != StageTypeKnockout {
		t.Fatalf("unexpected first match stage config: %#v", first)
	}
	if first.HomeSlot != "Seed #1" || first.AwaySlot != "Seed #2" {
		t.Fatalf("unexpected first match slots: %#v", first)
	}
	if matches[2].HomeSlotConfig.Rank != 5 || matches[2].AwaySlotConfig.Rank != 6 {
		t.Fatalf("unexpected final generated pair: %#v", matches[2])
	}
}

func TestGenerateKnockoutStageNormalizesTextFields(t *testing.T) {
	matches, err := GenerateKnockoutStage(KnockoutStageConfig{
		TournamentID:     " tournament-1 ",
		StageID:          " playoff ",
		StageName:        " Playoff ",
		StageType:        " knockout ",
		MatchIDPrefix:    " playoff-match ",
		MatchNumberStart: 101,
		Slots: []MatchSlot{
			{Type: " ranking_top_n ", SourceID: " rule-1 ", Rank: 1, Label: " Seed #1 "},
			{Type: " ranking_top_n ", SourceID: " rule-1 ", Rank: 2, Label: " Seed #2 "},
		},
	})

	if err != nil {
		t.Fatalf("GenerateKnockoutStage returned error: %v", err)
	}
	match := matches[0]
	if match.ID != "playoff-match-1" || match.TournamentID != "tournament-1" || match.StageID != "playoff" {
		t.Fatalf("text fields should be normalized: %#v", match)
	}
	if match.HomeSlot != "Seed #1" || match.HomeSlotConfig.Type != MatchSlotRankingTopN || match.HomeSlotConfig.SourceID != "rule-1" {
		t.Fatalf("slot text fields should be normalized: %#v", match.HomeSlotConfig)
	}
}

func TestGenerateKnockoutStageRejectsInvalidConfig(t *testing.T) {
	tests := []struct {
		name   string
		config KnockoutStageConfig
	}{
		{name: "missing identifiers", config: KnockoutStageConfig{}},
		{
			name: "blank identifiers",
			config: KnockoutStageConfig{
				TournamentID:     "   ",
				StageID:          "stage-1",
				StageName:        "Stage",
				MatchIDPrefix:    "match",
				MatchNumberStart: 1,
				Slots:            []MatchSlot{{Label: "A"}, {Label: "B"}},
			},
		},
		{
			name: "odd slots",
			config: KnockoutStageConfig{
				TournamentID:     "tournament-1",
				StageID:          "stage-1",
				StageName:        "Stage",
				MatchIDPrefix:    "match",
				MatchNumberStart: 1,
				Slots:            []MatchSlot{{Label: "A"}, {Label: "B"}, {Label: "C"}},
			},
		},
		{
			name: "empty slot label",
			config: KnockoutStageConfig{
				TournamentID:     "tournament-1",
				StageID:          "stage-1",
				StageName:        "Stage",
				MatchIDPrefix:    "match",
				MatchNumberStart: 1,
				Slots:            []MatchSlot{{Label: "A"}, {}},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := GenerateKnockoutStage(test.config)
			if err != ErrInvalidInput {
				t.Fatalf("err = %v, want ErrInvalidInput", err)
			}
		})
	}
}

func TestGenerateWinnerAdvancementRulesLinksConfigurableRounds(t *testing.T) {
	sourceMatches := []Match{
		{ID: "round-1-1", MatchNumber: 1},
		{ID: "round-1-2", MatchNumber: 2},
		{ID: "round-1-3", MatchNumber: 3},
		{ID: "round-1-4", MatchNumber: 4},
	}
	targetMatches := []Match{
		{ID: "round-2-1", MatchNumber: 5},
		{ID: "round-2-2", MatchNumber: 6},
	}

	rules, err := GenerateWinnerAdvancementRules(WinnerAdvancementConfig{
		TournamentID:  "tournament-1",
		FromStageID:   "round-1",
		FromStageName: "Round 1",
		ToStageID:     "round-2",
		ToStageName:   "Round 2",
		RuleIDPrefix:  "winner-rule",
		SourceMatches: sourceMatches,
		TargetMatches: targetMatches,
		PriorityStart: 20,
	})

	if err != nil {
		t.Fatalf("GenerateWinnerAdvancementRules returned error: %v", err)
	}
	if len(rules) != 4 {
		t.Fatalf("len(rules) = %d, want 4", len(rules))
	}
	if rules[0].SourceMatchID != "round-1-1" || rules[0].TargetMatchID != "round-2-1" || rules[0].TargetSlot != "home" {
		t.Fatalf("unexpected first rule: %#v", rules[0])
	}
	if rules[1].TargetMatchID != "round-2-1" || rules[1].TargetSlot != "away" {
		t.Fatalf("unexpected second rule: %#v", rules[1])
	}
	if rules[3].TargetMatchID != "round-2-2" || rules[3].Priority != 23 || rules[3].Label != "Ganador partido 4" {
		t.Fatalf("unexpected last rule: %#v", rules[3])
	}
}

func TestGenerateWinnerAdvancementRulesNormalizesTextFields(t *testing.T) {
	rules, err := GenerateWinnerAdvancementRules(WinnerAdvancementConfig{
		TournamentID:  " tournament-1 ",
		FromStageID:   " round-1 ",
		FromStageName: " Round 1 ",
		ToStageID:     " round-2 ",
		ToStageName:   " Round 2 ",
		RuleIDPrefix:  " winner-rule ",
		SourceMatches: []Match{{ID: " source-1 ", MatchNumber: 1}, {ID: " source-2 ", MatchNumber: 2}},
		TargetMatches: []Match{{ID: " target-1 ", MatchNumber: 3}},
		PriorityStart: 1,
	})

	if err != nil {
		t.Fatalf("GenerateWinnerAdvancementRules returned error: %v", err)
	}
	if rules[0].ID != "winner-rule-1" || rules[0].TournamentID != "tournament-1" || rules[0].SourceMatchID != "source-1" {
		t.Fatalf("rule text fields should be normalized: %#v", rules[0])
	}
	if rules[0].FromStageName != "Round 1" || rules[0].TargetMatchID != "target-1" {
		t.Fatalf("stage and target fields should be normalized: %#v", rules[0])
	}
}

func TestGenerateWinnerAdvancementRulesUsesByeRuleForDirectPass(t *testing.T) {
	rules, err := GenerateWinnerAdvancementRules(WinnerAdvancementConfig{
		TournamentID: "tournament-1",
		FromStageID:  "playoff",
		ToStageID:    "quarterfinal",
		RuleIDPrefix: "playoff-advance",
		SourceMatches: []Match{
			{
				ID:             "playoff-1",
				MatchNumber:    1,
				HomeSlotConfig: MatchSlot{Type: MatchSlotRankingTopN, Rank: 1, Label: "Seed #1"},
				AwaySlotConfig: MatchSlot{Type: MatchSlotBye, Rank: 1, Label: "BYE"},
			},
			{
				ID:             "playoff-2",
				MatchNumber:    2,
				HomeSlotConfig: MatchSlot{Type: MatchSlotRankingTopN, Rank: 2, Label: "Seed #2"},
				AwaySlotConfig: MatchSlot{Type: MatchSlotRankingTopN, Rank: 3, Label: "Seed #3"},
			},
		},
		TargetMatches: []Match{{ID: "quarterfinal-1", MatchNumber: 3}},
		PriorityStart: 1,
	})

	if err != nil {
		t.Fatalf("GenerateWinnerAdvancementRules returned error: %v", err)
	}
	if rules[0].RuleType != AdvancementRuleBye || rules[0].Label != "Pase directo partido 1" {
		t.Fatalf("first rule should advance bye directly: %#v", rules[0])
	}
	if rules[1].RuleType != AdvancementRuleMatchWinner {
		t.Fatalf("second rule should remain winner based: %#v", rules[1])
	}
}

func TestGenerateRankingTopNByeSlotsCompletesSixQualifiersToEight(t *testing.T) {
	slots, err := GenerateRankingTopNByeSlots(RankingTopNByeSlotConfig{
		QualifierCount: 6,
		RuleID:         "league-top",
		SeedLabel:      "Seed",
		ByeLabel:       "Clasificado directo",
	})

	if err != nil {
		t.Fatalf("GenerateRankingTopNByeSlots returned error: %v", err)
	}
	if len(slots) != 8 {
		t.Fatalf("len(slots) = %d, want 8", len(slots))
	}
	if slots[0].Rank != 1 || slots[1].Type != MatchSlotBye {
		t.Fatalf("top seed should receive first bye: %#v %#v", slots[0], slots[1])
	}
	if slots[4].Rank != 2 || slots[5].Type != MatchSlotBye {
		t.Fatalf("second seed should receive second bye: %#v %#v", slots[4], slots[5])
	}
	if slots[2].Rank != 4 || slots[3].Rank != 5 || slots[6].Rank != 3 || slots[7].Rank != 6 {
		t.Fatalf("middle seeds should be paired by bracket order: %#v", slots)
	}
}

func TestGenerateRankingTopNByeSlotsCompletesThirtyQualifiersToThirtyTwo(t *testing.T) {
	slots, err := GenerateRankingTopNByeSlots(RankingTopNByeSlotConfig{
		QualifierCount: 30,
		RuleID:         "league-top",
	})

	if err != nil {
		t.Fatalf("GenerateRankingTopNByeSlots returned error: %v", err)
	}
	if len(slots) != 32 {
		t.Fatalf("len(slots) = %d, want 32", len(slots))
	}
	byeCount := 0
	for _, slot := range slots {
		if slot.Type == MatchSlotBye {
			byeCount++
		}
	}
	if byeCount != 2 {
		t.Fatalf("byeCount = %d, want 2", byeCount)
	}
	if slots[0].Rank != 1 || slots[1].Type != MatchSlotBye {
		t.Fatalf("seed 1 should receive a bye: %#v %#v", slots[0], slots[1])
	}
	seedTwoHasBye := false
	for index := 0; index < len(slots); index += 2 {
		if slots[index].Rank == 2 && slots[index+1].Type == MatchSlotBye {
			seedTwoHasBye = true
			break
		}
	}
	if !seedTwoHasBye {
		t.Fatalf("seed 2 should receive a bye: %#v", slots)
	}
}

func TestGenerateRankingTopNByeSlotsRejectsInvalidConfig(t *testing.T) {
	if _, err := GenerateRankingTopNByeSlots(RankingTopNByeSlotConfig{QualifierCount: 1, RuleID: "league-top"}); err != ErrInvalidInput {
		t.Fatalf("err = %v, want ErrInvalidInput", err)
	}
	if _, err := GenerateRankingTopNByeSlots(RankingTopNByeSlotConfig{QualifierCount: 6}); err != ErrInvalidInput {
		t.Fatalf("err = %v, want ErrInvalidInput", err)
	}
	if _, err := GenerateRankingTopNByeSlots(RankingTopNByeSlotConfig{QualifierCount: MaxGeneratedBracketSize + 1, RuleID: "league-top"}); err != ErrInvalidInput {
		t.Fatalf("err = %v, want ErrInvalidInput", err)
	}
}

func TestGenerateRankingTopNByeSlotsAllowsMaxGeneratedBracketSize(t *testing.T) {
	slots, err := GenerateRankingTopNByeSlots(RankingTopNByeSlotConfig{
		QualifierCount: MaxGeneratedBracketSize,
		RuleID:         "league-top",
	})

	if err != nil {
		t.Fatalf("GenerateRankingTopNByeSlots returned error: %v", err)
	}
	if len(slots) != MaxGeneratedBracketSize {
		t.Fatalf("len(slots) = %d, want %d", len(slots), MaxGeneratedBracketSize)
	}
}

func TestGenerateRankingTopNAdvancementRulesUsesRankingSlots(t *testing.T) {
	rules, err := GenerateRankingTopNAdvancementRules(RankingTopNAdvancementConfig{
		TournamentID:  "tournament-1",
		FromStageID:   "league",
		FromStageName: "Liga",
		ToStageID:     "playoff",
		ToStageName:   "Playoff",
		RuleIDPrefix:  "league-top",
		PriorityStart: 30,
		Slots: []MatchSlot{
			{Type: MatchSlotRankingTopN, SourceID: "league-top", Rank: 1, Label: "Seed #1"},
			{Type: MatchSlotRankingTopN, SourceID: "league-top", Rank: 4, Label: "Seed #4"},
			{Type: MatchSlotGroupPosition, SourceID: "group-a", Rank: 1, Label: "1A"},
		},
	})

	if err != nil {
		t.Fatalf("GenerateRankingTopNAdvancementRules returned error: %v", err)
	}
	if len(rules) != 1 {
		t.Fatalf("len(rules) = %d, want 1", len(rules))
	}
	rule := rules[0]
	if rule.ID != "league-top" || rule.RuleType != AdvancementRuleRankingTopN || rule.Qualifiers != 4 {
		t.Fatalf("unexpected ranking rule: %#v", rule)
	}
	if rule.FromStageID != "league" || rule.ToStageID != "playoff" || rule.Priority != 30 {
		t.Fatalf("unexpected ranking rule metadata: %#v", rule)
	}
}

func TestGenerateRankingTopNAdvancementRulesGeneratesIDsForBlankSource(t *testing.T) {
	rules, err := GenerateRankingTopNAdvancementRules(RankingTopNAdvancementConfig{
		TournamentID:  "tournament-1",
		FromStageID:   "league",
		FromStageName: "Liga",
		ToStageID:     "playoff",
		ToStageName:   "Playoff",
		RuleIDPrefix:  "league-top",
		PriorityStart: 1,
		Slots: []MatchSlot{
			{Type: MatchSlotRankingTopN, Rank: 1, Label: "Seed #1"},
			{Type: MatchSlotRankingTopN, Rank: 2, Label: "Seed #2"},
		},
	})

	if err != nil {
		t.Fatalf("GenerateRankingTopNAdvancementRules returned error: %v", err)
	}
	if len(rules) != 1 || rules[0].ID != "league-top-1" || rules[0].Qualifiers != 2 {
		t.Fatalf("unexpected generated ranking rule: %#v", rules)
	}
}

func TestGenerateRankingTopNAdvancementRulesRejectsInvalidConfig(t *testing.T) {
	tests := []struct {
		name   string
		config RankingTopNAdvancementConfig
	}{
		{name: "missing identifiers", config: RankingTopNAdvancementConfig{}},
		{
			name: "missing ranking slot",
			config: RankingTopNAdvancementConfig{
				TournamentID:  "tournament-1",
				FromStageID:   "league",
				ToStageID:     "playoff",
				RuleIDPrefix:  "league-top",
				PriorityStart: 1,
				Slots:         []MatchSlot{{Type: MatchSlotGroupPosition, Rank: 1, Label: "1A"}},
			},
		},
		{
			name: "invalid rank",
			config: RankingTopNAdvancementConfig{
				TournamentID:  "tournament-1",
				FromStageID:   "league",
				ToStageID:     "playoff",
				RuleIDPrefix:  "league-top",
				PriorityStart: 1,
				Slots:         []MatchSlot{{Type: MatchSlotRankingTopN, Label: "Seed #1"}},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := GenerateRankingTopNAdvancementRules(test.config)
			if err != ErrInvalidInput {
				t.Fatalf("err = %v, want ErrInvalidInput", err)
			}
		})
	}
}

func TestGenerateWinnerAdvancementRulesRejectsMismatchedRounds(t *testing.T) {
	_, err := GenerateWinnerAdvancementRules(WinnerAdvancementConfig{
		TournamentID:  "tournament-1",
		FromStageID:   "round-1",
		ToStageID:     "round-2",
		RuleIDPrefix:  "rule",
		SourceMatches: []Match{{ID: "source-1", MatchNumber: 1}, {ID: "source-2", MatchNumber: 2}},
		TargetMatches: []Match{{ID: "target-1", MatchNumber: 0}},
		PriorityStart: 1,
	})

	if err != ErrInvalidInput {
		t.Fatalf("err = %v, want ErrInvalidInput", err)
	}
}
