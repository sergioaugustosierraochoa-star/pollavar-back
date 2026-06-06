package domain

import "sort"

const (
	AdvancementRuleMatchWinner  = "match_winner"
	AdvancementRuleMatchLoser   = "match_loser"
	AdvancementRuleTopNPerGroup = "top_n_per_group"
	MatchSlotGroupPosition      = "group_position"
	MatchResultStatusFinal      = "final"
)

func ResolveMatchAdvancementSlots(matches []Match, rules []AdvancementRule, results []MatchResult) []Match {
	resolved := make([]Match, len(matches))
	copy(resolved, matches)

	matchIndexes := make(map[string]int, len(resolved))
	for index, match := range resolved {
		matchIndexes[match.ID] = index
	}
	resultsByMatch := make(map[string]MatchResult, len(results))
	for _, result := range results {
		if result.ResultStatus == MatchResultStatusFinal {
			resultsByMatch[result.MatchID] = result
		}
	}
	resolveGroupPositionSlots(resolved, rules, resultsByMatch)

	for {
		changed := false
		resolvedTargets := make(map[string]struct{}, len(rules))
		for _, rule := range rules {
			if rule.RuleType != AdvancementRuleMatchWinner && rule.RuleType != AdvancementRuleMatchLoser {
				continue
			}
			targetKey := advancementTargetKey(rule)
			if _, alreadyResolved := resolvedTargets[targetKey]; alreadyResolved {
				continue
			}
			sourceIndex, hasSource := matchIndexes[rule.SourceMatchID]
			targetIndex, hasTarget := matchIndexes[rule.TargetMatchID]
			result, hasResult := resultsByMatch[rule.SourceMatchID]
			if !hasSource || !hasTarget || !hasResult {
				continue
			}

			team, ok := advancedTeam(resolved[sourceIndex], result, rule.RuleType)
			if !ok || team.ID == "" {
				continue
			}
			if assignAdvancedTeam(&resolved[targetIndex], rule.TargetSlot, team) {
				changed = true
			}
			resolvedTargets[targetKey] = struct{}{}
		}
		if !changed {
			break
		}
	}

	return resolved
}

type advancementStandingRow struct {
	Team           Team
	Points         int
	GoalsFor       int
	GoalsAgainst   int
	GoalDifference int
}

func resolveGroupPositionSlots(matches []Match, rules []AdvancementRule, resultsByMatch map[string]MatchResult) {
	topNRules := make([]AdvancementRule, 0)
	for _, rule := range rules {
		if rule.RuleType == AdvancementRuleTopNPerGroup && rule.Qualifiers > 0 {
			topNRules = append(topNRules, rule)
		}
	}
	if len(topNRules) == 0 {
		return
	}

	standingsByKey := make(map[string][]advancementStandingRow)
	for _, rule := range topNRules {
		groupIDs := groupIDsForStage(matches, rule.FromStageID)
		for _, groupID := range groupIDs {
			key := advancementGroupStandingKey(rule.FromStageID, groupID)
			if _, exists := standingsByKey[key]; exists {
				continue
			}
			rows, complete := advancementStandingRows(rule.FromStageID, groupID, rule.Qualifiers, matches, resultsByMatch)
			if complete {
				standingsByKey[key] = rows
			}
		}
	}

	for index := range matches {
		assignGroupPositionSlot(&matches[index], "home", topNRules, standingsByKey)
		assignGroupPositionSlot(&matches[index], "away", topNRules, standingsByKey)
	}
}

func groupIDsForStage(matches []Match, stageID string) []string {
	seen := make(map[string]struct{})
	groupIDs := make([]string, 0)
	for _, match := range matches {
		if match.StageID != stageID || match.GroupID == "" {
			continue
		}
		if _, exists := seen[match.GroupID]; exists {
			continue
		}
		seen[match.GroupID] = struct{}{}
		groupIDs = append(groupIDs, match.GroupID)
	}
	sort.Strings(groupIDs)
	return groupIDs
}

