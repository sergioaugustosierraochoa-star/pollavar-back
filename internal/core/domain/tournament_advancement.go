package domain

import "sort"

const (
	AdvancementRuleMatchWinner          = "match_winner"
	AdvancementRuleMatchLoser           = "match_loser"
	AdvancementRuleTopNPerGroup         = "top_n_per_group"
	AdvancementRuleBestGroupRank        = "best_group_rank"
	AdvancementRuleRankingTopN          = "ranking_top_n"
	AdvancementRuleBye                  = "bye"
	MatchSlotGroupPosition              = "group_position"
	MatchSlotBestGroupRank              = "best_group_rank"
	MatchSlotRankingTopN                = "ranking_top_n"
	MatchSlotBye                        = "bye"
	MatchResultStatusFinal              = "final"
	AdvancementTiebreakerPoints         = "points"
	AdvancementTiebreakerGoalDifference = "goal_difference"
	AdvancementTiebreakerGoalsFor       = "goals_for"
	AdvancementTiebreakerGoalsAgainst   = "goals_against"
)

type AdvancementTiebreaker string

type AdvancementResolutionOptions struct {
	Tiebreakers       []AdvancementTiebreaker
	OfficialStandings []OfficialStanding
}

func ResolveMatchAdvancementSlots(matches []Match, rules []AdvancementRule, results []MatchResult) []Match {
	return ResolveMatchAdvancementSlotsWithOptions(matches, rules, results, AdvancementResolutionOptions{})
}

