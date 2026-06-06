package domain

import (
	"fmt"
	"strings"
)

const (
	StageTypeKnockout       = "knockout"
	MaxGeneratedBracketSize = 4096
)

type KnockoutStageConfig struct {
	TournamentID     string
	StageID          string
	StageName        string
	StageType        string
	MatchIDPrefix    string
	MatchNumberStart int
	Slots            []MatchSlot
}

type WinnerAdvancementConfig struct {
	TournamentID  string
	FromStageID   string
	FromStageName string
	ToStageID     string
	ToStageName   string
	RuleIDPrefix  string
	SourceMatches []Match
	TargetMatches []Match
	PriorityStart int
}

type RankingTopNAdvancementConfig struct {
	TournamentID  string
	FromStageID   string
	FromStageName string
	ToStageID     string
	ToStageName   string
	RuleIDPrefix  string
	Slots         []MatchSlot
	PriorityStart int
}

type RankingTopNByeSlotConfig struct {
	QualifierCount int
	RuleID         string
	SeedLabel      string
	ByeLabel       string
}

func GenerateKnockoutStage(config KnockoutStageConfig) ([]Match, error) {
	config = normalizeKnockoutStageConfig(config)
	if err := validateKnockoutStageConfig(config); err != nil {
		return nil, err
	}

	stageType := config.StageType
	if stageType == "" {
		stageType = StageTypeKnockout
	}

	matches := make([]Match, 0, len(config.Slots)/2)
	for index := 0; index < len(config.Slots); index += 2 {
		matchIndex := (index / 2) + 1
		matchNumber := config.MatchNumberStart + matchIndex - 1
		homeSlot := config.Slots[index]
		awaySlot := config.Slots[index+1]
		matches = append(matches, Match{
			ID:             fmt.Sprintf("%s-%d", config.MatchIDPrefix, matchIndex),
			TournamentID:   config.TournamentID,
			StageID:        config.StageID,
			StageName:      config.StageName,
			StageType:      stageType,
			StageRoundSize: len(config.Slots),
			MatchNumber:    matchNumber,
			HomeSlot:       homeSlot.Label,
			AwaySlot:       awaySlot.Label,
			HomeSlotConfig: homeSlot,
			AwaySlotConfig: awaySlot,
			Status:         MatchStatusScheduled,
		})
	}

	return matches, nil
}

func GenerateWinnerAdvancementRules(config WinnerAdvancementConfig) ([]AdvancementRule, error) {
	config = normalizeWinnerAdvancementConfig(config)
	if err := validateWinnerAdvancementConfig(config); err != nil {
		return nil, err
	}

	rules := make([]AdvancementRule, 0, len(config.SourceMatches))
	for index, sourceMatch := range config.SourceMatches {
		targetMatch := config.TargetMatches[index/2]
		targetSlot := "home"
		if index%2 == 1 {
			targetSlot = "away"
		}
		ruleType := AdvancementRuleMatchWinner
		ruleLabel := fmt.Sprintf("Ganador partido %d", sourceMatch.MatchNumber)
		if sourceMatchHasBye(sourceMatch) {
			ruleType = AdvancementRuleBye
			ruleLabel = fmt.Sprintf("Pase directo partido %d", sourceMatch.MatchNumber)
		}
		rules = append(rules, AdvancementRule{
			ID:                fmt.Sprintf("%s-%d", config.RuleIDPrefix, index+1),
			TournamentID:      config.TournamentID,
			FromStageID:       config.FromStageID,
			FromStageName:     config.FromStageName,
			ToStageID:         config.ToStageID,
			ToStageName:       config.ToStageName,
			RuleType:          ruleType,
			SourceMatchID:     sourceMatch.ID,
			SourceMatchNumber: sourceMatch.MatchNumber,
			TargetMatchID:     targetMatch.ID,
			TargetMatchNumber: targetMatch.MatchNumber,
			TargetSlot:        targetSlot,
			Priority:          config.PriorityStart + index,
			Label:             ruleLabel,
		})
	}

	return rules, nil
}

