package domain

const (
	AdvancementRuleMatchWinner = "match_winner"
	AdvancementRuleMatchLoser  = "match_loser"
	MatchResultStatusFinal     = "final"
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