func ResolveMatchAdvancementSlotsWithOptions(matches []Match, rules []AdvancementRule, results []MatchResult, options AdvancementResolutionOptions) []Match {
	resolved := make([]Match, len(matches))
	copy(resolved, matches)
	tiebreakers, validTiebreakers := NormalizeAdvancementTiebreakers(options.Tiebreakers)
	officialStandings := normalizeOfficialStandings(options.OfficialStandings)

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
	if validTiebreakers {
		resolveGroupPositionSlots(resolved, rules, resultsByMatch, tiebreakers, officialStandings)
		resolveBestGroupRankSlots(resolved, rules, resultsByMatch, tiebreakers, officialStandings)
		resolveRankingTopNSlots(resolved, rules, resultsByMatch, tiebreakers, officialStandings)
	}

	for {
		changed := false
		resolvedTargets := make(map[string]struct{}, len(rules))
		for _, rule := range rules {
			if rule.RuleType != AdvancementRuleMatchWinner && rule.RuleType != AdvancementRuleMatchLoser && rule.RuleType != AdvancementRuleBye {
				continue
			}
			targetKey := advancementTargetKey(rule)
			if _, alreadyResolved := resolvedTargets[targetKey]; alreadyResolved {
				continue
			}
			sourceIndex, hasSource := matchIndexes[rule.SourceMatchID]
			targetIndex, hasTarget := matchIndexes[rule.TargetMatchID]
			result, hasResult := resultsByMatch[rule.SourceMatchID]
			if !hasSource || !hasTarget {
				continue
			}
			if rule.RuleType != AdvancementRuleBye && !hasResult {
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

func resolveGroupPositionSlots(matches []Match, rules []AdvancementRule, resultsByMatch map[string]MatchResult, tiebreakers []AdvancementTiebreaker, officialStandings map[string][]advancementStandingRow) {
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
			rows, complete := officialStandingRows(officialStandings, rule.FromStageID, groupID, rule.Qualifiers)
			if !complete {
				rows, complete = advancementStandingRows(rule.FromStageID, groupID, rule.Qualifiers, matches, resultsByMatch, tiebreakers)
			}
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

func normalizeOfficialStandings(standings []OfficialStanding) map[string][]advancementStandingRow {
	rowsByKey := make(map[string][]advancementStandingRow)
	for _, standing := range standings {
		if standing.StageID == "" || standing.Team.ID == "" || standing.Position <= 0 {
			continue
		}
		key := advancementGroupStandingKey(standing.StageID, standing.GroupID)
		rows := rowsByKey[key]
		rows = append(rows, advancementStandingRow{Team: standing.Team, Points: standing.Position})
		rowsByKey[key] = rows
	}
	for key, rows := range rowsByKey {
		sort.SliceStable(rows, func(i int, j int) bool {
			if rows[i].Points != rows[j].Points {
				return rows[i].Points < rows[j].Points
			}
			return rows[i].Team.ID < rows[j].Team.ID
		})
		rowsByKey[key] = rows
	}
	return rowsByKey
}

func officialStandingRows(standings map[string][]advancementStandingRow, stageID string, groupID string, neededRanks int) ([]advancementStandingRow, bool) {
	rows, ok := standings[advancementGroupStandingKey(stageID, groupID)]
	if !ok || neededRanks <= 0 || len(rows) < neededRanks {
		return nil, false
	}
	for index := 0; index < neededRanks; index++ {
		if rows[index].Points != index+1 {
			return nil, false
		}
	}
	return rows, true
}

func advancementStandingRows(stageID string, groupID string, neededRanks int, matches []Match, resultsByMatch map[string]MatchResult, tiebreakers []AdvancementTiebreaker) ([]advancementStandingRow, bool) {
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

		applyAdvancementStandingResult(rowsByTeam, match, result)
	}
	if groupMatchCount == 0 || len(rowsByTeam) < 2 {
		return nil, false
	}

	rows := make([]advancementStandingRow, 0, len(rowsByTeam))
	for _, row := range rowsByTeam {
		rows = append(rows, *row)
	}
	sortAdvancementStandingRows(rows, tiebreakers)
	if hasUnresolvedAdvancementStandingTie(rows, neededRanks, tiebreakers) {
		return nil, false
	}

	return rows, true
}

func advancementStageStandingRows(stageID string, neededRanks int, matches []Match, resultsByMatch map[string]MatchResult, tiebreakers []AdvancementTiebreaker) ([]advancementStandingRow, bool) {
	rowsByTeam := make(map[string]*advancementStandingRow)
	stageMatchCount := 0
	for _, match := range matches {
		if match.StageID != stageID {
			continue
		}
		if match.HomeTeam.ID == "" || match.AwayTeam.ID == "" {
			return nil, false
		}
		result, ok := resultsByMatch[match.ID]
		if !ok {
			return nil, false
		}
		stageMatchCount++
		applyAdvancementStandingResult(rowsByTeam, match, result)
	}
	if stageMatchCount == 0 || len(rowsByTeam) < 2 {
		return nil, false
	}

	rows := make([]advancementStandingRow, 0, len(rowsByTeam))
	for _, row := range rowsByTeam {
		rows = append(rows, *row)
	}
	sortAdvancementStandingRows(rows, tiebreakers)
	if hasUnresolvedAdvancementStandingTie(rows, neededRanks, tiebreakers) {
		return nil, false
	}

	return rows, true
}

func applyAdvancementStandingResult(rowsByTeam map[string]*advancementStandingRow, match Match, result MatchResult) {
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

func sortAdvancementStandingRows(rows []advancementStandingRow, tiebreakers []AdvancementTiebreaker) {
	sort.SliceStable(rows, func(i int, j int) bool {
		if comparison := compareAdvancementStandingRows(rows[i], rows[j], tiebreakers); comparison != 0 {
			return comparison < 0
		}
		return rows[i].Team.ID < rows[j].Team.ID
	})
}

func DefaultAdvancementTiebreakers() []AdvancementTiebreaker {
	return []AdvancementTiebreaker{
		AdvancementTiebreakerPoints,
		AdvancementTiebreakerGoalDifference,
		AdvancementTiebreakerGoalsFor,
	}
}

func NormalizeAdvancementTiebreakers(tiebreakers []AdvancementTiebreaker) ([]AdvancementTiebreaker, bool) {
	if len(tiebreakers) == 0 {
		return DefaultAdvancementTiebreakers(), true
	}

	normalized := make([]AdvancementTiebreaker, 0, len(tiebreakers))
	seen := make(map[AdvancementTiebreaker]bool, len(tiebreakers))
	for _, tiebreaker := range tiebreakers {
		switch tiebreaker {
		case AdvancementTiebreakerPoints,
			AdvancementTiebreakerGoalDifference,
			AdvancementTiebreakerGoalsFor,
			AdvancementTiebreakerGoalsAgainst:
			if seen[tiebreaker] {
				return nil, false
			}
			seen[tiebreaker] = true
			normalized = append(normalized, tiebreaker)
		default:
			return nil, false
		}
	}
	if len(normalized) == 0 {
		return nil, false
	}
	return normalized, true
}

func compareAdvancementStandingRows(left advancementStandingRow, right advancementStandingRow, tiebreakers []AdvancementTiebreaker) int {
	for _, tiebreaker := range tiebreakers {
		switch tiebreaker {
		case AdvancementTiebreakerPoints:
			if left.Points != right.Points {
				return compareDescending(left.Points, right.Points)
			}
		case AdvancementTiebreakerGoalDifference:
			if left.GoalDifference != right.GoalDifference {
				return compareDescending(left.GoalDifference, right.GoalDifference)
			}
		case AdvancementTiebreakerGoalsFor:
			if left.GoalsFor != right.GoalsFor {
				return compareDescending(left.GoalsFor, right.GoalsFor)
			}
		case AdvancementTiebreakerGoalsAgainst:
			if left.GoalsAgainst != right.GoalsAgainst {
				return compareAscending(left.GoalsAgainst, right.GoalsAgainst)
			}
		}
	}
	return 0
}

func compareDescending(left int, right int) int {
	if left > right {
		return -1
	}
	return 1
}

func compareAscending(left int, right int) int {
	if left < right {
		return -1
	}
	return 1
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

func hasUnresolvedAdvancementStandingTie(rows []advancementStandingRow, neededRanks int, tiebreakers []AdvancementTiebreaker) bool {
	lastTieIndex := neededRanks
	if lastTieIndex >= len(rows) {
		lastTieIndex = len(rows) - 1
	}
	for index := 1; index <= lastTieIndex; index++ {
		if compareAdvancementStandingRows(rows[index-1], rows[index], tiebreakers) == 0 {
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

func resolveBestGroupRankSlots(matches []Match, rules []AdvancementRule, resultsByMatch map[string]MatchResult, tiebreakers []AdvancementTiebreaker, officialStandings map[string][]advancementStandingRow) {
	bestRankRules := make([]AdvancementRule, 0)
	for _, rule := range rules {
		if rule.RuleType == AdvancementRuleBestGroupRank && rule.SourceRank > 0 && rule.Qualifiers > 0 {
			bestRankRules = append(bestRankRules, rule)
		}
	}
	if len(bestRankRules) == 0 {
		return
	}

	standingsByKey := make(map[string][]advancementStandingRow)
	for _, rule := range bestRankRules {
		groupIDs := groupIDsForStage(matches, rule.FromStageID)
		for _, groupID := range groupIDs {
			key := advancementGroupStandingKey(rule.FromStageID, groupID)
			if _, exists := standingsByKey[key]; exists {
				continue
			}
			rows, complete := officialStandingRows(officialStandings, rule.FromStageID, groupID, rule.SourceRank)
			if !complete {
				rows, complete = advancementStandingRows(rule.FromStageID, groupID, rule.SourceRank, matches, resultsByMatch, tiebreakers)
			}
			if complete {
				standingsByKey[key] = rows
			}
		}
	}

	bestRankRowsByRule := make(map[int][]advancementStandingRow)
	for ruleIndex, rule := range bestRankRules {
		rows, complete := bestGroupRankRows(rule, matches, standingsByKey, tiebreakers)
		if complete {
			bestRankRowsByRule[ruleIndex] = rows
		}
	}

	for index := range matches {
		assignBestGroupRankSlot(&matches[index], "home", bestRankRules, bestRankRowsByRule)
		assignBestGroupRankSlot(&matches[index], "away", bestRankRules, bestRankRowsByRule)
	}
}

func bestGroupRankRows(rule AdvancementRule, matches []Match, standingsByKey map[string][]advancementStandingRow, tiebreakers []AdvancementTiebreaker) ([]advancementStandingRow, bool) {
	groupIDs := groupIDsForStage(matches, rule.FromStageID)
	if len(groupIDs) == 0 {
		return nil, false
	}

	rows := make([]advancementStandingRow, 0, len(groupIDs))
	for _, groupID := range groupIDs {
		groupRows, ok := standingsByKey[advancementGroupStandingKey(rule.FromStageID, groupID)]
		if !ok || rule.SourceRank > len(groupRows) {
			return nil, false
		}
		rows = append(rows, groupRows[rule.SourceRank-1])
	}
	sortAdvancementStandingRows(rows, tiebreakers)
	if hasUnresolvedAdvancementStandingTie(rows, rule.Qualifiers, tiebreakers) {
		return nil, false
	}

	return rows, true
}

func assignBestGroupRankSlot(match *Match, targetSlot string, rules []AdvancementRule, rowsByRule map[int][]advancementStandingRow) bool {
	slot := match.HomeSlotConfig
	if targetSlot == "away" {
		slot = match.AwaySlotConfig
	}
	if slot.Type != MatchSlotBestGroupRank || slot.Rank <= 0 {
		return false
	}
	for ruleIndex, rule := range rules {
		if !bestGroupRankRuleMatchesSlot(slot, rule, len(rules)) {
			continue
		}
		if slot.Rank > rule.Qualifiers {
			continue
		}
		rows, ok := rowsByRule[ruleIndex]
		if !ok || slot.Rank > len(rows) {
			continue
		}
		return assignAdvancedTeam(match, targetSlot, rows[slot.Rank-1].Team)
	}
	return false
}

func bestGroupRankRuleMatchesSlot(slot MatchSlot, rule AdvancementRule, ruleCount int) bool {
	if slot.SourceID != "" {
		return slot.SourceID == rule.ID
	}
	return ruleCount == 1
}

func resolveRankingTopNSlots(matches []Match, rules []AdvancementRule, resultsByMatch map[string]MatchResult, tiebreakers []AdvancementTiebreaker, officialStandings map[string][]advancementStandingRow) {
	rankingRules := make([]AdvancementRule, 0)
	for _, rule := range rules {
		if rule.RuleType == AdvancementRuleRankingTopN && rule.Qualifiers > 0 {
			rankingRules = append(rankingRules, rule)
		}
	}
	if len(rankingRules) == 0 {
		return
	}

	rowsByRule := make(map[int][]advancementStandingRow)
	for ruleIndex, rule := range rankingRules {
		rows, complete := officialStandingRows(officialStandings, rule.FromStageID, "", rule.Qualifiers)
		if !complete {
			rows, complete = advancementStageStandingRows(rule.FromStageID, rule.Qualifiers, matches, resultsByMatch, tiebreakers)
		}
		if complete {
			rowsByRule[ruleIndex] = rows
		}
	}

	for index := range matches {
		assignRankingTopNSlot(&matches[index], "home", rankingRules, rowsByRule)
		assignRankingTopNSlot(&matches[index], "away", rankingRules, rowsByRule)
	}
}

func assignRankingTopNSlot(match *Match, targetSlot string, rules []AdvancementRule, rowsByRule map[int][]advancementStandingRow) bool {
	slot := match.HomeSlotConfig
	if targetSlot == "away" {
		slot = match.AwaySlotConfig
	}
	if slot.Type != MatchSlotRankingTopN || slot.Rank <= 0 {
		return false
	}
	for ruleIndex, rule := range rules {
		if !rankingTopNRuleMatchesSlot(slot, rule, len(rules)) {
			continue
		}
		if slot.Rank > rule.Qualifiers {
			continue
		}
		rows, ok := rowsByRule[ruleIndex]
		if !ok || slot.Rank > len(rows) {
			continue
		}
		return assignAdvancedTeam(match, targetSlot, rows[slot.Rank-1].Team)
	}
	return false
}

func rankingTopNRuleMatchesSlot(slot MatchSlot, rule AdvancementRule, ruleCount int) bool {
	if slot.SourceID != "" {
		return slot.SourceID == rule.ID
	}
	return ruleCount == 1
}

func advancementGroupStandingKey(stageID string, groupID string) string {
	return stageID + ":" + groupID
}

func advancementTargetKey(rule AdvancementRule) string {
	return rule.TargetMatchID + ":" + rule.TargetSlot
}

func advancedTeam(match Match, result MatchResult, ruleType string) (Team, bool) {
	if ruleType == AdvancementRuleBye {
		return byeTeam(match)
	}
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

func byeTeam(match Match) (Team, bool) {
	if match.HomeTeam.ID != "" && match.AwayTeam.ID == "" {
		return match.HomeTeam, true
	}
	if match.AwayTeam.ID != "" && match.HomeTeam.ID == "" {
		return match.AwayTeam, true
	}
	return Team{}, false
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