func GenerateRankingTopNByeSlots(config RankingTopNByeSlotConfig) ([]MatchSlot, error) {
	config = normalizeRankingTopNByeSlotConfig(config)
	if config.QualifierCount < 2 || config.RuleID == "" || config.QualifierCount > MaxGeneratedBracketSize {
		return nil, ErrInvalidInput
	}

	bracketSize := nextPowerOfTwo(config.QualifierCount)
	if bracketSize > MaxGeneratedBracketSize {
		return nil, ErrInvalidInput
	}
	seedOrder := bracketSeedOrder(bracketSize)
	slots := make([]MatchSlot, 0, bracketSize)
	for _, seed := range seedOrder {
		if seed <= config.QualifierCount {
			slots = append(slots, MatchSlot{
				Type:     MatchSlotRankingTopN,
				SourceID: config.RuleID,
				Rank:     seed,
				Label:    fmt.Sprintf("%s #%d", config.SeedLabel, seed),
			})
			continue
		}
		slots = append(slots, MatchSlot{
			Type:     MatchSlotBye,
			SourceID: fmt.Sprintf("bye-%d", seed-config.QualifierCount),
			Rank:     seed - config.QualifierCount,
			Label:    config.ByeLabel,
		})
	}

	return slots, nil
}

func sourceMatchHasBye(match Match) bool {
	homeBye := match.HomeSlotConfig.Type == MatchSlotBye
	awayBye := match.AwaySlotConfig.Type == MatchSlotBye
	return homeBye != awayBye
}

func normalizeRankingTopNByeSlotConfig(config RankingTopNByeSlotConfig) RankingTopNByeSlotConfig {
	config.RuleID = strings.TrimSpace(config.RuleID)
	config.SeedLabel = strings.TrimSpace(config.SeedLabel)
	config.ByeLabel = strings.TrimSpace(config.ByeLabel)
	if config.SeedLabel == "" {
		config.SeedLabel = "Seed"
	}
	if config.ByeLabel == "" {
		config.ByeLabel = "BYE"
	}
	return config
}

func nextPowerOfTwo(value int) int {
	next := 1
	for next < value {
		next *= 2
	}
	return next
}

func bracketSeedOrder(size int) []int {
	if size <= 1 {
		return []int{1}
	}
	previous := bracketSeedOrder(size / 2)
	order := make([]int, 0, size)
	for _, seed := range previous {
		order = append(order, seed, size+1-seed)
	}
	return order
}

func GenerateRankingTopNAdvancementRules(config RankingTopNAdvancementConfig) ([]AdvancementRule, error) {
	config = normalizeRankingTopNAdvancementConfig(config)
	if err := validateRankingTopNAdvancementConfig(config); err != nil {
		return nil, err
	}

	type rankingRuleDraft struct {
		id        string
		qualifier int
	}
	draftsByID := make(map[string]*rankingRuleDraft)
	ruleIDs := make([]string, 0)
	for _, slot := range config.Slots {
		if slot.Type != MatchSlotRankingTopN {
			continue
		}
		ruleID := slot.SourceID
		if ruleID == "" {
			ruleID = fmt.Sprintf("%s-1", config.RuleIDPrefix)
		}
		draft, exists := draftsByID[ruleID]
		if !exists {
			draft = &rankingRuleDraft{id: ruleID}
			draftsByID[ruleID] = draft
			ruleIDs = append(ruleIDs, ruleID)
		}
		if slot.Rank > draft.qualifier {
			draft.qualifier = slot.Rank
		}
	}

	rules := make([]AdvancementRule, 0, len(ruleIDs))
	for index, ruleID := range ruleIDs {
		draft := draftsByID[ruleID]
		rules = append(rules, AdvancementRule{
			ID:            draft.id,
			TournamentID:  config.TournamentID,
			FromStageID:   config.FromStageID,
			FromStageName: config.FromStageName,
			ToStageID:     config.ToStageID,
			ToStageName:   config.ToStageName,
			RuleType:      AdvancementRuleRankingTopN,
			Qualifiers:    draft.qualifier,
			Priority:      config.PriorityStart + index,
			Label:         fmt.Sprintf("Top %d ranking %s", draft.qualifier, config.FromStageName),
		})
	}

	return rules, nil
}