func advancementStandingRows(stageID string, groupID string, neededRanks int, matches []Match, resultsByMatch map[string]MatchResult) ([]advancementStandingRow, bool) {
	rowsByTeam := make(map[string]*advancementStandingRow)
	groupMatchCount := 0
	for _, match := range matches {
		if match.StageID != stageID || match.GroupID != groupID {
			continue
		}
		if match.HomeTeam.ID == "" || match.AwayTeam.ID == "" {
			return nil, false
		}
		result, ok := resultsByMatch[match.ID]
		if !ok {
			return nil, false
		}
		groupMatchCount++

		homeRow := advancementStandingRowForTeam(rowsByTeam, match.HomeTeam)
		awayRow := advancementStandingRowForTeam(rowsByTeam, match.AwayTeam)
		homeRow.GoalsFor += result.HomeScore
		homeRow.GoalsAgainst += result.AwayScore
		awayRow.GoalsFor += result.AwayScore
		awayRow.GoalsAgainst += result.HomeScore
		homeRow.GoalDifference = homeRow.GoalsFor - homeRow.GoalsAgainst
		awayRow.GoalDifference = awayRow.GoalsFor - awayRow.GoalsAgainst

		switch {
		case result.HomeScore > result.AwayScore:
			homeRow.Points += 3
		case result.HomeScore < result.AwayScore:
			awayRow.Points += 3
		default:
			homeRow.Points++
			awayRow.Points++
		}
	}
	if groupMatchCount == 0 || len(rowsByTeam) < 2 {
		return nil, false
	}

	rows := make([]advancementStandingRow, 0, len(rowsByTeam))
	for _, row := range rowsByTeam {
		rows = append(rows, *row)
	}
	sort.SliceStable(rows, func(i int, j int) bool {
		if rows[i].Points != rows[j].Points {
			return rows[i].Points > rows[j].Points
		}
		if rows[i].GoalDifference != rows[j].GoalDifference {
			return rows[i].GoalDifference > rows[j].GoalDifference
		}
		if rows[i].GoalsFor != rows[j].GoalsFor {
			return rows[i].GoalsFor > rows[j].GoalsFor
		}
		return rows[i].Team.ID < rows[j].Team.ID
	})
	if hasUnresolvedAdvancementStandingTie(rows, neededRanks) {
		return nil, false
	}

	return rows, true
}

func advancementStandingRowForTeam(rowsByTeam map[string]*advancementStandingRow, team Team) *advancementStandingRow {
	row, exists := rowsByTeam[team.ID]
	if exists {
		return row
	}

	row = &advancementStandingRow{Team: team}
	rowsByTeam[team.ID] = row
	return row
}

func hasUnresolvedAdvancementStandingTie(rows []advancementStandingRow, neededRanks int) bool {
	lastTieIndex := neededRanks
	if lastTieIndex >= len(rows) {
		lastTieIndex = len(rows) - 1
	}
	for index := 1; index <= lastTieIndex; index++ {
		if rows[index-1].Points == rows[index].Points &&
			rows[index-1].GoalDifference == rows[index].GoalDifference &&
			rows[index-1].GoalsFor == rows[index].GoalsFor {
			return true
		}
	}

	return false
}

func assignGroupPositionSlot(match *Match, targetSlot string, rules []AdvancementRule, standingsByKey map[string][]advancementStandingRow) bool {
	slot := match.HomeSlotConfig
	if targetSlot == "away" {
		slot = match.AwaySlotConfig
	}
	if slot.Type != MatchSlotGroupPosition || slot.Rank <= 0 {
		return false
	}
	for _, rule := range rules {
		if slot.Rank > rule.Qualifiers {
			continue
		}
		rows, ok := standingsByKey[advancementGroupStandingKey(rule.FromStageID, slot.SourceID)]
		if !ok || slot.Rank > len(rows) {
			continue
		}
		return assignAdvancedTeam(match, targetSlot, rows[slot.Rank-1].Team)
	}
	return false
}

func advancementGroupStandingKey(stageID string, groupID string) string {
	return stageID + ":" + groupID
}

func advancementTargetKey(rule AdvancementRule) string {
	return rule.TargetMatchID + ":" + rule.TargetSlot
}

func advancedTeam(match Match, result MatchResult, ruleType string) (Team, bool) {
	if result.HomeScore == result.AwayScore {
		return Team{}, false
	}
	homeWon := result.HomeScore > result.AwayScore
	if ruleType == AdvancementRuleMatchWinner {
		if homeWon {
			return match.HomeTeam, true
		}
		return match.AwayTeam, true
	}
	if homeWon {
		return match.AwayTeam, true
	}
	return match.HomeTeam, true
}

func assignAdvancedTeam(match *Match, targetSlot string, team Team) bool {
	switch targetSlot {
	case "home":
		if match.HomeTeam.ID == team.ID {
			return false
		}
		match.HomeTeam = team
		return true
	case "away":
		if match.AwayTeam.ID == team.ID {
			return false
		}
		match.AwayTeam = team
		return true
	default:
		return false
	}
}