func normalizeKnockoutStageConfig(config KnockoutStageConfig) KnockoutStageConfig {
	config.TournamentID = strings.TrimSpace(config.TournamentID)
	config.StageID = strings.TrimSpace(config.StageID)
	config.StageName = strings.TrimSpace(config.StageName)
	config.StageType = strings.TrimSpace(config.StageType)
	config.MatchIDPrefix = strings.TrimSpace(config.MatchIDPrefix)
	for index := range config.Slots {
		config.Slots[index].Type = strings.TrimSpace(config.Slots[index].Type)
		config.Slots[index].SourceID = strings.TrimSpace(config.Slots[index].SourceID)
		config.Slots[index].Label = strings.TrimSpace(config.Slots[index].Label)
	}
	return config
}

func normalizeWinnerAdvancementConfig(config WinnerAdvancementConfig) WinnerAdvancementConfig {
	config.TournamentID = strings.TrimSpace(config.TournamentID)
	config.FromStageID = strings.TrimSpace(config.FromStageID)
	config.FromStageName = strings.TrimSpace(config.FromStageName)
	config.ToStageID = strings.TrimSpace(config.ToStageID)
	config.ToStageName = strings.TrimSpace(config.ToStageName)
	config.RuleIDPrefix = strings.TrimSpace(config.RuleIDPrefix)
	for index := range config.SourceMatches {
		config.SourceMatches[index].ID = strings.TrimSpace(config.SourceMatches[index].ID)
	}
	for index := range config.TargetMatches {
		config.TargetMatches[index].ID = strings.TrimSpace(config.TargetMatches[index].ID)
	}
	return config
}

func normalizeRankingTopNAdvancementConfig(config RankingTopNAdvancementConfig) RankingTopNAdvancementConfig {
	config.TournamentID = strings.TrimSpace(config.TournamentID)
	config.FromStageID = strings.TrimSpace(config.FromStageID)
	config.FromStageName = strings.TrimSpace(config.FromStageName)
	config.ToStageID = strings.TrimSpace(config.ToStageID)
	config.ToStageName = strings.TrimSpace(config.ToStageName)
	config.RuleIDPrefix = strings.TrimSpace(config.RuleIDPrefix)
	for index := range config.Slots {
		config.Slots[index].Type = strings.TrimSpace(config.Slots[index].Type)
		config.Slots[index].SourceID = strings.TrimSpace(config.Slots[index].SourceID)
		config.Slots[index].Label = strings.TrimSpace(config.Slots[index].Label)
	}
	return config
}

func validateKnockoutStageConfig(config KnockoutStageConfig) error {
	if config.TournamentID == "" || config.StageID == "" || config.StageName == "" || config.MatchIDPrefix == "" {
		return ErrInvalidInput
	}
	if config.MatchNumberStart <= 0 || len(config.Slots) < 2 || len(config.Slots)%2 != 0 {
		return ErrInvalidInput
	}
	for _, slot := range config.Slots {
		if slot.Label == "" {
			return ErrInvalidInput
		}
	}
	return nil
}

func validateWinnerAdvancementConfig(config WinnerAdvancementConfig) error {
	if config.TournamentID == "" || config.FromStageID == "" || config.ToStageID == "" || config.RuleIDPrefix == "" {
		return ErrInvalidInput
	}
	if len(config.SourceMatches) == 0 || len(config.SourceMatches)%2 != 0 || len(config.TargetMatches) != len(config.SourceMatches)/2 {
		return ErrInvalidInput
	}
	if config.PriorityStart <= 0 {
		return ErrInvalidInput
	}
	for _, match := range config.SourceMatches {
		if match.ID == "" || match.MatchNumber <= 0 {
			return ErrInvalidInput
		}
	}
	for _, match := range config.TargetMatches {
		if match.ID == "" || match.MatchNumber <= 0 {
			return ErrInvalidInput
		}
	}
	return nil
}

func validateRankingTopNAdvancementConfig(config RankingTopNAdvancementConfig) error {
	if config.TournamentID == "" || config.FromStageID == "" || config.ToStageID == "" || config.RuleIDPrefix == "" {
		return ErrInvalidInput
	}
	if config.PriorityStart <= 0 {
		return ErrInvalidInput
	}
	hasRankingSlot := false
	for _, slot := range config.Slots {
		if slot.Type != MatchSlotRankingTopN {
			continue
		}
		hasRankingSlot = true
		if slot.Rank <= 0 {
			return ErrInvalidInput
		}
	}
	if !hasRankingSlot {
		return ErrInvalidInput
	}
	return nil
}
