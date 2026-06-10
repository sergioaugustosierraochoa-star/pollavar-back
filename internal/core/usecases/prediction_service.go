package usecases

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"pollavar-back/internal/core/domain"
	"pollavar-back/internal/core/ports"
)

type PredictionService struct {
	pools       ports.PoolRepository
	tournaments ports.TournamentRepository
	predictions ports.PredictionRepository
	now         func() time.Time
}

func NewPredictionService(pools ports.PoolRepository, predictions ports.PredictionRepository) PredictionService {
	return PredictionService{
		pools:       pools,
		predictions: predictions,
		now:         time.Now,
	}
}

func NewPredictionServiceWithTournaments(pools ports.PoolRepository, predictions ports.PredictionRepository, tournaments ports.TournamentRepository) PredictionService {
	service := NewPredictionService(pools, predictions)
	service.tournaments = tournaments
	return service
}

func (s PredictionService) SaveMatchPrediction(ctx context.Context, input ports.SaveMatchPredictionInput) (domain.Prediction, error) {
	poolID := strings.TrimSpace(input.PoolID)
	userID := strings.TrimSpace(input.UserID)
	matchID := strings.TrimSpace(input.MatchID)
	if poolID == "" || userID == "" || matchID == "" {
		return domain.Prediction{}, domain.ErrInvalidInput
	}
	if input.Outcome != "" && strings.TrimSpace(input.Outcome) == "" {
		return domain.Prediction{}, domain.ErrInvalidInput
	}
	if (input.HasScore || strings.TrimSpace(input.Outcome) == "") && (input.HomeScore < 0 || input.AwayScore < 0) {
		return domain.Prediction{}, domain.ErrInvalidInput
	}

	pool, err := s.pools.GetByIDForUser(ctx, poolID, userID)
	if err != nil {
		return domain.Prediction{}, err
	}
	if !isValidPredictionCloseHours(pool.PredictionCloseHoursBefore) {
		return domain.Prediction{}, domain.ErrInvalidInput
	}

	match, err := s.predictions.GetMatch(ctx, pool.TournamentID, matchID)
	if err != nil {
		return domain.Prediction{}, err
	}
	if match.StartsAt.IsZero() {
		return domain.Prediction{}, domain.ErrInvalidInput
	}
	settings, err := s.effectiveSettingsForMatch(ctx, pool, match, nil)
	if err != nil {
		return domain.Prediction{}, err
	}

	now := s.now().UTC()
	if isMatchPredictionClosed(match, pool.PredictionCloseHoursBefore, now) {
		return domain.Prediction{}, domain.ErrPredictionClosed
	}

	prediction, err := buildMatchPrediction(pool.ID, settings.PredictionMode, input, match.ID, now)
	if err != nil {
		return domain.Prediction{}, err
	}

	return s.predictions.Upsert(ctx, prediction)
}

func buildMatchPrediction(poolID string, predictionMode domain.PredictionMode, input ports.SaveMatchPredictionInput, matchID string, now time.Time) (domain.Prediction, error) {
	userID := strings.TrimSpace(input.UserID)
	outcomeInput := strings.TrimSpace(input.Outcome)
	hasScore := input.HasScore || (outcomeInput == "" && input.Outcome == "")
	if hasScore {
		if input.HomeScore < 0 || input.AwayScore < 0 || !predictionModeAllowsScore(predictionMode) {
			return domain.Prediction{}, domain.ErrInvalidInput
		}
		outcome := outcomeFromScore(input.HomeScore, input.AwayScore)
		if outcomeInput != "" {
			requestedOutcome := normalizeMatchOutcome(outcomeInput)
			if requestedOutcome == "" || requestedOutcome != outcome {
				return domain.Prediction{}, domain.ErrInvalidInput
			}
		}
		return domain.Prediction{
			PoolID:    poolID,
			UserID:    userID,
			MatchID:   matchID,
			HasScore:  true,
			HomeScore: input.HomeScore,
			AwayScore: input.AwayScore,
			Outcome:   outcome,
			CreatedAt: now,
			UpdatedAt: now,
		}, nil
	}

	outcome := normalizeMatchOutcome(outcomeInput)
	if outcome == "" || !predictionModeAllowsOutcomeInput(predictionMode) {
		return domain.Prediction{}, domain.ErrInvalidInput
	}

	return domain.Prediction{
		PoolID:    poolID,
		UserID:    userID,
		MatchID:   matchID,
		HasScore:  false,
		Outcome:   outcome,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

func (s PredictionService) SaveMatchResult(ctx context.Context, input ports.SaveMatchResultInput) (domain.MatchResult, error) {
	poolID := strings.TrimSpace(input.PoolID)
	userID := strings.TrimSpace(input.UserID)
	matchID := strings.TrimSpace(input.MatchID)
	resultStatus := normalizeMatchResultStatus(input.ResultStatus)
	if poolID == "" || userID == "" || matchID == "" || input.HomeScore < 0 || input.AwayScore < 0 || resultStatus == "" {
		return domain.MatchResult{}, domain.ErrInvalidInput
	}

	pool, normalizedUserID, err := requirePoolAdmin(ctx, s.pools, poolID, userID)
	if err != nil {
		return domain.MatchResult{}, err
	}
	if !isValidPredictionCloseHours(pool.PredictionCloseHoursBefore) {
		return domain.MatchResult{}, domain.ErrInvalidInput
	}

	match, err := s.predictions.GetMatch(ctx, pool.TournamentID, matchID)
	if err != nil {
		return domain.MatchResult{}, err
	}
	if match.StartsAt.IsZero() {
		return domain.MatchResult{}, domain.ErrInvalidInput
	}

	recordedAt := s.now().UTC()
	if !isMatchPredictionClosed(match, pool.PredictionCloseHoursBefore, recordedAt) {
		return domain.MatchResult{}, domain.ErrPredictionStillOpen
	}

	rules, err := s.pools.ListScoringRules(ctx, pool.ID)
	if err != nil {
		return domain.MatchResult{}, err
	}
	underdogBonuses, err := s.predictions.ListMatchUnderdogBonuses(ctx, pool.ID)
	if err != nil {
		return domain.MatchResult{}, err
	}
	predictions, err := s.predictions.ListByPoolMatch(ctx, pool.ID, match.ID)
	if err != nil {
		return domain.MatchResult{}, err
	}
	if _, err := s.ensurePredictionSnapshot(ctx, pool, match, predictions, recordedAt); err != nil {
		return domain.MatchResult{}, err
	}

	result := domain.MatchResult{
		PoolID:       pool.ID,
		MatchID:      match.ID,
		HomeScore:    input.HomeScore,
		AwayScore:    input.AwayScore,
		ResultStatus: resultStatus,
		RecordedAt:   recordedAt,
	}
	scoringRules := scoringRulesWithDefaults(rules)
	settings, err := s.effectiveSettingsForMatch(ctx, pool, match, scoringRules)
	if err != nil {
		return domain.MatchResult{}, err
	}
	underdogBonus := matchUnderdogBonusByMatch(underdogBonuses, match.ID)
	events := scoreMatchPredictions(pool, predictions, result, scoringRules, underdogBonus, settings, recordedAt)
	standingGroupID, standingEvents, err := s.scoreStandingPredictionEvents(ctx, pool, match, result, scoringRules, recordedAt)
	if err != nil {
		return domain.MatchResult{}, err
	}
	events = append(events, standingEvents...)

	return s.predictions.SaveMatchResultWithPointEvents(ctx, pool.ID, result, normalizedUserID, events, standingGroupID, underdogBonusForLock(underdogBonus, recordedAt))
}

func (s PredictionService) ListMatchUnderdogBonuses(ctx context.Context, poolID string, userID string) ([]domain.MatchUnderdogBonus, error) {
	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedUserID := strings.TrimSpace(userID)
	if normalizedPoolID == "" || normalizedUserID == "" {
		return nil, domain.ErrUnauthorized
	}

	pool, err := s.pools.GetByIDForUser(ctx, normalizedPoolID, normalizedUserID)
	if err != nil {
		return nil, err
	}

	return s.predictions.ListMatchUnderdogBonuses(ctx, pool.ID)
}

func (s PredictionService) SaveMatchUnderdogBonus(ctx context.Context, input ports.SaveMatchUnderdogBonusInput) (domain.MatchUnderdogBonus, error) {
	poolID := strings.TrimSpace(input.PoolID)
	userID := strings.TrimSpace(input.UserID)
	matchID := strings.TrimSpace(input.MatchID)
	if poolID == "" || userID == "" {
		return domain.MatchUnderdogBonus{}, domain.ErrUnauthorized
	}
	if matchID == "" {
		return domain.MatchUnderdogBonus{}, domain.ErrInvalidInput
	}

	pool, _, err := requirePoolAdmin(ctx, s.pools, poolID, userID)
	if err != nil {
		return domain.MatchUnderdogBonus{}, err
	}
	if !isValidPredictionCloseHours(pool.PredictionCloseHoursBefore) {
		return domain.MatchUnderdogBonus{}, domain.ErrInvalidInput
	}

	match, err := s.predictions.GetMatch(ctx, pool.TournamentID, matchID)
	if err != nil {
		return domain.MatchUnderdogBonus{}, err
	}
	if match.StartsAt.IsZero() {
		return domain.MatchUnderdogBonus{}, domain.ErrInvalidInput
	}
	now := s.now().UTC()
	if isMatchPredictionClosed(match, pool.PredictionCloseHoursBefore, now) {
		return domain.MatchUnderdogBonus{}, domain.ErrPredictionClosed
	}

	bonus, err := buildMatchUnderdogBonus(pool.ID, match.ID, input, now)
	if err != nil {
		return domain.MatchUnderdogBonus{}, err
	}

	return s.predictions.UpsertMatchUnderdogBonus(ctx, bonus)
}

func (s PredictionService) ListPredictionSettingsOverrides(ctx context.Context, poolID string, userID string) ([]domain.PredictionSettingsOverride, error) {
	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedUserID := strings.TrimSpace(userID)
	if normalizedPoolID == "" || normalizedUserID == "" {
		return nil, domain.ErrUnauthorized
	}

	pool, _, err := requirePoolAdmin(ctx, s.pools, normalizedPoolID, normalizedUserID)
	if err != nil {
		return nil, err
	}

	return s.pools.ListPredictionSettingsOverrides(ctx, pool.ID)
}

func (s PredictionService) UpdatePredictionSettingsOverrides(ctx context.Context, input ports.UpdatePredictionSettingsOverridesInput) ([]domain.PredictionSettingsOverride, error) {
	poolID := strings.TrimSpace(input.PoolID)
	userID := strings.TrimSpace(input.UserID)
	if poolID == "" || userID == "" {
		return nil, domain.ErrUnauthorized
	}

	pool, _, err := requirePoolAdmin(ctx, s.pools, poolID, userID)
	if err != nil {
		return nil, err
	}
	if !isValidPredictionCloseHours(pool.PredictionCloseHoursBefore) {
		return nil, domain.ErrInvalidInput
	}

	matches, err := s.predictions.ListMatches(ctx, pool.TournamentID)
	if err != nil {
		return nil, err
	}
	now := s.now().UTC()
	overrides, err := normalizePredictionSettingsOverrideInputs(input.Overrides, pool.ID, matches, pool.PredictionCloseHoursBefore, now)
	if err != nil {
		return nil, err
	}
	currentOverrides, err := s.pools.ListPredictionSettingsOverrides(ctx, pool.ID)
	if err != nil {
		return nil, err
	}
	if predictionSettingsModeOverridesChanged(currentOverrides, overrides) {
		hasActivity, err := s.predictions.HasPoolPredictionActivity(ctx, pool.ID)
		if err != nil {
			return nil, err
		}
		if hasActivity {
			return nil, domain.ErrPredictionSettingsLocked
		}
	}
	if predictionSettingsUnderdogOverridesChangedForClosedScope(currentOverrides, overrides, matches, pool.PredictionCloseHoursBefore, now) {
		return nil, domain.ErrPredictionClosed
	}

	return s.pools.ReplacePredictionSettingsOverrides(ctx, pool.ID, overrides)
}

func (s PredictionService) ListEffectiveMatchPredictionSettings(ctx context.Context, poolID string, userID string) ([]domain.EffectiveMatchPredictionSettings, error) {
	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedUserID := strings.TrimSpace(userID)
	if normalizedPoolID == "" || normalizedUserID == "" {
		return nil, domain.ErrUnauthorized
	}

	pool, err := s.pools.GetByIDForUser(ctx, normalizedPoolID, normalizedUserID)
	if err != nil {
		return nil, err
	}

	matches, err := s.predictions.ListMatches(ctx, pool.TournamentID)
	if err != nil {
		return nil, err
	}
	rules, err := s.pools.ListScoringRules(ctx, pool.ID)
	if err != nil {
		return nil, err
	}
	overrides, err := s.pools.ListPredictionSettingsOverrides(ctx, pool.ID)
	if err != nil {
		return nil, err
	}

	sort.Slice(matches, func(i int, j int) bool {
		if matches[i].MatchNumber != matches[j].MatchNumber {
			return matches[i].MatchNumber < matches[j].MatchNumber
		}
		return matches[i].ID < matches[j].ID
	})
	scoringRules := scoringRulesWithDefaults(rules)
	settings := make([]domain.EffectiveMatchPredictionSettings, 0, len(matches))
	for _, match := range matches {
		settings = append(settings, effectiveMatchPredictionSettings(pool, match, scoringRules, overrides))
	}

	return settings, nil
}

func (s PredictionService) ListGlobalPredictionTemplates(ctx context.Context, poolID string, userID string) ([]domain.GlobalPredictionTemplate, error) {
	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedUserID := strings.TrimSpace(userID)
	if normalizedPoolID == "" || normalizedUserID == "" {
		return nil, domain.ErrUnauthorized
	}

	pool, _, err := requirePoolAdmin(ctx, s.pools, normalizedPoolID, normalizedUserID)
	if err != nil {
		return nil, err
	}

	sport, err := s.globalPredictionSport(ctx, pool)
	if err != nil {
		return nil, err
	}

	return s.globalPredictionTemplates(ctx, resolvedPoolID(pool, normalizedPoolID), sport, false)
}

func (s PredictionService) SaveGlobalPredictionTemplate(ctx context.Context, input ports.GlobalPredictionTemplateInput) (domain.GlobalPredictionTemplate, error) {
	poolID := strings.TrimSpace(input.PoolID)
	userID := strings.TrimSpace(input.UserID)
	if poolID == "" || userID == "" {
		return domain.GlobalPredictionTemplate{}, domain.ErrUnauthorized
	}

	pool, _, err := requirePoolAdmin(ctx, s.pools, poolID, userID)
	if err != nil {
		return domain.GlobalPredictionTemplate{}, err
	}

	now := s.now().UTC()
	template, err := normalizeGlobalPredictionTemplateInput(input, resolvedPoolID(pool, poolID), now)
	if err != nil {
		return domain.GlobalPredictionTemplate{}, err
	}

	return s.predictions.UpsertGlobalPredictionTemplate(ctx, template)
}

func (s PredictionService) ListGlobalPredictionDefinitions(ctx context.Context, poolID string, userID string) ([]domain.GlobalPredictionDefinition, error) {
	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedUserID := strings.TrimSpace(userID)
	if normalizedPoolID == "" || normalizedUserID == "" {
		return nil, domain.ErrUnauthorized
	}

	pool, err := s.pools.GetByIDForUser(ctx, normalizedPoolID, normalizedUserID)
	if err != nil {
		return nil, err
	}

	return s.globalPredictionDefinitions(ctx, pool, false)
}

func (s PredictionService) UpdateGlobalPredictionDefinitions(ctx context.Context, input ports.UpdateGlobalPredictionDefinitionsInput) ([]domain.GlobalPredictionDefinition, error) {
	poolID := strings.TrimSpace(input.PoolID)
	userID := strings.TrimSpace(input.UserID)
	if poolID == "" || userID == "" {
		return nil, domain.ErrUnauthorized
	}

	pool, _, err := requirePoolAdmin(ctx, s.pools, poolID, userID)
	if err != nil {
		return nil, err
	}

	currentDefinitions, err := s.globalPredictionDefinitions(ctx, pool, false)
	if err != nil {
		return nil, err
	}

	now := s.now().UTC()
	definitions, err := normalizeGlobalPredictionDefinitionInputs(pool.ID, input.Definitions, now)
	if err != nil {
		return nil, err
	}
	if err := s.ensureGlobalDefinitionValueTypeChangesAllowed(ctx, pool.ID, currentDefinitions, definitions); err != nil {
		return nil, err
	}

	return s.predictions.ReplaceGlobalPredictionDefinitions(ctx, pool.ID, definitions)
}

func (s PredictionService) ListUserGlobalPredictions(ctx context.Context, poolID string, userID string) ([]domain.GlobalPrediction, error) {
	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedUserID := strings.TrimSpace(userID)
	if normalizedPoolID == "" || normalizedUserID == "" {
		return nil, domain.ErrUnauthorized
	}

	pool, err := s.pools.GetByIDForUser(ctx, normalizedPoolID, normalizedUserID)
	if err != nil {
		return nil, err
	}

	return s.predictions.ListGlobalPredictionsByPoolUser(ctx, pool.ID, normalizedUserID)
}

func (s PredictionService) SaveGlobalPrediction(ctx context.Context, input ports.SaveGlobalPredictionInput) (domain.GlobalPrediction, error) {
	poolID := strings.TrimSpace(input.PoolID)
	userID := strings.TrimSpace(input.UserID)
	definitionCode := normalizeGlobalPredictionCode(input.DefinitionCode)
	if poolID == "" || userID == "" {
		return domain.GlobalPrediction{}, domain.ErrUnauthorized
	}
	if definitionCode == "" {
		return domain.GlobalPrediction{}, domain.ErrInvalidInput
	}

	pool, err := s.pools.GetByIDForUser(ctx, poolID, userID)
	if err != nil {
		return domain.GlobalPrediction{}, err
	}
	definition, err := s.globalPredictionDefinitionByCode(ctx, pool, definitionCode, true)
	if err != nil {
		return domain.GlobalPrediction{}, err
	}
	if !definition.Enabled {
		return domain.GlobalPrediction{}, domain.ErrInvalidInput
	}
	now := s.now().UTC()
	if definition.ClosesAt != nil && !now.Before(definition.ClosesAt.UTC()) {
		return domain.GlobalPrediction{}, domain.ErrPredictionClosed
	}

	prediction, err := buildGlobalPrediction(pool.ID, userID, definition, input, now)
	if err != nil {
		return domain.GlobalPrediction{}, err
	}

	return s.predictions.UpsertGlobalPrediction(ctx, prediction)
}

func (s PredictionService) ListGlobalPredictionResults(ctx context.Context, poolID string, userID string) ([]domain.GlobalPredictionResult, error) {
	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedUserID := strings.TrimSpace(userID)
	if normalizedPoolID == "" || normalizedUserID == "" {
		return nil, domain.ErrUnauthorized
	}

	pool, err := s.pools.GetByIDForUser(ctx, normalizedPoolID, normalizedUserID)
	if err != nil {
		return nil, err
	}

	return s.predictions.ListGlobalPredictionResults(ctx, pool.ID)
}

func (s PredictionService) SaveGlobalPredictionResult(ctx context.Context, input ports.SaveGlobalPredictionResultInput) (domain.GlobalPredictionResult, error) {
	poolID := strings.TrimSpace(input.PoolID)
	userID := strings.TrimSpace(input.UserID)
	definitionCode := normalizeGlobalPredictionCode(input.DefinitionCode)
	if poolID == "" || userID == "" {
		return domain.GlobalPredictionResult{}, domain.ErrUnauthorized
	}
	if definitionCode == "" {
		return domain.GlobalPredictionResult{}, domain.ErrInvalidInput
	}

	pool, normalizedUserID, err := requirePoolAdmin(ctx, s.pools, poolID, userID)
	if err != nil {
		return domain.GlobalPredictionResult{}, err
	}
	definition, err := s.globalPredictionDefinitionByCode(ctx, pool, definitionCode, true)
	if err != nil {
		return domain.GlobalPredictionResult{}, err
	}
	if !definition.Enabled {
		return domain.GlobalPredictionResult{}, domain.ErrInvalidInput
	}

	recordedAt := s.now().UTC()
	if definition.ClosesAt == nil || recordedAt.Before(definition.ClosesAt.UTC()) {
		return domain.GlobalPredictionResult{}, domain.ErrPredictionStillOpen
	}

	result, err := s.buildGlobalPredictionResult(ctx, pool, normalizedUserID, definition, input, recordedAt)
	if err != nil {
		return domain.GlobalPredictionResult{}, err
	}
	predictions, err := s.predictions.ListGlobalPredictionsByPoolDefinition(ctx, pool.ID, definition.ID)
	if err != nil {
		return domain.GlobalPredictionResult{}, err
	}
	aliases, err := s.predictions.ListGlobalPredictionAliases(ctx, pool.ID, definition.ID)
	if err != nil {
		return domain.GlobalPredictionResult{}, err
	}
	events := scoreGlobalPredictions(definition, predictions, result, aliases, recordedAt)

	return s.predictions.SaveGlobalPredictionResultWithPointEvents(ctx, pool.ID, result, normalizedUserID, events)
}

func (s PredictionService) buildGlobalPredictionResult(ctx context.Context, pool domain.Pool, userID string, definition domain.GlobalPredictionDefinition, input ports.SaveGlobalPredictionResultInput, recordedAt time.Time) (domain.GlobalPredictionResult, error) {
	resolutionMode, err := s.globalPredictionResolutionMode(ctx, pool, definition.Code)
	if err != nil {
		return domain.GlobalPredictionResult{}, err
	}
	if resolutionMode == domain.GlobalPredictionResolutionAutomatic {
		return s.buildAutomaticGlobalPredictionResult(ctx, pool, userID, definition, recordedAt)
	}

	return buildGlobalPredictionResult(pool.ID, userID, definition, input, recordedAt)
}

func (s PredictionService) buildAutomaticGlobalPredictionResult(ctx context.Context, pool domain.Pool, userID string, definition domain.GlobalPredictionDefinition, recordedAt time.Time) (domain.GlobalPredictionResult, error) {
	matches, err := s.predictions.ListMatches(ctx, pool.TournamentID)
	if err != nil {
		return domain.GlobalPredictionResult{}, err
	}
	results, err := s.predictions.ListMatchResults(ctx, pool.ID)
	if err != nil {
		return domain.GlobalPredictionResult{}, err
	}

	teamID, err := resolveAutomaticGlobalPredictionTeamID(definition.Code, matches, results)
	if err != nil {
		return domain.GlobalPredictionResult{}, err
	}

	return buildGlobalPredictionResult(pool.ID, userID, definition, ports.SaveGlobalPredictionResultInput{ValueText: teamID}, recordedAt)
}

func (s PredictionService) GetGlobalPredictionAnswerSummary(ctx context.Context, poolID string, userID string, definitionCode string) (domain.GlobalPredictionAnswerSummary, error) {
	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedUserID := strings.TrimSpace(userID)
	normalizedDefinitionCode := normalizeGlobalPredictionCode(definitionCode)
	if normalizedPoolID == "" || normalizedUserID == "" {
		return domain.GlobalPredictionAnswerSummary{}, domain.ErrUnauthorized
	}
	if normalizedDefinitionCode == "" {
		return domain.GlobalPredictionAnswerSummary{}, domain.ErrInvalidInput
	}

	pool, _, err := requirePoolAdmin(ctx, s.pools, normalizedPoolID, normalizedUserID)
	if err != nil {
		return domain.GlobalPredictionAnswerSummary{}, err
	}
	definition, err := s.globalPredictionDefinitionByCode(ctx, pool, normalizedDefinitionCode, true)
	if err != nil {
		return domain.GlobalPredictionAnswerSummary{}, err
	}
	if !globalPredictionValueTypeAllowsAliases(definition.ValueType) {
		return domain.GlobalPredictionAnswerSummary{}, domain.ErrInvalidInput
	}

	predictions, err := s.predictions.ListGlobalPredictionsByPoolDefinition(ctx, pool.ID, definition.ID)
	if err != nil {
		return domain.GlobalPredictionAnswerSummary{}, err
	}
	results, err := s.predictions.ListGlobalPredictionResults(ctx, pool.ID)
	if err != nil {
		return domain.GlobalPredictionAnswerSummary{}, err
	}
	aliases, err := s.predictions.ListGlobalPredictionAliases(ctx, pool.ID, definition.ID)
	if err != nil {
		return domain.GlobalPredictionAnswerSummary{}, err
	}
	result := globalPredictionResultByDefinitionID(results, definition.ID)

	return buildGlobalPredictionAnswerSummary(pool.ID, definition, predictions, result, aliases), nil
}

func (s PredictionService) UpdateGlobalPredictionAliases(ctx context.Context, input ports.UpdateGlobalPredictionAliasesInput) (domain.GlobalPredictionAnswerSummary, error) {
	poolID := strings.TrimSpace(input.PoolID)
	userID := strings.TrimSpace(input.UserID)
	definitionCode := normalizeGlobalPredictionCode(input.DefinitionCode)
	if poolID == "" || userID == "" {
		return domain.GlobalPredictionAnswerSummary{}, domain.ErrUnauthorized
	}
	if definitionCode == "" {
		return domain.GlobalPredictionAnswerSummary{}, domain.ErrInvalidInput
	}

	pool, normalizedUserID, err := requirePoolAdmin(ctx, s.pools, poolID, userID)
	if err != nil {
		return domain.GlobalPredictionAnswerSummary{}, err
	}
	definition, err := s.globalPredictionDefinitionByCode(ctx, pool, definitionCode, true)
	if err != nil {
		return domain.GlobalPredictionAnswerSummary{}, err
	}
	if !globalPredictionValueTypeAllowsAliases(definition.ValueType) {
		return domain.GlobalPredictionAnswerSummary{}, domain.ErrInvalidInput
	}
	results, err := s.predictions.ListGlobalPredictionResults(ctx, pool.ID)
	if err != nil {
		return domain.GlobalPredictionAnswerSummary{}, err
	}
	result := globalPredictionResultByDefinitionID(results, definition.ID)
	if result == nil || result.ValueText == "" {
		return domain.GlobalPredictionAnswerSummary{}, domain.ErrInvalidInput
	}
	now := s.now().UTC()
	aliases, err := normalizeGlobalPredictionAliases(input.AliasValues, pool.ID, normalizedUserID, definition, *result, now)
	if err != nil {
		return domain.GlobalPredictionAnswerSummary{}, err
	}
	predictions, err := s.predictions.ListGlobalPredictionsByPoolDefinition(ctx, pool.ID, definition.ID)
	if err != nil {
		return domain.GlobalPredictionAnswerSummary{}, err
	}
	events := scoreGlobalPredictions(definition, predictions, *result, aliases, now)
	savedAliases, err := s.predictions.ReplaceGlobalPredictionAliasesWithPointEvents(ctx, pool.ID, definition.ID, comparableGlobalText(result.ValueText), aliases, normalizedUserID, events)
	if err != nil {
		return domain.GlobalPredictionAnswerSummary{}, err
	}

	return buildGlobalPredictionAnswerSummary(pool.ID, definition, predictions, result, savedAliases), nil
}

func (s PredictionService) GetGlobalPredictionPrizePreview(ctx context.Context, poolID string, userID string) (domain.GlobalPredictionPrizePreview, error) {
	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedUserID := strings.TrimSpace(userID)
	if normalizedPoolID == "" || normalizedUserID == "" {
		return domain.GlobalPredictionPrizePreview{}, domain.ErrUnauthorized
	}

	pool, err := s.pools.GetByIDForUser(ctx, normalizedPoolID, normalizedUserID)
	if err != nil {
		return domain.GlobalPredictionPrizePreview{}, err
	}
	resolvedID := resolvedPoolID(pool, normalizedPoolID)
	pool.ID = resolvedID

	definitions, err := s.globalPredictionDefinitions(ctx, pool, false)
	if err != nil {
		return domain.GlobalPredictionPrizePreview{}, err
	}
	results, err := s.predictions.ListGlobalPredictionResults(ctx, resolvedID)
	if err != nil {
		return domain.GlobalPredictionPrizePreview{}, err
	}
	payments, err := s.pools.ListPayments(ctx, resolvedID)
	if err != nil {
		return domain.GlobalPredictionPrizePreview{}, err
	}

	preview := domain.GlobalPredictionPrizePreview{
		PoolID:              resolvedID,
		Currency:            normalizePoolCurrency(pool.Currency),
		ConfirmedTotalCents: confirmedPaymentTotalCents(payments),
	}
	preview.PrizePoolPercentage, preview.PrizePoolTotalCents, preview.AdminFeeCents = calculatePrizePoolTotals(
		preview.ConfirmedTotalCents,
		pool.PrizePoolPercentage,
	)
	resultsByCode := globalPredictionResultsByCode(results)
	participantsByUserID := poolParticipantsByUserID(pool.Participants)
	for _, definition := range definitions {
		if !definition.Enabled || !definition.PrizeEnabled {
			continue
		}
		prize := domain.GlobalPredictionPrize{
			DefinitionID:          definition.ID,
			Code:                  definition.Code,
			Label:                 definition.Label,
			PrizeType:             definition.PrizeType,
			PrizeFixedAmountCents: definition.PrizeFixedAmountCents,
			PrizePercentage:       definition.PrizePercentage,
			PrizeSharePolicy:      definition.PrizeSharePolicy,
			EstimatedTotalCents:   globalPredictionPrizeTotalCents(definition, preview.PrizePoolTotalCents),
		}
		result, resultRecorded := resultsByCode[definition.Code]
		prize.ResultRecorded = resultRecorded
		if resultRecorded {
			predictions, err := s.predictions.ListGlobalPredictionsByPoolDefinition(ctx, resolvedID, definition.ID)
			if err != nil {
				return domain.GlobalPredictionPrizePreview{}, err
			}
			aliases, err := s.predictions.ListGlobalPredictionAliases(ctx, resolvedID, definition.ID)
			if err != nil {
				return domain.GlobalPredictionPrizePreview{}, err
			}
			prize.Winners = globalPredictionPrizeWinners(predictions, result, aliases, participantsByUserID, prize.EstimatedTotalCents)
		}
		preview.Prizes = append(preview.Prizes, prize)
	}

	return preview, nil
}

func (s PredictionService) GeneratePredictionSnapshot(ctx context.Context, poolID string, userID string, matchID string) (domain.PredictionSnapshot, error) {
	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedUserID := strings.TrimSpace(userID)
	normalizedMatchID := strings.TrimSpace(matchID)
	if normalizedPoolID == "" || normalizedUserID == "" || normalizedMatchID == "" {
		return domain.PredictionSnapshot{}, domain.ErrUnauthorized
	}

	pool, _, err := requirePoolAdmin(ctx, s.pools, normalizedPoolID, normalizedUserID)
	if err != nil {
		return domain.PredictionSnapshot{}, err
	}
	if !isValidPredictionCloseHours(pool.PredictionCloseHoursBefore) {
		return domain.PredictionSnapshot{}, domain.ErrInvalidInput
	}

	match, err := s.predictions.GetMatch(ctx, pool.TournamentID, normalizedMatchID)
	if err != nil {
		return domain.PredictionSnapshot{}, err
	}
	if match.StartsAt.IsZero() {
		return domain.PredictionSnapshot{}, domain.ErrInvalidInput
	}

	generatedAt := s.now().UTC()
	if !isMatchPredictionClosed(match, pool.PredictionCloseHoursBefore, generatedAt) {
		return domain.PredictionSnapshot{}, domain.ErrPredictionStillOpen
	}

	predictions, err := s.predictions.ListByPoolMatch(ctx, pool.ID, match.ID)
	if err != nil {
		return domain.PredictionSnapshot{}, err
	}

	return s.ensurePredictionSnapshot(ctx, pool, match, predictions, generatedAt)
}

func (s PredictionService) GetPredictionSnapshot(ctx context.Context, poolID string, userID string, matchID string) (domain.PredictionSnapshot, error) {
	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedUserID := strings.TrimSpace(userID)
	normalizedMatchID := strings.TrimSpace(matchID)
	if normalizedPoolID == "" || normalizedUserID == "" || normalizedMatchID == "" {
		return domain.PredictionSnapshot{}, domain.ErrUnauthorized
	}

	pool, err := s.pools.GetByIDForUser(ctx, normalizedPoolID, normalizedUserID)
	if err != nil {
		return domain.PredictionSnapshot{}, err
	}
	if !isValidPredictionCloseHours(pool.PredictionCloseHoursBefore) {
		return domain.PredictionSnapshot{}, domain.ErrInvalidInput
	}

	match, err := s.predictions.GetMatch(ctx, pool.TournamentID, normalizedMatchID)
	if err != nil {
		return domain.PredictionSnapshot{}, err
	}
	if match.StartsAt.IsZero() {
		return domain.PredictionSnapshot{}, domain.ErrInvalidInput
	}

	generatedAt := s.now().UTC()
	if !isMatchPredictionClosed(match, pool.PredictionCloseHoursBefore, generatedAt) {
		return domain.PredictionSnapshot{}, domain.ErrPredictionStillOpen
	}

	predictions, err := s.predictions.ListByPoolMatch(ctx, pool.ID, match.ID)
	if err != nil {
		return domain.PredictionSnapshot{}, err
	}

	return s.ensurePredictionSnapshot(ctx, pool, match, predictions, generatedAt)
}

func (s PredictionService) ListMatchResultAuditLogs(ctx context.Context, poolID string, userID string, matchID string) ([]domain.MatchResultAuditLog, error) {
	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedUserID := strings.TrimSpace(userID)
	normalizedMatchID := strings.TrimSpace(matchID)
	if normalizedPoolID == "" || normalizedUserID == "" || normalizedMatchID == "" {
		return nil, domain.ErrUnauthorized
	}

	pool, _, err := requirePoolAdmin(ctx, s.pools, normalizedPoolID, normalizedUserID)
	if err != nil {
		return nil, err
	}

	match, err := s.predictions.GetMatch(ctx, pool.TournamentID, normalizedMatchID)
	if err != nil {
		return nil, err
	}

	return s.predictions.ListMatchResultAuditLogs(ctx, pool.ID, match.ID)
}

func (s PredictionService) ListAuditLogs(ctx context.Context, input ports.ListAuditLogsInput) ([]domain.AuditLog, error) {
	pool, _, err := requirePoolAdmin(ctx, s.pools, input.PoolID, input.UserID)
	if err != nil {
		return nil, err
	}
	if input.From != nil && input.To != nil && input.From.After(*input.To) {
		return nil, domain.ErrInvalidInput
	}

	filter := domain.AuditLogFilter{
		EntityType: strings.TrimSpace(input.EntityType),
		Action:     strings.TrimSpace(input.Action),
		ActorID:    strings.TrimSpace(input.ActorID),
		From:       input.From,
		To:         input.To,
		Limit:      input.Limit,
	}
	if filter.Limit <= 0 || filter.Limit > 500 {
		filter.Limit = 100
	}

	return s.predictions.ListAuditLogs(ctx, pool.ID, filter)
}

func (s PredictionService) RecalculatePool(ctx context.Context, input ports.RecalculatePoolInput) (domain.AuditLog, error) {
	pool, normalizedUserID, err := requirePoolAdmin(ctx, s.pools, input.PoolID, input.UserID)
	if err != nil {
		return domain.AuditLog{}, err
	}
	reason := strings.TrimSpace(input.Reason)
	if reason == "" {
		return domain.AuditLog{}, domain.ErrInvalidInput
	}

	summary, err := s.recalculatePoolPointEvents(ctx, pool, normalizedUserID)
	if err != nil {
		return domain.AuditLog{}, err
	}
	metadata, err := json.Marshal(map[string]string{
		"pool_id":                  pool.ID,
		"reason":                   reason,
		"match_results_processed":  strconv.Itoa(summary.matchResultsProcessed),
		"global_results_processed": strconv.Itoa(summary.globalResultsProcessed),
		"point_events_generated":   strconv.Itoa(summary.pointEventsGenerated),
	})
	if err != nil {
		return domain.AuditLog{}, err
	}
	return s.predictions.InsertPoolAuditLog(ctx, pool.ID, normalizedUserID, "pool_recalculation_requested", string(metadata))
}

type recalculationSummary struct {
	matchResultsProcessed  int
	globalResultsProcessed int
	pointEventsGenerated   int
}

func (s PredictionService) recalculatePoolPointEvents(ctx context.Context, pool domain.Pool, userID string) (recalculationSummary, error) {
	if !isValidPredictionCloseHours(pool.PredictionCloseHoursBefore) {
		return recalculationSummary{}, domain.ErrInvalidInput
	}

	rules, err := s.pools.ListScoringRules(ctx, pool.ID)
	if err != nil {
		return recalculationSummary{}, err
	}
	scoringRules := scoringRulesWithDefaults(rules)
	matches, err := s.predictions.ListMatches(ctx, pool.TournamentID)
	if err != nil {
		return recalculationSummary{}, err
	}
	matchesByID := make(map[string]domain.Match, len(matches))
	for _, match := range matches {
		matchesByID[match.ID] = match
	}
	underdogBonuses, err := s.predictions.ListMatchUnderdogBonuses(ctx, pool.ID)
	if err != nil {
		return recalculationSummary{}, err
	}
	matchResults, err := s.predictions.ListMatchResults(ctx, pool.ID)
	if err != nil {
		return recalculationSummary{}, err
	}

	summary := recalculationSummary{}
	recalculatedAt := s.now().UTC()
	for _, result := range matchResults {
		match, exists := matchesByID[result.MatchID]
		if !exists {
			return recalculationSummary{}, domain.ErrMatchNotFound
		}
		predictions, err := s.predictions.ListByPoolMatch(ctx, pool.ID, match.ID)
		if err != nil {
			return recalculationSummary{}, err
		}
		settings, err := s.effectiveSettingsForMatch(ctx, pool, match, scoringRules)
		if err != nil {
			return recalculationSummary{}, err
		}
		underdogBonus := matchUnderdogBonusByMatch(underdogBonuses, match.ID)
		events := scoreMatchPredictions(pool, predictions, result, scoringRules, underdogBonus, settings, recalculatedAt)
		standingGroupID, standingEvents, err := s.scoreStandingPredictionEvents(ctx, pool, match, result, scoringRules, recalculatedAt)
		if err != nil {
			return recalculationSummary{}, err
		}
		events = append(events, standingEvents...)
		if _, err := s.predictions.SaveMatchResultWithPointEvents(ctx, pool.ID, result, userID, events, standingGroupID, underdogBonusForLock(underdogBonus, recalculatedAt)); err != nil {
			return recalculationSummary{}, err
		}
		summary.matchResultsProcessed++
		summary.pointEventsGenerated += len(events)
	}

	definitions, err := s.predictions.ListGlobalPredictionDefinitions(ctx, pool.ID)
	if err != nil {
		return recalculationSummary{}, err
	}
	definitionsByID := make(map[string]domain.GlobalPredictionDefinition, len(definitions))
	for _, definition := range definitions {
		definitionsByID[definition.ID] = definition
	}
	globalResults, err := s.predictions.ListGlobalPredictionResults(ctx, pool.ID)
	if err != nil {
		return recalculationSummary{}, err
	}
	for _, result := range globalResults {
		definition, exists := definitionsByID[result.DefinitionID]
		if !exists {
			return recalculationSummary{}, domain.ErrInvalidInput
		}
		predictions, err := s.predictions.ListGlobalPredictionsByPoolDefinition(ctx, pool.ID, definition.ID)
		if err != nil {
			return recalculationSummary{}, err
		}
		aliases, err := s.predictions.ListGlobalPredictionAliases(ctx, pool.ID, definition.ID)
		if err != nil {
			return recalculationSummary{}, err
		}
		events := scoreGlobalPredictions(definition, predictions, result, aliases, recalculatedAt)
		if _, err := s.predictions.SaveGlobalPredictionResultWithPointEvents(ctx, pool.ID, result, userID, events); err != nil {
			return recalculationSummary{}, err
		}
		summary.globalResultsProcessed++
		summary.pointEventsGenerated += len(events)
	}

	return summary, nil
}

func (s PredictionService) ListPredictionReportRows(ctx context.Context, poolID string, userID string) ([]domain.PredictionReportRow, error) {
	pool, _, err := requirePoolAdmin(ctx, s.pools, poolID, userID)
	if err != nil {
		return nil, err
	}

	return s.predictions.ListPredictionReportRows(ctx, pool.ID)
}

func (s PredictionService) ListUserPredictions(ctx context.Context, poolID string, userID string) ([]domain.Prediction, error) {
	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedUserID := strings.TrimSpace(userID)
	if normalizedPoolID == "" || normalizedUserID == "" {
		return nil, domain.ErrUnauthorized
	}

	pool, err := s.pools.GetByIDForUser(ctx, normalizedPoolID, normalizedUserID)
	if err != nil {
		return nil, err
	}

	return s.predictions.ListByPoolUser(ctx, pool.ID, normalizedUserID)
}

func (s PredictionService) GetPredictionSummary(ctx context.Context, poolID string, userID string) (domain.PredictionSummary, error) {
	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedUserID := strings.TrimSpace(userID)
	if normalizedPoolID == "" || normalizedUserID == "" {
		return domain.PredictionSummary{}, domain.ErrUnauthorized
	}

	pool, err := s.pools.GetByIDForUser(ctx, normalizedPoolID, normalizedUserID)
	if err != nil {
		return domain.PredictionSummary{}, err
	}
	if !isValidPredictionCloseHours(pool.PredictionCloseHoursBefore) {
		return domain.PredictionSummary{}, domain.ErrInvalidInput
	}

	matches, err := s.predictions.ListMatches(ctx, pool.TournamentID)
	if err != nil {
		return domain.PredictionSummary{}, err
	}
	predictions, err := s.predictions.ListByPoolUser(ctx, pool.ID, normalizedUserID)
	if err != nil {
		return domain.PredictionSummary{}, err
	}
	pointTotals, err := s.predictions.ListPointTotalsByPoolUser(ctx, pool.ID, normalizedUserID)
	if err != nil {
		return domain.PredictionSummary{}, err
	}

	matchIDs := make(map[string]struct{}, len(matches))
	closedMatches := 0
	now := s.now().UTC()
	for _, match := range matches {
		matchIDs[match.ID] = struct{}{}
		if isMatchPredictionClosed(match, pool.PredictionCloseHoursBefore, now) {
			closedMatches++
		}
	}

	predictedMatchIDs := make(map[string]struct{}, len(predictions))
	scoredMatchIDs := make(map[string]struct{}, len(predictions))
	pointTotalsByPrediction := indexPointTotalsByPrediction(pointTotals)
	for _, prediction := range predictions {
		if _, exists := matchIDs[prediction.MatchID]; !exists {
			continue
		}
		predictedMatchIDs[prediction.MatchID] = struct{}{}
		if pointTotal, exists := pointTotalsByPrediction[prediction.ID]; exists && pointTotal.EventCount > 0 {
			scoredMatchIDs[prediction.MatchID] = struct{}{}
		}
	}

	totalMatches := len(matches)
	predictedMatches := len(predictedMatchIDs)

	return domain.PredictionSummary{
		TotalMatches:     totalMatches,
		PredictedMatches: predictedMatches,
		MissingMatches:   totalMatches - predictedMatches,
		OpenMatches:      totalMatches - closedMatches,
		ClosedMatches:    closedMatches,
		ScoredMatches:    len(scoredMatchIDs),
	}, nil
}

func (s PredictionService) ListUserPredictionStatuses(ctx context.Context, poolID string, userID string) ([]domain.PredictionMatchStatus, error) {
	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedUserID := strings.TrimSpace(userID)
	if normalizedPoolID == "" || normalizedUserID == "" {
		return nil, domain.ErrUnauthorized
	}

	pool, err := s.pools.GetByIDForUser(ctx, normalizedPoolID, normalizedUserID)
	if err != nil {
		return nil, err
	}
	if !isValidPredictionCloseHours(pool.PredictionCloseHoursBefore) {
		return nil, domain.ErrInvalidInput
	}

	matches, err := s.predictions.ListMatches(ctx, pool.TournamentID)
	if err != nil {
		return nil, err
	}
	advancementRules, err := s.predictions.ListAdvancementRules(ctx, pool.TournamentID)
	if err != nil {
		return nil, err
	}
	officialStandings, err := s.predictions.ListOfficialStandings(ctx, pool.ID, "", "")
	if err != nil {
		return nil, err
	}
	predictions, err := s.predictions.ListByPoolUser(ctx, pool.ID, normalizedUserID)
	if err != nil {
		return nil, err
	}
	results, err := s.predictions.ListMatchResults(ctx, pool.ID)
	if err != nil {
		return nil, err
	}
	pointTotals, err := s.predictions.ListPointTotalsByPoolUser(ctx, pool.ID, normalizedUserID)
	if err != nil {
		return nil, err
	}
	advancementOptions, err := s.advancementResolutionOptions(ctx, pool.TournamentID)
	if err != nil {
		return nil, err
	}
	advancementOptions.OfficialStandings = officialStandings
	resolvedMatches := domain.ResolveMatchAdvancementSlotsWithOptions(matches, advancementRules, results, advancementOptions)

	predictionsByMatch := indexPredictionsByMatch(predictions)
	resultsByMatch := indexMatchResultsByMatch(results)
	pointTotalsByPrediction := indexPointTotalsByPrediction(pointTotals)
	statuses := make([]domain.PredictionMatchStatus, 0, len(matches))
	now := s.now().UTC()

	for _, match := range resolvedMatches {
		prediction, hasPrediction := predictionsByMatch[match.ID]
		result, hasOfficialResult := resultsByMatch[match.ID]
		pointTotal, hasPointTotal := pointTotalsByPrediction[prediction.ID]
		scored := hasPrediction && hasPointTotal && pointTotal.EventCount > 0
		closed := isMatchPredictionClosed(match, pool.PredictionCloseHoursBefore, now)
		status := predictionMatchStatus(hasPrediction, closed, hasOfficialResult, scored)

		var officialResult *domain.MatchResult
		if hasOfficialResult {
			nextResult := result
			officialResult = &nextResult
		}

		statuses = append(statuses, domain.PredictionMatchStatus{
			MatchID:           match.ID,
			PredictionID:      prediction.ID,
			Status:            status,
			HasPrediction:     hasPrediction,
			Closed:            closed,
			HasOfficialResult: hasOfficialResult,
			Scored:            scored,
			Points:            pointTotal.Points,
			OfficialResult:    officialResult,
			ResolvedHomeTeam:  match.HomeTeam,
			ResolvedAwayTeam:  match.AwayTeam,
		})
	}

	return statuses, nil
}

func (s PredictionService) advancementResolutionOptions(ctx context.Context, tournamentID string) (domain.AdvancementResolutionOptions, error) {
	if s.tournaments == nil {
		return domain.AdvancementResolutionOptions{}, nil
	}

	tournament, err := s.tournaments.GetByID(ctx, tournamentID)
	if err != nil {
		return domain.AdvancementResolutionOptions{}, err
	}

	return domain.AdvancementResolutionOptions{Tiebreakers: tournament.Tiebreakers}, nil
}

func (s PredictionService) ListOfficialStandings(ctx context.Context, poolID string, userID string, stageID string, groupID string) ([]domain.OfficialStanding, error) {
	pool, err := s.manageableResultsPool(ctx, poolID, userID)
	if err != nil {
		return nil, err
	}
	return s.predictions.ListOfficialStandings(ctx, pool.ID, strings.TrimSpace(stageID), strings.TrimSpace(groupID))
}

func (s PredictionService) ReplaceOfficialStandings(ctx context.Context, input ports.ReplaceOfficialStandingsInput) ([]domain.OfficialStanding, error) {
	pool, err := s.manageableResultsPool(ctx, input.PoolID, input.UserID)
	if err != nil {
		return nil, err
	}
	stageID := strings.TrimSpace(input.StageID)
	groupID := strings.TrimSpace(input.GroupID)
	reason := strings.TrimSpace(input.Reason)
	if stageID == "" || reason == "" || len(input.Standings) == 0 {
		return nil, domain.ErrInvalidInput
	}
	teams, err := s.teamsByID(ctx, pool.TournamentID)
	if err != nil {
		return nil, err
	}
	seenPositions := make(map[int]struct{}, len(input.Standings))
	seenTeams := make(map[string]struct{}, len(input.Standings))
	standings := make([]domain.OfficialStanding, 0, len(input.Standings))
	for _, item := range input.Standings {
		teamID := strings.TrimSpace(item.TeamID)
		team, exists := teams[teamID]
		if !exists || item.Position <= 0 {
			return nil, domain.ErrInvalidInput
		}
		if _, exists := seenPositions[item.Position]; exists {
			return nil, domain.ErrInvalidInput
		}
		if _, exists := seenTeams[teamID]; exists {
			return nil, domain.ErrInvalidInput
		}
		seenPositions[item.Position] = struct{}{}
		seenTeams[teamID] = struct{}{}
		standings = append(standings, domain.OfficialStanding{
			PoolID:       pool.ID,
			TournamentID: pool.TournamentID,
			StageID:      stageID,
			GroupID:      groupID,
			Team:         team,
			Position:     item.Position,
			Reason:       reason,
			UpdatedBy:    strings.TrimSpace(input.UserID),
		})
	}
	sort.SliceStable(standings, func(i int, j int) bool {
		return standings[i].Position < standings[j].Position
	})
	for index, standing := range standings {
		if standing.Position != index+1 {
			return nil, domain.ErrInvalidInput
		}
	}
	return s.predictions.ReplaceOfficialStandings(ctx, pool.ID, pool.TournamentID, stageID, groupID, standings, strings.TrimSpace(input.UserID), reason)
}

func (s PredictionService) ListOfficialStandingAuditLogs(ctx context.Context, poolID string, userID string, stageID string, groupID string) ([]domain.OfficialStandingAuditLog, error) {
	pool, err := s.manageableResultsPool(ctx, poolID, userID)
	if err != nil {
		return nil, err
	}
	return s.predictions.ListOfficialStandingAuditLogs(ctx, pool.ID, strings.TrimSpace(stageID), strings.TrimSpace(groupID))
}

func (s PredictionService) manageableResultsPool(ctx context.Context, poolID string, userID string) (domain.Pool, error) {
	pool, _, err := requirePoolAdmin(ctx, s.pools, poolID, userID)
	return pool, err
}

func (s PredictionService) teamsByID(ctx context.Context, tournamentID string) (map[string]domain.Team, error) {
	if s.tournaments == nil {
		return nil, domain.ErrInvalidInput
	}
	tournament, err := s.tournaments.GetByID(ctx, tournamentID)
	if err != nil {
		return nil, err
	}
	teams := make(map[string]domain.Team)
	for _, group := range tournament.Groups {
		for _, team := range group.Teams {
			teams[team.ID] = team
		}
	}
	return teams, nil
}

func (s PredictionService) ListPoolRanking(ctx context.Context, poolID string, userID string) ([]domain.RankingEntry, error) {
	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedUserID := strings.TrimSpace(userID)
	if normalizedPoolID == "" || normalizedUserID == "" {
		return nil, domain.ErrUnauthorized
	}

	pool, err := s.pools.GetByIDForUser(ctx, normalizedPoolID, normalizedUserID)
	if err != nil {
		return nil, err
	}
	totals, err := s.predictions.ListPointTotalsByPool(ctx, pool.ID)
	if err != nil {
		return nil, err
	}
	tiebreakers := []domain.RankingTiebreaker{}
	manualTiebreakers := []domain.RankingManualTiebreaker{}
	if pool.RankingTiePolicy == domain.RankingTiePolicyAutomatic {
		tiebreakers, err = s.pools.ListRankingTiebreakers(ctx, pool.ID)
		if err != nil {
			return nil, err
		}
	}
	if pool.RankingTiePolicy == domain.RankingTiePolicyManual {
		manualTiebreakers, err = s.pools.ListRankingManualTiebreakers(ctx, pool.ID)
		if err != nil {
			return nil, err
		}
	}

	return buildRanking(pool.Participants, totals, tiebreakers, manualTiebreakers), nil
}

func (s PredictionService) ListUserPointDetails(ctx context.Context, poolID string, userID string, targetUserID string) ([]domain.PointEventDetail, error) {
	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedUserID := strings.TrimSpace(userID)
	normalizedTargetUserID := strings.TrimSpace(targetUserID)
	if normalizedPoolID == "" || normalizedUserID == "" || normalizedTargetUserID == "" {
		return nil, domain.ErrUnauthorized
	}

	pool, err := s.pools.GetByIDForUser(ctx, normalizedPoolID, normalizedUserID)
	if err != nil {
		return nil, err
	}
	if !poolHasParticipant(pool, normalizedTargetUserID) {
		return nil, domain.ErrUserNotFound
	}

	return s.predictions.ListPointEventDetailsByPoolUser(ctx, pool.ID, normalizedTargetUserID)
}

func (s PredictionService) ListUserClosedPredictions(ctx context.Context, poolID string, userID string, targetUserID string) ([]domain.ClosedPrediction, error) {
	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedUserID := strings.TrimSpace(userID)
	normalizedTargetUserID := strings.TrimSpace(targetUserID)
	if normalizedPoolID == "" || normalizedUserID == "" || normalizedTargetUserID == "" {
		return nil, domain.ErrUnauthorized
	}

	pool, err := s.pools.GetByIDForUser(ctx, normalizedPoolID, normalizedUserID)
	if err != nil {
		return nil, err
	}
	if !poolHasParticipant(pool, normalizedTargetUserID) {
		return nil, domain.ErrUserNotFound
	}

	matches, err := s.predictions.ListMatches(ctx, pool.TournamentID)
	if err != nil {
		return nil, err
	}
	predictions, err := s.predictions.ListByPoolUser(ctx, pool.ID, normalizedTargetUserID)
	if err != nil {
		return nil, err
	}

	predictionsByMatch := make(map[string]domain.Prediction, len(predictions))
	for _, prediction := range predictions {
		predictionsByMatch[prediction.MatchID] = prediction
	}

	now := s.now().UTC()
	closed := make([]domain.ClosedPrediction, 0)
	for _, match := range matches {
		if !isMatchPredictionClosed(match, pool.PredictionCloseHoursBefore, now) {
			continue
		}
		prediction, ok := predictionsByMatch[match.ID]
		if !ok {
			continue
		}
		closed = append(closed, domain.ClosedPrediction{
			Prediction: prediction,
			Match:      match,
			ClosesAt:   match.StartsAt.Add(-time.Duration(pool.PredictionCloseHoursBefore) * time.Hour),
		})
	}
	sort.SliceStable(closed, func(i int, j int) bool {
		if !closed[i].Match.StartsAt.Equal(closed[j].Match.StartsAt) {
			return closed[i].Match.StartsAt.Before(closed[j].Match.StartsAt)
		}
		return closed[i].Match.MatchNumber < closed[j].Match.MatchNumber
	})
	return closed, nil
}

func (s PredictionService) SaveStandingPrediction(ctx context.Context, input ports.SaveStandingPredictionInput) (domain.StandingPrediction, error) {
	poolID := strings.TrimSpace(input.PoolID)
	userID := strings.TrimSpace(input.UserID)
	groupID := strings.TrimSpace(input.GroupID)
	teamIDs, ok := normalizeStandingTeamIDs(input.TeamIDs)
	if poolID == "" || userID == "" || groupID == "" || !ok {
		return domain.StandingPrediction{}, domain.ErrInvalidInput
	}

	pool, err := s.pools.GetByIDForUser(ctx, poolID, userID)
	if err != nil {
		return domain.StandingPrediction{}, err
	}
	if !isValidPredictionCloseHours(pool.PredictionCloseHoursBefore) {
		return domain.StandingPrediction{}, domain.ErrInvalidInput
	}
	matches, err := s.predictions.ListMatches(ctx, pool.TournamentID)
	if err != nil {
		return domain.StandingPrediction{}, err
	}
	if !standingTeamIDsMatchGroup(matches, groupID, teamIDs) {
		return domain.StandingPrediction{}, domain.ErrInvalidInput
	}
	now := s.now().UTC()
	if isStandingPredictionClosed(matches, groupID, pool.PredictionCloseHoursBefore, now) {
		return domain.StandingPrediction{}, domain.ErrPredictionClosed
	}

	return s.predictions.UpsertStanding(ctx, domain.StandingPrediction{
		PoolID:    pool.ID,
		UserID:    userID,
		GroupID:   groupID,
		TeamIDs:   teamIDs,
		CreatedAt: now,
		UpdatedAt: now,
	})
}

func (s PredictionService) ListUserStandingPredictions(ctx context.Context, poolID string, userID string) ([]domain.StandingPrediction, error) {
	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedUserID := strings.TrimSpace(userID)
	if normalizedPoolID == "" || normalizedUserID == "" {
		return nil, domain.ErrUnauthorized
	}

	pool, err := s.pools.GetByIDForUser(ctx, normalizedPoolID, normalizedUserID)
	if err != nil {
		return nil, err
	}

	return s.predictions.ListStandingsByPoolUser(ctx, pool.ID, normalizedUserID)
}

func (s PredictionService) effectiveSettingsForMatch(ctx context.Context, pool domain.Pool, match domain.Match, rules []domain.ScoringRule) (domain.EffectiveMatchPredictionSettings, error) {
	overrides, err := s.pools.ListPredictionSettingsOverrides(ctx, pool.ID)
	if err != nil {
		return domain.EffectiveMatchPredictionSettings{}, err
	}

	return effectiveMatchPredictionSettings(pool, match, scoringRulesWithDefaults(rules), overrides), nil
}

func effectiveMatchPredictionSettings(pool domain.Pool, match domain.Match, rules []domain.ScoringRule, overrides []domain.PredictionSettingsOverride) domain.EffectiveMatchPredictionSettings {
	underdogRule, _ := scoringRuleByCodeIncludingDisabled(scoringRulesWithDefaults(rules), domain.ScoringRuleUnderdogBonus)
	settings := domain.EffectiveMatchPredictionSettings{
		PoolID:                       pool.ID,
		MatchID:                      match.ID,
		StageID:                      match.StageID,
		PredictionMode:               normalizedPredictionMode(pool.PredictionMode),
		MatchResultScoringMode:       normalizedMatchResultScoringMode(pool.MatchResultScoringMode),
		UnderdogBonusEnabled:         underdogRule.Enabled,
		UnderdogBonusPoints:          underdogRule.Points,
		PredictionModeSource:         domain.PredictionSettingsSourcePool,
		MatchResultScoringModeSource: domain.PredictionSettingsSourcePool,
		UnderdogBonusEnabledSource:   domain.PredictionSettingsSourcePool,
		UnderdogBonusPointsSource:    domain.PredictionSettingsSourcePool,
	}

	for _, override := range overrides {
		if override.ScopeType == domain.PredictionSettingsOverrideScopeStage && strings.TrimSpace(override.StageID) == match.StageID {
			settings = applyPredictionSettingsOverride(settings, override, domain.PredictionSettingsSourceStage)
		}
	}
	for _, override := range overrides {
		if override.ScopeType == domain.PredictionSettingsOverrideScopeMatch && strings.TrimSpace(override.MatchID) == match.ID {
			settings = applyPredictionSettingsOverride(settings, override, domain.PredictionSettingsSourceMatch)
		}
	}

	return settings
}

func applyPredictionSettingsOverride(settings domain.EffectiveMatchPredictionSettings, override domain.PredictionSettingsOverride, source string) domain.EffectiveMatchPredictionSettings {
	if override.PredictionMode != nil {
		settings.PredictionMode = normalizedPredictionMode(*override.PredictionMode)
		settings.PredictionModeSource = source
	}
	if override.MatchResultScoringMode != nil {
		settings.MatchResultScoringMode = normalizedMatchResultScoringMode(*override.MatchResultScoringMode)
		settings.MatchResultScoringModeSource = source
	}
	if override.UnderdogBonusEnabled != nil {
		settings.UnderdogBonusEnabled = *override.UnderdogBonusEnabled
		settings.UnderdogBonusEnabledSource = source
	}
	if override.UnderdogBonusPoints != nil {
		settings.UnderdogBonusPoints = *override.UnderdogBonusPoints
		settings.UnderdogBonusPointsSource = source
	}

	return settings
}

func normalizePredictionSettingsOverrideInputs(inputs []ports.PredictionSettingsOverrideInput, poolID string, matches []domain.Match, closeHours int, now time.Time) ([]domain.PredictionSettingsOverride, error) {
	if len(inputs) > 500 {
		return nil, domain.ErrInvalidInput
	}

	matchesByID := make(map[string]domain.Match, len(matches))
	stageIDs := make(map[string]struct{}, len(matches))
	for _, match := range matches {
		matchesByID[match.ID] = match
		if strings.TrimSpace(match.StageID) != "" {
			stageIDs[match.StageID] = struct{}{}
		}
	}

	seen := make(map[string]struct{}, len(inputs))
	overrides := make([]domain.PredictionSettingsOverride, 0, len(inputs))
	for _, input := range inputs {
		override, err := normalizePredictionSettingsOverrideInput(input, poolID, matchesByID, stageIDs, closeHours, now)
		if err != nil {
			return nil, err
		}
		key := predictionSettingsOverrideInputKey(override)
		if _, exists := seen[key]; exists {
			return nil, domain.ErrInvalidInput
		}
		seen[key] = struct{}{}
		overrides = append(overrides, override)
	}
	sort.Slice(overrides, func(i int, j int) bool {
		if overrides[i].ScopeType != overrides[j].ScopeType {
			return overrides[i].ScopeType < overrides[j].ScopeType
		}
		if overrides[i].StageID != overrides[j].StageID {
			return overrides[i].StageID < overrides[j].StageID
		}
		return overrides[i].MatchID < overrides[j].MatchID
	})

	return overrides, nil
}

func normalizePredictionSettingsOverrideInput(input ports.PredictionSettingsOverrideInput, poolID string, matchesByID map[string]domain.Match, stageIDs map[string]struct{}, closeHours int, now time.Time) (domain.PredictionSettingsOverride, error) {
	scopeType := domain.PredictionSettingsOverrideScope(strings.ToLower(strings.TrimSpace(input.ScopeType)))
	stageID := strings.TrimSpace(input.StageID)
	matchID := strings.TrimSpace(input.MatchID)
	if scopeType != domain.PredictionSettingsOverrideScopeStage && scopeType != domain.PredictionSettingsOverrideScopeMatch {
		return domain.PredictionSettingsOverride{}, domain.ErrInvalidInput
	}
	if scopeType == domain.PredictionSettingsOverrideScopeStage {
		if stageID == "" || matchID != "" {
			return domain.PredictionSettingsOverride{}, domain.ErrInvalidInput
		}
		if _, exists := stageIDs[stageID]; !exists {
			return domain.PredictionSettingsOverride{}, domain.ErrInvalidInput
		}
	}
	if scopeType == domain.PredictionSettingsOverrideScopeMatch {
		if matchID == "" || stageID != "" {
			return domain.PredictionSettingsOverride{}, domain.ErrInvalidInput
		}
		if _, exists := matchesByID[matchID]; !exists {
			return domain.PredictionSettingsOverride{}, domain.ErrInvalidInput
		}
	}

	predictionMode, err := predictionModeOverridePointer(input.PredictionMode)
	if err != nil {
		return domain.PredictionSettingsOverride{}, err
	}
	scoringMode, err := matchResultScoringModeOverridePointer(input.MatchResultScoringMode)
	if err != nil {
		return domain.PredictionSettingsOverride{}, err
	}
	underdogPoints, err := underdogBonusPointsOverridePointer(input.UnderdogBonusPoints)
	if err != nil {
		return domain.PredictionSettingsOverride{}, err
	}
	if predictionMode == nil && scoringMode == nil && input.UnderdogBonusEnabled == nil && underdogPoints == nil {
		return domain.PredictionSettingsOverride{}, domain.ErrInvalidInput
	}
	if (input.UnderdogBonusEnabled != nil || underdogPoints != nil) && predictionSettingsOverrideScopeClosed(scopeType, stageID, matchID, matchesByID, closeHours, now) {
		return domain.PredictionSettingsOverride{}, domain.ErrPredictionClosed
	}

	return domain.PredictionSettingsOverride{
		PoolID:                 strings.TrimSpace(poolID),
		ScopeType:              scopeType,
		StageID:                stageID,
		MatchID:                matchID,
		PredictionMode:         predictionMode,
		MatchResultScoringMode: scoringMode,
		UnderdogBonusEnabled:   cloneBoolPointer(input.UnderdogBonusEnabled),
		UnderdogBonusPoints:    underdogPoints,
		CreatedAt:              now,
		UpdatedAt:              now,
	}, nil
}

func predictionModeOverridePointer(value *string) (*domain.PredictionMode, error) {
	if value == nil {
		return nil, nil
	}
	mode, err := normalizePredictionModeInput(*value)
	if err != nil {
		return nil, err
	}
	return &mode, nil
}

func matchResultScoringModeOverridePointer(value *string) (*domain.MatchResultScoringMode, error) {
	if value == nil {
		return nil, nil
	}
	mode, err := normalizeMatchResultScoringModeInput(*value)
	if err != nil {
		return nil, err
	}
	return &mode, nil
}

func underdogBonusPointsOverridePointer(value *int) (*int, error) {
	if value == nil {
		return nil, nil
	}
	if *value < 0 || *value > domain.MaxScoringRulePoints {
		return nil, domain.ErrInvalidInput
	}
	points := *value
	return &points, nil
}

func predictionSettingsOverrideScopeClosed(scopeType domain.PredictionSettingsOverrideScope, stageID string, matchID string, matchesByID map[string]domain.Match, closeHours int, now time.Time) bool {
	if scopeType == domain.PredictionSettingsOverrideScopeMatch {
		match, exists := matchesByID[matchID]
		return exists && isMatchPredictionClosed(match, closeHours, now)
	}

	for _, match := range matchesByID {
		if match.StageID == stageID && isMatchPredictionClosed(match, closeHours, now) {
			return true
		}
	}
	return false
}

func predictionSettingsOverrideInputKey(override domain.PredictionSettingsOverride) string {
	if override.ScopeType == domain.PredictionSettingsOverrideScopeStage {
		return string(override.ScopeType) + ":" + override.StageID
	}
	return string(override.ScopeType) + ":" + override.MatchID
}

func predictionSettingsModeOverridesChanged(current []domain.PredictionSettingsOverride, next []domain.PredictionSettingsOverride) bool {
	currentByKey := predictionSettingsOverridesByKey(current)
	nextByKey := predictionSettingsOverridesByKey(next)
	for key, currentOverride := range currentByKey {
		nextOverride := nextByKey[key]
		if predictionSettingsModeOverrideChanged(currentOverride, nextOverride) {
			return true
		}
		delete(nextByKey, key)
	}
	for _, nextOverride := range nextByKey {
		if predictionSettingsModeOverrideChanged(domain.PredictionSettingsOverride{}, nextOverride) {
			return true
		}
	}
	return false
}

func predictionSettingsUnderdogOverridesChangedForClosedScope(current []domain.PredictionSettingsOverride, next []domain.PredictionSettingsOverride, matches []domain.Match, closeHours int, now time.Time) bool {
	matchesByID := make(map[string]domain.Match, len(matches))
	for _, match := range matches {
		matchesByID[match.ID] = match
	}

	currentByKey := predictionSettingsOverridesByKey(current)
	nextByKey := predictionSettingsOverridesByKey(next)
	for key, currentOverride := range currentByKey {
		nextOverride := nextByKey[key]
		if predictionSettingsUnderdogOverrideChanged(currentOverride, nextOverride) &&
			predictionSettingsOverrideScopeClosed(currentOverride.ScopeType, currentOverride.StageID, currentOverride.MatchID, matchesByID, closeHours, now) {
			return true
		}
		delete(nextByKey, key)
	}
	for _, nextOverride := range nextByKey {
		if predictionSettingsUnderdogOverrideChanged(domain.PredictionSettingsOverride{}, nextOverride) &&
			predictionSettingsOverrideScopeClosed(nextOverride.ScopeType, nextOverride.StageID, nextOverride.MatchID, matchesByID, closeHours, now) {
			return true
		}
	}
	return false
}

func predictionSettingsOverridesByKey(overrides []domain.PredictionSettingsOverride) map[string]domain.PredictionSettingsOverride {
	overridesByKey := make(map[string]domain.PredictionSettingsOverride, len(overrides))
	for _, override := range overrides {
		overridesByKey[predictionSettingsOverrideInputKey(override)] = override
	}
	return overridesByKey
}

func predictionSettingsModeOverrideChanged(current domain.PredictionSettingsOverride, next domain.PredictionSettingsOverride) bool {
	return predictionModePointerValue(current.PredictionMode) != predictionModePointerValue(next.PredictionMode) ||
		matchResultScoringModePointerValue(current.MatchResultScoringMode) != matchResultScoringModePointerValue(next.MatchResultScoringMode)
}

func predictionSettingsUnderdogOverrideChanged(current domain.PredictionSettingsOverride, next domain.PredictionSettingsOverride) bool {
	return boolPointerValue(current.UnderdogBonusEnabled) != boolPointerValue(next.UnderdogBonusEnabled) ||
		intPointerValue(current.UnderdogBonusPoints) != intPointerValue(next.UnderdogBonusPoints)
}

func predictionModePointerValue(value *domain.PredictionMode) string {
	if value == nil {
		return ""
	}
	return string(*value)
}

func matchResultScoringModePointerValue(value *domain.MatchResultScoringMode) string {
	if value == nil {
		return ""
	}
	return string(*value)
}

func boolPointerValue(value *bool) string {
	if value == nil {
		return ""
	}
	if *value {
		return "true"
	}
	return "false"
}

func intPointerValue(value *int) string {
	if value == nil {
		return ""
	}
	return strconv.Itoa(*value)
}

func normalizeMatchResultStatus(value string) string {
	normalized := strings.ToLower(strings.TrimSpace(value))
	if normalized == "" {
		return "final"
	}
	if normalized != "final" {
		return ""
	}

	return normalized
}

func (s PredictionService) ensurePredictionSnapshot(ctx context.Context, pool domain.Pool, match domain.Match, predictions []domain.Prediction, generatedAt time.Time) (domain.PredictionSnapshot, error) {
	closesAt := match.StartsAt.Add(-time.Duration(pool.PredictionCloseHoursBefore) * time.Hour)
	entries := predictionSnapshotEntries(pool.Participants, predictions, closesAt)
	checksum := predictionSnapshotChecksum(entries)

	return s.predictions.EnsurePredictionSnapshot(ctx, pool.ID, match.ID, closesAt, generatedAt, checksum, entries)
}

func predictionSnapshotEntries(participants []domain.PoolParticipant, predictions []domain.Prediction, closesAt time.Time) []domain.PredictionSnapshotEntry {
	predictionsByUser := make(map[string]domain.Prediction, len(predictions))
	for _, prediction := range predictions {
		predictionsByUser[prediction.UserID] = prediction
	}

	entries := make([]domain.PredictionSnapshotEntry, 0, len(participants))
	for _, participant := range participants {
		if !participant.JoinedAt.IsZero() && participant.JoinedAt.After(closesAt) {
			continue
		}

		entry := domain.PredictionSnapshotEntry{
			UserID:          participant.UserID,
			ParticipantName: predictionSnapshotParticipantName(participant),
		}
		if prediction, ok := predictionsByUser[participant.UserID]; ok {
			homeScore := prediction.HomeScore
			awayScore := prediction.AwayScore
			predictedAt := prediction.CreatedAt
			updatedAt := prediction.UpdatedAt
			entry.PredictionID = prediction.ID
			entry.HasPrediction = true
			if predictionHasScore(prediction) {
				entry.HomeScore = &homeScore
				entry.AwayScore = &awayScore
			}
			entry.Outcome = predictionOutcome(prediction)
			entry.PredictedAt = &predictedAt
			entry.UpdatedAt = &updatedAt
		}
		entries = append(entries, entry)
	}

	return entries
}

func predictionSnapshotParticipantName(participant domain.PoolParticipant) string {
	name := strings.TrimSpace(participant.UserName)
	if name != "" {
		return name
	}
	username := strings.TrimSpace(participant.Username)
	if username != "" {
		return username
	}
	return participant.UserID
}

func predictionSnapshotChecksum(entries []domain.PredictionSnapshotEntry) string {
	orderedEntries := append([]domain.PredictionSnapshotEntry(nil), entries...)
	sort.Slice(orderedEntries, func(i int, j int) bool {
		return orderedEntries[i].UserID < orderedEntries[j].UserID
	})

	var builder strings.Builder
	for _, entry := range orderedEntries {
		builder.WriteString(entry.UserID)
		builder.WriteByte('|')
		builder.WriteString(entry.ParticipantName)
		builder.WriteByte('|')
		builder.WriteString(strconv.FormatBool(entry.HasPrediction))
		builder.WriteByte('|')
		if entry.HasPrediction {
			if entry.HomeScore != nil && entry.AwayScore != nil {
				builder.WriteString(strconv.Itoa(*entry.HomeScore))
				builder.WriteByte('-')
				builder.WriteString(strconv.Itoa(*entry.AwayScore))
			}
			builder.WriteByte('|')
			builder.WriteString(string(entry.Outcome))
			builder.WriteByte('|')
			builder.WriteString(entry.PredictedAt.UTC().Format(time.RFC3339Nano))
			builder.WriteByte('|')
			builder.WriteString(entry.UpdatedAt.UTC().Format(time.RFC3339Nano))
		}
		builder.WriteByte('\n')
	}

	sum := sha256.Sum256([]byte(builder.String()))
	return hex.EncodeToString(sum[:])
}

func scoreMatchPredictions(pool domain.Pool, predictions []domain.Prediction, result domain.MatchResult, rules []domain.ScoringRule, underdogBonus *domain.MatchUnderdogBonus, settings domain.EffectiveMatchPredictionSettings, createdAt time.Time) []domain.PointEvent {
	rulesByCode := make(map[string]domain.ScoringRule, len(rules))
	for _, rule := range rules {
		rulesByCode[rule.Code] = rule
	}

	events := make([]domain.PointEvent, 0, len(predictions))
	resultOutcome := outcomeFromScore(result.HomeScore, result.AwayScore)
	scoringMode := normalizedMatchResultScoringMode(settings.MatchResultScoringMode)
	underdogApplies := matchUnderdogBonusApplies(underdogBonus, resultOutcome)
	for _, prediction := range predictions {
		exactMatch := false
		exactRule, exactRuleExists := rulesByCode[domain.ScoringRuleExactScore]
		if exactRuleExists && exactRule.Enabled && predictionHasScore(prediction) && prediction.HomeScore == result.HomeScore && prediction.AwayScore == result.AwayScore {
			events = append(events, domain.PointEvent{
				PoolID:       pool.ID,
				UserID:       prediction.UserID,
				PredictionID: prediction.ID,
				RuleCode:     exactRule.Code,
				Points:       exactRule.Points,
				Explanation:  "Marcador exacto",
				CreatedAt:    createdAt,
			})
			exactMatch = true
		}

		differenceMatch := false
		differenceRule, differenceRuleExists := rulesByCode[domain.ScoringRuleScoreDifference]
		if differenceRuleExists && differenceRule.Enabled && !exactMatch && predictionHasScore(prediction) && predictionScoreDifference(prediction) == matchResultScoreDifference(result) {
			events = append(events, domain.PointEvent{
				PoolID:       pool.ID,
				UserID:       prediction.UserID,
				PredictionID: prediction.ID,
				RuleCode:     differenceRule.Code,
				Points:       differenceRule.Points,
				Explanation:  "Diferencia correcta",
				CreatedAt:    createdAt,
			})
			differenceMatch = true
		}

		resultRule, resultRuleExists := rulesByCode[domain.ScoringRuleMatchResult]
		if resultRuleExists && resultRule.Enabled && !((exactMatch || differenceMatch) && scoringMode == domain.MatchResultScoringModeExclusive) && predictionOutcome(prediction) == resultOutcome {
			events = append(events, domain.PointEvent{
				PoolID:       pool.ID,
				UserID:       prediction.UserID,
				PredictionID: prediction.ID,
				RuleCode:     resultRule.Code,
				Points:       resultRule.Points,
				Explanation:  "Resultado correcto",
				CreatedAt:    createdAt,
			})
		}

		if settings.UnderdogBonusEnabled && underdogApplies && predictionOutcome(prediction) == resultOutcome {
			events = append(events, domain.PointEvent{
				PoolID:       pool.ID,
				UserID:       prediction.UserID,
				PredictionID: prediction.ID,
				RuleCode:     domain.ScoringRuleUnderdogBonus,
				Points:       settings.UnderdogBonusPoints,
				Explanation:  "Bonus sorpresa: " + matchOutcomeLabel(resultOutcome),
				CreatedAt:    createdAt,
			})
		}
	}

	return events
}

func predictionScoreDifference(prediction domain.Prediction) int {
	return prediction.HomeScore - prediction.AwayScore
}

func matchResultScoreDifference(result domain.MatchResult) int {
	return result.HomeScore - result.AwayScore
}

func buildMatchUnderdogBonus(poolID string, matchID string, input ports.SaveMatchUnderdogBonusInput, now time.Time) (domain.MatchUnderdogBonus, error) {
	outcome := normalizeMatchOutcome(input.Outcome)
	if input.Enabled && outcome == "" {
		return domain.MatchUnderdogBonus{}, domain.ErrInvalidInput
	}
	if !input.Enabled {
		outcome = ""
	}
	if !validManualProbability(input.HomeProbability) || !validManualProbability(input.DrawProbability) || !validManualProbability(input.AwayProbability) {
		return domain.MatchUnderdogBonus{}, domain.ErrInvalidInput
	}

	return domain.MatchUnderdogBonus{
		PoolID:          poolID,
		MatchID:         matchID,
		Enabled:         input.Enabled,
		Outcome:         outcome,
		Source:          "manual",
		HomeProbability: cloneFloat64Pointer(input.HomeProbability),
		DrawProbability: cloneFloat64Pointer(input.DrawProbability),
		AwayProbability: cloneFloat64Pointer(input.AwayProbability),
		CreatedAt:       now,
		UpdatedAt:       now,
	}, nil
}

func (s PredictionService) globalPredictionDefinitions(ctx context.Context, pool domain.Pool, persistDefaults bool) ([]domain.GlobalPredictionDefinition, error) {
	definitions, err := s.predictions.ListGlobalPredictionDefinitions(ctx, pool.ID)
	if err != nil {
		return nil, err
	}
	if len(definitions) > 0 {
		return definitions, nil
	}

	sport, err := s.globalPredictionSport(ctx, pool)
	if err != nil {
		return nil, err
	}
	templates, err := s.globalPredictionTemplates(ctx, resolvedPoolID(pool, pool.ID), sport, true)
	if err != nil {
		return nil, err
	}
	defaults := globalPredictionDefinitionsFromTemplates(pool.ID, templates, s.now().UTC())
	if !persistDefaults {
		return defaults, nil
	}

	return s.predictions.ReplaceGlobalPredictionDefinitions(ctx, pool.ID, defaults)
}

func (s PredictionService) globalPredictionTemplates(ctx context.Context, poolID string, sport string, onlySport bool) ([]domain.GlobalPredictionTemplate, error) {
	persistedTemplates, err := s.predictions.ListGlobalPredictionTemplates(ctx, strings.TrimSpace(poolID))
	if err != nil {
		return nil, err
	}

	defaultTemplates := domain.DefaultGlobalPredictionTemplates()
	if onlySport {
		defaultTemplates = domain.GlobalPredictionTemplatesForSport(sport)
	}
	templates := mergeGlobalPredictionTemplates(defaultTemplates, persistedTemplates)
	if !onlySport {
		return templates, nil
	}

	normalizedSport := normalizeGlobalPredictionTemplateSport(sport)
	filtered := make([]domain.GlobalPredictionTemplate, 0, len(templates))
	for _, template := range templates {
		if template.Sport == domain.GlobalPredictionSportGeneral || template.Sport == normalizedSport {
			filtered = append(filtered, template)
		}
	}

	return filtered, nil
}

func resolvedPoolID(pool domain.Pool, fallback string) string {
	if normalizedPoolID := strings.TrimSpace(pool.ID); normalizedPoolID != "" {
		return normalizedPoolID
	}
	return strings.TrimSpace(fallback)
}

func (s PredictionService) globalPredictionSport(ctx context.Context, pool domain.Pool) (string, error) {
	if s.tournaments == nil || strings.TrimSpace(pool.TournamentID) == "" {
		return domain.GlobalPredictionSportFootball, nil
	}

	tournaments, err := s.tournaments.List(ctx)
	if err != nil {
		return "", err
	}
	for _, tournament := range tournaments {
		if strings.TrimSpace(tournament.ID) == strings.TrimSpace(pool.TournamentID) {
			return tournament.Sport, nil
		}
	}

	return domain.GlobalPredictionSportGeneral, nil
}

func (s PredictionService) globalPredictionDefinitionByCode(ctx context.Context, pool domain.Pool, code string, persistDefaults bool) (domain.GlobalPredictionDefinition, error) {
	definitions, err := s.globalPredictionDefinitions(ctx, pool, persistDefaults)
	if err != nil {
		return domain.GlobalPredictionDefinition{}, err
	}
	for _, definition := range definitions {
		if normalizeGlobalPredictionCode(definition.Code) == code {
			return definition, nil
		}
	}

	return domain.GlobalPredictionDefinition{}, domain.ErrInvalidInput
}

func (s PredictionService) globalPredictionResolutionMode(ctx context.Context, pool domain.Pool, code string) (string, error) {
	sport, err := s.globalPredictionSport(ctx, pool)
	if err != nil {
		return "", err
	}
	templates, err := s.globalPredictionTemplates(ctx, resolvedPoolID(pool, pool.ID), sport, true)
	if err != nil {
		return "", err
	}
	normalizedCode := normalizeGlobalPredictionCode(code)
	for _, template := range templates {
		if normalizeGlobalPredictionCode(template.Code) == normalizedCode {
			if template.ResolutionMode == "" {
				return domain.GlobalPredictionResolutionManual, nil
			}
			return template.ResolutionMode, nil
		}
	}

	return domain.GlobalPredictionResolutionManual, nil
}

func normalizeGlobalPredictionDefinitionInputs(poolID string, inputs []ports.GlobalPredictionDefinitionInput, now time.Time) ([]domain.GlobalPredictionDefinition, error) {
	if len(inputs) == 0 {
		return nil, domain.ErrInvalidInput
	}

	definitions := make([]domain.GlobalPredictionDefinition, 0, len(inputs))
	seen := make(map[string]struct{}, len(inputs))
	for index, input := range inputs {
		code := normalizeGlobalPredictionCode(input.Code)
		label := strings.TrimSpace(input.Label)
		valueType := normalizeGlobalPredictionValueType(input.ValueType)
		if code == "" || label == "" || valueType == "" || input.Points < 0 || input.Points > domain.MaxScoringRulePoints {
			return nil, domain.ErrInvalidInput
		}
		prizeType, prizeFixedAmountCents, prizePercentage, prizeSharePolicy, err := normalizeGlobalPredictionPrizeConfig(input)
		if err != nil {
			return nil, err
		}
		if _, exists := seen[code]; exists {
			return nil, domain.ErrInvalidInput
		}
		seen[code] = struct{}{}
		sortOrder := input.SortOrder
		if sortOrder == 0 {
			sortOrder = (index + 1) * 10
		}
		definition := domain.GlobalPredictionDefinition{
			PoolID:                poolID,
			Code:                  code,
			Label:                 label,
			ValueType:             valueType,
			Enabled:               input.Enabled,
			PointsEnabled:         input.PointsEnabled,
			PrizeEnabled:          input.PrizeEnabled,
			PrizeType:             prizeType,
			PrizeFixedAmountCents: prizeFixedAmountCents,
			PrizePercentage:       prizePercentage,
			PrizeSharePolicy:      prizeSharePolicy,
			Points:                input.Points,
			SortOrder:             sortOrder,
			ClosesAt:              cloneTimePointer(input.ClosesAt),
			CreatedAt:             now,
			UpdatedAt:             now,
		}
		definitions = append(definitions, definition)
	}

	return definitions, nil
}

func normalizeGlobalPredictionTemplateInput(input ports.GlobalPredictionTemplateInput, poolID string, now time.Time) (domain.GlobalPredictionTemplate, error) {
	normalizedPoolID := strings.TrimSpace(poolID)
	code := normalizeGlobalPredictionCode(input.Code)
	label := strings.TrimSpace(input.Label)
	valueType := normalizeGlobalPredictionValueType(input.ValueType)
	sport := normalizeGlobalPredictionTemplateSport(input.Sport)
	category := normalizeGlobalPredictionTemplateCategory(input.Category)
	resolutionMode := normalizeGlobalPredictionResolutionMode(input.ResolutionMode)
	if normalizedPoolID == "" || code == "" || label == "" || valueType == "" || sport == "" || category == "" || resolutionMode == "" || input.Points < 0 || input.Points > domain.MaxScoringRulePoints {
		return domain.GlobalPredictionTemplate{}, domain.ErrInvalidInput
	}

	return domain.GlobalPredictionTemplate{
		PoolID:         normalizedPoolID,
		Code:           code,
		Label:          label,
		ValueType:      valueType,
		Sport:          sport,
		Category:       category,
		ResolutionMode: resolutionMode,
		Enabled:        input.Enabled,
		PointsEnabled:  input.PointsEnabled,
		PrizeEnabled:   input.PrizeEnabled,
		Points:         input.Points,
		SortOrder:      input.SortOrder,
		DefaultEnabled: input.DefaultEnabled,
		CreatedAt:      now,
		UpdatedAt:      now,
	}, nil
}

func normalizeGlobalPredictionPrizeConfig(input ports.GlobalPredictionDefinitionInput) (string, int64, float64, string, error) {
	sharePolicy := strings.ToLower(strings.TrimSpace(input.PrizeSharePolicy))
	if sharePolicy == "" {
		sharePolicy = domain.GlobalPredictionPrizeShareSplitEqual
	}
	if sharePolicy != domain.GlobalPredictionPrizeShareSplitEqual {
		return "", 0, 0, "", domain.ErrInvalidInput
	}
	if !input.PrizeEnabled {
		return domain.GlobalPredictionPrizeTypeNone, 0, 0, sharePolicy, nil
	}

	prizeType := strings.ToLower(strings.TrimSpace(input.PrizeType))
	if prizeType == "" {
		if input.PrizeFixedAmountCents > 0 {
			prizeType = domain.GlobalPredictionPrizeTypeFixed
		} else {
			prizeType = domain.GlobalPredictionPrizeTypePercentage
		}
	}
	switch prizeType {
	case domain.GlobalPredictionPrizeTypeFixed:
		if input.PrizeFixedAmountCents <= 0 || input.PrizePercentage != 0 {
			return "", 0, 0, "", domain.ErrInvalidInput
		}
		return prizeType, input.PrizeFixedAmountCents, 0, sharePolicy, nil
	case domain.GlobalPredictionPrizeTypePercentage:
		percentage, _, ok := normalizePrizePercentage(input.PrizePercentage)
		if !ok || input.PrizeFixedAmountCents != 0 {
			return "", 0, 0, "", domain.ErrInvalidInput
		}
		return prizeType, 0, percentage, sharePolicy, nil
	default:
		return "", 0, 0, "", domain.ErrInvalidInput
	}
}

func globalPredictionDefinitionsFromTemplates(poolID string, templates []domain.GlobalPredictionTemplate, now time.Time) []domain.GlobalPredictionDefinition {
	definitions := make([]domain.GlobalPredictionDefinition, 0, len(templates))
	for _, template := range templates {
		if !template.Enabled || !template.DefaultEnabled {
			continue
		}
		definitions = append(definitions, domain.GlobalPredictionDefinitionFromTemplate(poolID, template, now))
	}

	return definitions
}

func mergeGlobalPredictionTemplates(defaultTemplates []domain.GlobalPredictionTemplate, persistedTemplates []domain.GlobalPredictionTemplate) []domain.GlobalPredictionTemplate {
	templatesByCode := make(map[string]domain.GlobalPredictionTemplate, len(defaultTemplates)+len(persistedTemplates))
	for _, template := range defaultTemplates {
		templatesByCode[normalizeGlobalPredictionCode(template.Code)] = template
	}
	for _, template := range persistedTemplates {
		templatesByCode[normalizeGlobalPredictionCode(template.Code)] = template
	}

	templates := make([]domain.GlobalPredictionTemplate, 0, len(templatesByCode))
	for _, template := range templatesByCode {
		templates = append(templates, template)
	}
	sort.Slice(templates, func(i int, j int) bool {
		if templates[i].SortOrder != templates[j].SortOrder {
			return templates[i].SortOrder < templates[j].SortOrder
		}
		return templates[i].Code < templates[j].Code
	})

	return templates
}

func (s PredictionService) ensureGlobalDefinitionValueTypeChangesAllowed(ctx context.Context, poolID string, currentDefinitions []domain.GlobalPredictionDefinition, nextDefinitions []domain.GlobalPredictionDefinition) error {
	currentByCode := make(map[string]domain.GlobalPredictionDefinition, len(currentDefinitions))
	for _, definition := range currentDefinitions {
		currentByCode[normalizeGlobalPredictionCode(definition.Code)] = definition
	}

	var resultsByDefinitionID map[string]struct{}
	for _, nextDefinition := range nextDefinitions {
		currentDefinition, exists := currentByCode[normalizeGlobalPredictionCode(nextDefinition.Code)]
		if !exists || currentDefinition.ID == "" || currentDefinition.ValueType == nextDefinition.ValueType {
			continue
		}

		predictions, err := s.predictions.ListGlobalPredictionsByPoolDefinition(ctx, poolID, currentDefinition.ID)
		if err != nil {
			return err
		}
		if len(predictions) > 0 {
			return domain.ErrPredictionSettingsLocked
		}

		if resultsByDefinitionID == nil {
			results, err := s.predictions.ListGlobalPredictionResults(ctx, poolID)
			if err != nil {
				return err
			}
			resultsByDefinitionID = make(map[string]struct{}, len(results))
			for _, result := range results {
				resultsByDefinitionID[result.DefinitionID] = struct{}{}
			}
		}
		if _, hasResult := resultsByDefinitionID[currentDefinition.ID]; hasResult {
			return domain.ErrPredictionSettingsLocked
		}
	}

	return nil
}

func buildGlobalPrediction(poolID string, userID string, definition domain.GlobalPredictionDefinition, input ports.SaveGlobalPredictionInput, now time.Time) (domain.GlobalPrediction, error) {
	value, err := normalizedGlobalPredictionValue(definition.ValueType, input.ValueText, input.ValueNumber, input.RangeMin, input.RangeMax)
	if err != nil {
		return domain.GlobalPrediction{}, err
	}

	return domain.GlobalPrediction{
		PoolID:       poolID,
		UserID:       strings.TrimSpace(userID),
		DefinitionID: definition.ID,
		Code:         definition.Code,
		ValueType:    definition.ValueType,
		ValueText:    value.ValueText,
		ValueNumber:  value.ValueNumber,
		RangeMin:     value.RangeMin,
		RangeMax:     value.RangeMax,
		CreatedAt:    now,
		UpdatedAt:    now,
	}, nil
}

func buildGlobalPredictionResult(poolID string, userID string, definition domain.GlobalPredictionDefinition, input ports.SaveGlobalPredictionResultInput, now time.Time) (domain.GlobalPredictionResult, error) {
	value, err := normalizedGlobalPredictionValue(globalPredictionResultValueType(definition.ValueType), input.ValueText, input.ValueNumber, input.RangeMin, input.RangeMax)
	if err != nil {
		return domain.GlobalPredictionResult{}, err
	}

	return domain.GlobalPredictionResult{
		PoolID:       poolID,
		DefinitionID: definition.ID,
		Code:         definition.Code,
		ValueType:    definition.ValueType,
		ValueText:    value.ValueText,
		ValueNumber:  value.ValueNumber,
		RangeMin:     value.RangeMin,
		RangeMax:     value.RangeMax,
		RecordedBy:   strings.TrimSpace(userID),
		RecordedAt:   now,
		CreatedAt:    now,
		UpdatedAt:    now,
	}, nil
}

type normalizedGlobalPredictionValueResult struct {
	ValueText   string
	ValueNumber *int
	RangeMin    *int
	RangeMax    *int
}

func normalizedGlobalPredictionValue(valueType domain.GlobalPredictionValueType, valueText string, valueNumber *int, rangeMin *int, rangeMax *int) (normalizedGlobalPredictionValueResult, error) {
	switch valueType {
	case domain.GlobalPredictionValueTypeTeam, domain.GlobalPredictionValueTypePlayer, domain.GlobalPredictionValueTypeText:
		normalizedText := strings.TrimSpace(valueText)
		if normalizedText == "" {
			return normalizedGlobalPredictionValueResult{}, domain.ErrInvalidInput
		}
		return normalizedGlobalPredictionValueResult{ValueText: normalizedText}, nil
	case domain.GlobalPredictionValueTypeNumber:
		if valueNumber == nil || *valueNumber < 0 {
			return normalizedGlobalPredictionValueResult{}, domain.ErrInvalidInput
		}
		value := *valueNumber
		return normalizedGlobalPredictionValueResult{ValueNumber: &value}, nil
	case domain.GlobalPredictionValueTypeBoolean:
		if valueNumber == nil || (*valueNumber != 0 && *valueNumber != 1) {
			return normalizedGlobalPredictionValueResult{}, domain.ErrInvalidInput
		}
		value := *valueNumber
		return normalizedGlobalPredictionValueResult{ValueNumber: &value}, nil
	case domain.GlobalPredictionValueTypeNumberRange:
		if rangeMin == nil || rangeMax == nil || *rangeMin < 0 || *rangeMax < *rangeMin {
			return normalizedGlobalPredictionValueResult{}, domain.ErrInvalidInput
		}
		minValue := *rangeMin
		maxValue := *rangeMax
		return normalizedGlobalPredictionValueResult{RangeMin: &minValue, RangeMax: &maxValue}, nil
	default:
		return normalizedGlobalPredictionValueResult{}, domain.ErrInvalidInput
	}
}

func globalPredictionResultValueType(valueType domain.GlobalPredictionValueType) domain.GlobalPredictionValueType {
	if valueType == domain.GlobalPredictionValueTypeNumberRange {
		return domain.GlobalPredictionValueTypeNumber
	}

	return valueType
}

func resolveAutomaticGlobalPredictionTeamID(code string, matches []domain.Match, results []domain.MatchResult) (string, error) {
	match, result, ok := automaticGlobalPredictionMatchAndResult(code, matches, results)
	if !ok {
		return "", domain.ErrInvalidInput
	}

	winnerID, loserID, ok := matchWinnerAndLoserTeamIDs(match, result)
	if !ok {
		return "", domain.ErrInvalidInput
	}

	switch normalizeGlobalPredictionCode(code) {
	case domain.ScoringRuleGlobalChampion, domain.ScoringRuleGlobalThirdPlace:
		return winnerID, nil
	case domain.ScoringRuleGlobalRunnerUp, domain.ScoringRuleGlobalFourthPlace:
		return loserID, nil
	default:
		return "", domain.ErrInvalidInput
	}
}

func automaticGlobalPredictionMatchAndResult(code string, matches []domain.Match, results []domain.MatchResult) (domain.Match, domain.MatchResult, bool) {
	resultsByMatch := make(map[string]domain.MatchResult, len(results))
	for _, result := range results {
		if normalizeMatchResultStatus(result.ResultStatus) == "final" {
			resultsByMatch[strings.TrimSpace(result.MatchID)] = result
		}
	}

	for _, match := range matches {
		if !matchMatchesAutomaticGlobalPredictionCode(match, code) {
			continue
		}
		result, ok := resultsByMatch[strings.TrimSpace(match.ID)]
		if ok {
			return match, result, true
		}
	}

	return domain.Match{}, domain.MatchResult{}, false
}

func matchMatchesAutomaticGlobalPredictionCode(match domain.Match, code string) bool {
	stageText := normalizedStageText(match)
	isThirdPlaceMatch := strings.Contains(stageText, "third place") || strings.Contains(stageText, "tercer puesto") || strings.Contains(stageText, "bronze")
	isFinalMatch := strings.Contains(stageText, " final ") && !isThirdPlaceMatch

	switch normalizeGlobalPredictionCode(code) {
	case domain.ScoringRuleGlobalChampion, domain.ScoringRuleGlobalRunnerUp:
		return isFinalMatch
	case domain.ScoringRuleGlobalThirdPlace, domain.ScoringRuleGlobalFourthPlace:
		return isThirdPlaceMatch
	default:
		return false
	}
}

func normalizedStageText(match domain.Match) string {
	normalized := normalizeStageWords(match.StageName + " " + match.StageType)
	return " " + strings.Join(strings.Fields(normalized), " ") + " "
}

func normalizeStageWords(value string) string {
	var builder strings.Builder
	for _, currentRune := range strings.ToLower(strings.TrimSpace(value)) {
		switch currentRune {
		case 'á', 'à', 'ä', 'â', 'ã':
			builder.WriteRune('a')
		case 'é', 'è', 'ë', 'ê':
			builder.WriteRune('e')
		case 'í', 'ì', 'ï', 'î':
			builder.WriteRune('i')
		case 'ó', 'ò', 'ö', 'ô', 'õ':
			builder.WriteRune('o')
		case 'ú', 'ù', 'ü', 'û':
			builder.WriteRune('u')
		case 'ñ':
			builder.WriteRune('n')
		case 'ç':
			builder.WriteRune('c')
		default:
			if (currentRune >= 'a' && currentRune <= 'z') || (currentRune >= '0' && currentRune <= '9') {
				builder.WriteRune(currentRune)
			} else {
				builder.WriteRune(' ')
			}
		}
	}
	return builder.String()
}

func matchWinnerAndLoserTeamIDs(match domain.Match, result domain.MatchResult) (string, string, bool) {
	homeTeamID := strings.TrimSpace(match.HomeTeam.ID)
	awayTeamID := strings.TrimSpace(match.AwayTeam.ID)
	if homeTeamID == "" || awayTeamID == "" || result.HomeScore == result.AwayScore {
		return "", "", false
	}
	if result.HomeScore > result.AwayScore {
		return homeTeamID, awayTeamID, true
	}
	return awayTeamID, homeTeamID, true
}

func scoreGlobalPredictions(definition domain.GlobalPredictionDefinition, predictions []domain.GlobalPrediction, result domain.GlobalPredictionResult, aliases []domain.GlobalPredictionAlias, recordedAt time.Time) []domain.PointEvent {
	if !definition.Enabled || !definition.PointsEnabled || definition.Points <= 0 {
		return nil
	}

	events := make([]domain.PointEvent, 0)
	for _, prediction := range predictions {
		if !globalPredictionMatches(prediction, result, aliases) {
			continue
		}
		events = append(events, domain.PointEvent{
			PoolID:             prediction.PoolID,
			UserID:             prediction.UserID,
			GlobalPredictionID: prediction.ID,
			RuleCode:           definition.Code,
			Points:             definition.Points,
			Explanation:        "Prediccion global acertada: " + definition.Label,
			CreatedAt:          recordedAt,
		})
	}

	return events
}

func globalPredictionMatches(prediction domain.GlobalPrediction, result domain.GlobalPredictionResult, aliases []domain.GlobalPredictionAlias) bool {
	if prediction.DefinitionID != result.DefinitionID || prediction.Code != result.Code {
		return false
	}

	switch prediction.ValueType {
	case domain.GlobalPredictionValueTypeTeam, domain.GlobalPredictionValueTypePlayer, domain.GlobalPredictionValueTypeText:
		predictionKey := comparableGlobalText(prediction.ValueText)
		resultKey := comparableGlobalText(result.ValueText)
		if predictionKey == resultKey {
			return true
		}
		for _, alias := range aliases {
			if alias.DefinitionID == prediction.DefinitionID &&
				alias.TargetKey == resultKey &&
				alias.AliasKey == predictionKey {
				return true
			}
		}
		return false
	case domain.GlobalPredictionValueTypeNumber, domain.GlobalPredictionValueTypeBoolean:
		return prediction.ValueNumber != nil && result.ValueNumber != nil && *prediction.ValueNumber == *result.ValueNumber
	case domain.GlobalPredictionValueTypeNumberRange:
		return prediction.RangeMin != nil && prediction.RangeMax != nil && result.ValueNumber != nil && *result.ValueNumber >= *prediction.RangeMin && *result.ValueNumber <= *prediction.RangeMax
	default:
		return false
	}
}

func buildGlobalPredictionAnswerSummary(poolID string, definition domain.GlobalPredictionDefinition, predictions []domain.GlobalPrediction, result *domain.GlobalPredictionResult, aliases []domain.GlobalPredictionAlias) domain.GlobalPredictionAnswerSummary {
	summary := domain.GlobalPredictionAnswerSummary{
		PoolID:       poolID,
		DefinitionID: definition.ID,
		Code:         definition.Code,
		Label:        definition.Label,
		ValueType:    definition.ValueType,
	}
	if result != nil {
		summary.ResultRecorded = true
		summary.ResultValueText = result.ValueText
		summary.ResultNormalizedValue = comparableGlobalText(result.ValueText)
	}

	aliasesByKey := make(map[string]domain.GlobalPredictionAlias, len(aliases))
	for _, alias := range aliases {
		if alias.DefinitionID != definition.ID || alias.TargetKey != summary.ResultNormalizedValue {
			continue
		}
		aliasesByKey[alias.AliasKey] = alias
	}

	groupsByKey := make(map[string]domain.GlobalPredictionAnswerGroup)
	for _, prediction := range predictions {
		if !globalPredictionValueTypeAllowsAliases(prediction.ValueType) {
			continue
		}
		valueText := strings.TrimSpace(prediction.ValueText)
		valueKey := comparableGlobalText(valueText)
		if valueText == "" || valueKey == "" {
			continue
		}
		group := groupsByKey[valueKey]
		if group.ValueText == "" {
			group.ValueText = valueText
			group.NormalizedValue = valueKey
		}
		group.PredictionCount += 1
		groupsByKey[valueKey] = group
	}

	summary.Answers = make([]domain.GlobalPredictionAnswerGroup, 0, len(groupsByKey))
	for key, group := range groupsByKey {
		if summary.ResultRecorded && key == summary.ResultNormalizedValue {
			group.Approved = true
			group.TargetValueText = summary.ResultValueText
			group.TargetNormalizedValue = summary.ResultNormalizedValue
		}
		if alias, exists := aliasesByKey[key]; exists {
			group.Approved = true
			group.AliasID = alias.ID
			group.TargetValueText = alias.TargetText
			group.TargetNormalizedValue = alias.TargetKey
			group.UpdatedBy = alias.UpdatedBy
			group.UpdatedAt = alias.UpdatedAt
		}
		summary.Answers = append(summary.Answers, group)
	}
	sort.Slice(summary.Answers, func(i int, j int) bool {
		left := summary.Answers[i]
		right := summary.Answers[j]
		if left.Approved != right.Approved {
			return left.Approved
		}
		if left.PredictionCount != right.PredictionCount {
			return left.PredictionCount > right.PredictionCount
		}
		return left.ValueText < right.ValueText
	})

	return summary
}

func normalizeGlobalPredictionAliases(values []string, poolID string, userID string, definition domain.GlobalPredictionDefinition, result domain.GlobalPredictionResult, now time.Time) ([]domain.GlobalPredictionAlias, error) {
	if len(values) > 200 {
		return nil, domain.ErrInvalidInput
	}
	targetText := strings.TrimSpace(result.ValueText)
	targetKey := comparableGlobalText(targetText)
	if targetText == "" || targetKey == "" {
		return nil, domain.ErrInvalidInput
	}
	aliases := make([]domain.GlobalPredictionAlias, 0, len(values))
	seenKeys := make(map[string]struct{}, len(values))
	for _, value := range values {
		aliasText := strings.TrimSpace(value)
		aliasKey := comparableGlobalText(aliasText)
		if aliasText == "" || aliasKey == "" {
			return nil, domain.ErrInvalidInput
		}
		if aliasKey == targetKey {
			continue
		}
		if _, exists := seenKeys[aliasKey]; exists {
			continue
		}
		seenKeys[aliasKey] = struct{}{}
		aliases = append(aliases, domain.GlobalPredictionAlias{
			PoolID:       poolID,
			DefinitionID: definition.ID,
			Code:         definition.Code,
			AliasText:    aliasText,
			AliasKey:     aliasKey,
			TargetText:   targetText,
			TargetKey:    targetKey,
			CreatedBy:    userID,
			UpdatedBy:    userID,
			CreatedAt:    now,
			UpdatedAt:    now,
		})
	}

	return aliases, nil
}

func globalPredictionValueTypeAllowsAliases(valueType domain.GlobalPredictionValueType) bool {
	return valueType == domain.GlobalPredictionValueTypePlayer || valueType == domain.GlobalPredictionValueTypeText
}

func confirmedPaymentTotalCents(payments []domain.Payment) int64 {
	total := int64(0)
	for _, payment := range payments {
		if payment.Status == domain.PaymentStatusConfirmed {
			total += payment.AmountCents
		}
	}
	return total
}

func globalPredictionResultsByCode(results []domain.GlobalPredictionResult) map[string]domain.GlobalPredictionResult {
	resultsByCode := make(map[string]domain.GlobalPredictionResult, len(results))
	for _, result := range results {
		resultsByCode[normalizeGlobalPredictionCode(result.Code)] = result
	}
	return resultsByCode
}

func globalPredictionResultByDefinitionID(results []domain.GlobalPredictionResult, definitionID string) *domain.GlobalPredictionResult {
	normalizedDefinitionID := strings.TrimSpace(definitionID)
	for _, result := range results {
		if strings.TrimSpace(result.DefinitionID) == normalizedDefinitionID {
			nextResult := result
			return &nextResult
		}
	}
	return nil
}

func poolParticipantsByUserID(participants []domain.PoolParticipant) map[string]domain.PoolParticipant {
	participantsByUserID := make(map[string]domain.PoolParticipant, len(participants))
	for _, participant := range participants {
		participantsByUserID[strings.TrimSpace(participant.UserID)] = participant
	}
	return participantsByUserID
}

func globalPredictionPrizeTotalCents(definition domain.GlobalPredictionDefinition, confirmedTotalCents int64) int64 {
	switch definition.PrizeType {
	case domain.GlobalPredictionPrizeTypeFixed:
		if definition.PrizeFixedAmountCents > 0 {
			return definition.PrizeFixedAmountCents
		}
	case domain.GlobalPredictionPrizeTypePercentage:
		if definition.PrizePercentage > 0 {
			return int64(math.Round(float64(confirmedTotalCents) * definition.PrizePercentage / 100))
		}
	}
	return 0
}

func globalPredictionPrizeWinners(predictions []domain.GlobalPrediction, result domain.GlobalPredictionResult, aliases []domain.GlobalPredictionAlias, participantsByUserID map[string]domain.PoolParticipant, totalCents int64) []domain.GlobalPredictionPrizeWinner {
	winners := make([]domain.GlobalPredictionPrizeWinner, 0)
	for _, prediction := range predictions {
		if !globalPredictionMatches(prediction, result, aliases) {
			continue
		}
		participant, exists := participantsByUserID[prediction.UserID]
		if !exists || !participant.PrizeEligible {
			continue
		}
		winners = append(winners, domain.GlobalPredictionPrizeWinner{
			UserID:       prediction.UserID,
			UserName:     participantDisplayName(participant),
			Username:     participantUsername(participant),
			PredictionID: prediction.ID,
		})
	}
	sort.Slice(winners, func(i int, j int) bool {
		if winners[i].UserName != winners[j].UserName {
			return winners[i].UserName < winners[j].UserName
		}
		if winners[i].Username != winners[j].Username {
			return winners[i].Username < winners[j].Username
		}
		return winners[i].UserID < winners[j].UserID
	})

	return splitGlobalPredictionPrize(totalCents, winners)
}

func splitGlobalPredictionPrize(totalCents int64, winners []domain.GlobalPredictionPrizeWinner) []domain.GlobalPredictionPrizeWinner {
	if totalCents <= 0 || len(winners) == 0 {
		return winners
	}
	baseAmount := totalCents / int64(len(winners))
	remainder := totalCents % int64(len(winners))
	for index := range winners {
		winners[index].EstimatedAmountCents = baseAmount
		if int64(index) < remainder {
			winners[index].EstimatedAmountCents++
		}
	}
	return winners
}

func participantDisplayName(participant domain.PoolParticipant) string {
	if strings.TrimSpace(participant.UserName) != "" {
		return strings.TrimSpace(participant.UserName)
	}
	return participantUsername(participant)
}

func participantUsername(participant domain.PoolParticipant) string {
	if strings.TrimSpace(participant.Username) != "" {
		return strings.TrimSpace(participant.Username)
	}
	return strings.TrimSpace(participant.UserID)
}

func comparableGlobalText(value string) string {
	var builder strings.Builder
	for _, currentRune := range strings.ToLower(strings.TrimSpace(value)) {
		switch currentRune {
		case 'á', 'à', 'ä', 'â', 'ã':
			builder.WriteRune('a')
		case 'é', 'è', 'ë', 'ê':
			builder.WriteRune('e')
		case 'í', 'ì', 'ï', 'î':
			builder.WriteRune('i')
		case 'ó', 'ò', 'ö', 'ô', 'õ':
			builder.WriteRune('o')
		case 'ú', 'ù', 'ü', 'û':
			builder.WriteRune('u')
		case 'ñ':
			builder.WriteRune('n')
		case 'ç':
			builder.WriteRune('c')
		default:
			if (currentRune >= 'a' && currentRune <= 'z') || (currentRune >= '0' && currentRune <= '9') {
				builder.WriteRune(currentRune)
			}
		}
	}
	return builder.String()
}

func normalizeGlobalPredictionCode(code string) string {
	return strings.ToLower(strings.TrimSpace(code))
}

func normalizeGlobalPredictionValueType(valueType string) domain.GlobalPredictionValueType {
	switch domain.GlobalPredictionValueType(strings.ToLower(strings.TrimSpace(valueType))) {
	case domain.GlobalPredictionValueTypeTeam:
		return domain.GlobalPredictionValueTypeTeam
	case domain.GlobalPredictionValueTypePlayer:
		return domain.GlobalPredictionValueTypePlayer
	case domain.GlobalPredictionValueTypeText:
		return domain.GlobalPredictionValueTypeText
	case domain.GlobalPredictionValueTypeNumber:
		return domain.GlobalPredictionValueTypeNumber
	case domain.GlobalPredictionValueTypeNumberRange:
		return domain.GlobalPredictionValueTypeNumberRange
	case domain.GlobalPredictionValueTypeBoolean:
		return domain.GlobalPredictionValueTypeBoolean
	default:
		return ""
	}
}

func normalizeGlobalPredictionTemplateSport(sport string) string {
	normalizedSport := strings.ToLower(strings.TrimSpace(sport))
	if normalizedSport == "" {
		return domain.GlobalPredictionSportGeneral
	}
	return normalizedSport
}

func normalizeGlobalPredictionTemplateCategory(category string) string {
	normalizedCategory := strings.ToLower(strings.TrimSpace(category))
	if normalizedCategory == "" {
		return "general"
	}
	return normalizedCategory
}

func normalizeGlobalPredictionResolutionMode(mode string) string {
	normalizedMode := strings.ToLower(strings.TrimSpace(mode))
	if normalizedMode == "" {
		return domain.GlobalPredictionResolutionManual
	}
	if normalizedMode != domain.GlobalPredictionResolutionManual && normalizedMode != domain.GlobalPredictionResolutionAutomatic {
		return ""
	}
	return normalizedMode
}

func validManualProbability(value *float64) bool {
	if value == nil {
		return true
	}

	return *value >= 0 && *value <= 100
}

func cloneFloat64Pointer(value *float64) *float64 {
	if value == nil {
		return nil
	}
	clone := *value
	return &clone
}

func cloneBoolPointer(value *bool) *bool {
	if value == nil {
		return nil
	}
	clone := *value
	return &clone
}

func cloneTimePointer(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	clone := value.UTC()
	return &clone
}

func matchUnderdogBonusByMatch(bonuses []domain.MatchUnderdogBonus, matchID string) *domain.MatchUnderdogBonus {
	for _, bonus := range bonuses {
		if bonus.MatchID == matchID {
			nextBonus := bonus
			return &nextBonus
		}
	}

	return nil
}

func matchUnderdogBonusApplies(bonus *domain.MatchUnderdogBonus, resultOutcome domain.MatchOutcome) bool {
	return bonus != nil && bonus.Enabled && bonus.Outcome != "" && bonus.Outcome == resultOutcome
}

func underdogBonusForLock(bonus *domain.MatchUnderdogBonus, lockedAt time.Time) *domain.MatchUnderdogBonus {
	if bonus == nil || !bonus.Enabled || bonus.Outcome == "" {
		return nil
	}
	if bonus.LockedAt != nil {
		return bonus
	}

	lockedBonus := *bonus
	lockedAtCopy := lockedAt
	lockedBonus.LockedAt = &lockedAtCopy
	return &lockedBonus
}

func matchOutcomeLabel(outcome domain.MatchOutcome) string {
	switch outcome {
	case domain.MatchOutcomeHome:
		return "local"
	case domain.MatchOutcomeDraw:
		return "empate"
	case domain.MatchOutcomeAway:
		return "visitante"
	default:
		return "sorpresa"
	}
}

func normalizeMatchOutcome(value string) domain.MatchOutcome {
	switch domain.MatchOutcome(strings.ToLower(strings.TrimSpace(value))) {
	case domain.MatchOutcomeHome:
		return domain.MatchOutcomeHome
	case domain.MatchOutcomeDraw:
		return domain.MatchOutcomeDraw
	case domain.MatchOutcomeAway:
		return domain.MatchOutcomeAway
	default:
		return ""
	}
}

func normalizedPredictionMode(mode domain.PredictionMode) domain.PredictionMode {
	switch mode {
	case domain.PredictionModeScore, domain.PredictionModeOutcome, domain.PredictionModeScoreWithOutcome:
		return mode
	default:
		return domain.DefaultPredictionMode()
	}
}

func normalizedMatchResultScoringMode(mode domain.MatchResultScoringMode) domain.MatchResultScoringMode {
	switch mode {
	case domain.MatchResultScoringModeExclusive, domain.MatchResultScoringModeCumulative:
		return mode
	default:
		return domain.DefaultMatchResultScoringMode()
	}
}

func predictionModeAllowsScore(mode domain.PredictionMode) bool {
	switch normalizedPredictionMode(mode) {
	case domain.PredictionModeScore, domain.PredictionModeScoreWithOutcome:
		return true
	default:
		return false
	}
}

func predictionModeAllowsOutcomeInput(mode domain.PredictionMode) bool {
	return normalizedPredictionMode(mode) == domain.PredictionModeOutcome
}

func predictionOutcome(prediction domain.Prediction) domain.MatchOutcome {
	if prediction.Outcome != "" {
		return prediction.Outcome
	}
	if predictionHasScore(prediction) {
		return outcomeFromScore(prediction.HomeScore, prediction.AwayScore)
	}
	return ""
}

func predictionHasScore(prediction domain.Prediction) bool {
	return prediction.HasScore || prediction.Outcome == ""
}

func (s PredictionService) scoreStandingPredictionEvents(ctx context.Context, pool domain.Pool, currentMatch domain.Match, currentResult domain.MatchResult, rules []domain.ScoringRule, createdAt time.Time) (string, []domain.PointEvent, error) {
	groupID := standingPredictionGroupID(currentMatch)
	rule, enabled := scoringRuleByCode(rules, domain.ScoringRuleGroupPositionExact)
	if !enabled {
		return groupID, nil, nil
	}

	standings, err := s.predictions.ListStandingsByPoolGroup(ctx, pool.ID, groupID)
	if err != nil {
		return "", nil, err
	}
	if len(standings) == 0 {
		return groupID, nil, nil
	}

	matches, err := s.predictions.ListMatches(ctx, pool.TournamentID)
	if err != nil {
		return "", nil, err
	}
	results, err := s.predictions.ListMatchResults(ctx, pool.ID)
	if err != nil {
		return "", nil, err
	}

	resultsByMatch := indexMatchResultsByMatch(results)
	resultsByMatch[currentResult.MatchID] = currentResult

	return groupID, scoreStandingPredictions(pool.ID, groupID, matches, resultsByMatch, standings, rule, createdAt), nil
}

func scoringRuleByCode(rules []domain.ScoringRule, code string) (domain.ScoringRule, bool) {
	for _, rule := range rules {
		if rule.Code == code && rule.Enabled {
			return rule, true
		}
	}

	return domain.ScoringRule{}, false
}

func scoringRuleByCodeIncludingDisabled(rules []domain.ScoringRule, code string) (domain.ScoringRule, bool) {
	for _, rule := range rules {
		if rule.Code == code {
			return rule, true
		}
	}

	return domain.ScoringRule{}, false
}

func scoreStandingPredictions(poolID string, groupID string, matches []domain.Match, resultsByMatch map[string]domain.MatchResult, standings []domain.StandingPrediction, rule domain.ScoringRule, createdAt time.Time) []domain.PointEvent {
	rows, complete := officialStandingRows(groupID, matches, resultsByMatch)
	if !complete {
		return nil
	}

	events := make([]domain.PointEvent, 0, len(standings))
	for _, prediction := range standings {
		if prediction.GroupID != groupID {
			continue
		}

		correctPositions := 0
		for index, teamID := range prediction.TeamIDs {
			if index >= len(rows) {
				break
			}
			if teamID == rows[index].TeamID {
				correctPositions++
			}
		}
		if correctPositions == 0 {
			continue
		}

		events = append(events, domain.PointEvent{
			PoolID:               poolID,
			UserID:               prediction.UserID,
			StandingPredictionID: prediction.ID,
			RuleCode:             rule.Code,
			Points:               correctPositions * rule.Points,
			Explanation:          standingPointExplanation(correctPositions),
			CreatedAt:            createdAt,
		})
	}

	return events
}

type officialStandingRow struct {
	TeamID         string
	Points         int
	GoalsFor       int
	GoalsAgainst   int
	GoalDifference int
}

func officialStandingRows(groupID string, matches []domain.Match, resultsByMatch map[string]domain.MatchResult) ([]officialStandingRow, bool) {
	rowsByTeam := make(map[string]*officialStandingRow)
	groupMatchCount := 0
	for _, match := range matches {
		if standingPredictionGroupID(match) != groupID {
			continue
		}

		homeTeamID := standingTeamID(match.HomeTeam, match.HomeSlot)
		awayTeamID := standingTeamID(match.AwayTeam, match.AwaySlot)
		if homeTeamID == "" || awayTeamID == "" {
			return nil, false
		}
		result, ok := resultsByMatch[match.ID]
		if !ok {
			return nil, false
		}
		groupMatchCount++

		homeRow := officialStandingRowForTeam(rowsByTeam, homeTeamID)
		awayRow := officialStandingRowForTeam(rowsByTeam, awayTeamID)
		homeRow.GoalsFor += result.HomeScore
		homeRow.GoalsAgainst += result.AwayScore
		awayRow.GoalsFor += result.AwayScore
		awayRow.GoalsAgainst += result.HomeScore
		homeRow.GoalDifference = homeRow.GoalsFor - homeRow.GoalsAgainst
		awayRow.GoalDifference = awayRow.GoalsFor - awayRow.GoalsAgainst

		switch matchOutcome(result.HomeScore, result.AwayScore) {
		case 1:
			homeRow.Points += 3
		case -1:
			awayRow.Points += 3
		default:
			homeRow.Points++
			awayRow.Points++
		}
	}
	if groupMatchCount == 0 || len(rowsByTeam) < 2 {
		return nil, false
	}

	rows := make([]officialStandingRow, 0, len(rowsByTeam))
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
		return rows[i].TeamID < rows[j].TeamID
	})
	if hasUnresolvedStandingTie(rows) {
		return nil, false
	}

	return rows, true
}

func hasUnresolvedStandingTie(rows []officialStandingRow) bool {
	for index := 1; index < len(rows); index++ {
		if rows[index-1].Points == rows[index].Points &&
			rows[index-1].GoalDifference == rows[index].GoalDifference &&
			rows[index-1].GoalsFor == rows[index].GoalsFor {
			return true
		}
	}

	return false
}

func officialStandingRowForTeam(rowsByTeam map[string]*officialStandingRow, teamID string) *officialStandingRow {
	row, exists := rowsByTeam[teamID]
	if exists {
		return row
	}

	row = &officialStandingRow{TeamID: teamID}
	rowsByTeam[teamID] = row
	return row
}

func standingPointExplanation(correctPositions int) string {
	if correctPositions == 1 {
		return "1 posicion exacta de grupo"
	}
	return strconv.Itoa(correctPositions) + " posiciones exactas de grupo"
}

func matchOutcome(homeScore int, awayScore int) int {
	switch {
	case homeScore > awayScore:
		return 1
	case awayScore > homeScore:
		return -1
	default:
		return 0
	}
}

func outcomeFromScore(homeScore int, awayScore int) domain.MatchOutcome {
	switch matchOutcome(homeScore, awayScore) {
	case 1:
		return domain.MatchOutcomeHome
	case -1:
		return domain.MatchOutcomeAway
	default:
		return domain.MatchOutcomeDraw
	}
}

func buildRanking(participants []domain.PoolParticipant, totals []domain.UserPointTotal, tiebreakers []domain.RankingTiebreaker, manualTiebreakers []domain.RankingManualTiebreaker) []domain.RankingEntry {
	totalsByUser := make(map[string]domain.UserPointTotal, len(totals))
	for _, total := range totals {
		totalsByUser[total.UserID] = total
	}
	enabledTiebreakers := enabledRankingTiebreakers(tiebreakers)
	manualPriorities := rankingManualPriorities(manualTiebreakers)

	entries := make([]domain.RankingEntry, 0, len(participants))
	for _, participant := range participants {
		total := totalsByUser[participant.UserID]
		entries = append(entries, domain.RankingEntry{
			Participant: participant,
			Points:      total.Points,
			EventCount:  total.EventCount,
			RuleCounts:  total.RuleCounts,
		})
	}

	sort.SliceStable(entries, func(i int, j int) bool {
		if entries[i].Points != entries[j].Points {
			return entries[i].Points > entries[j].Points
		}
		for _, tiebreaker := range enabledTiebreakers {
			leftScore := rankingTiebreakerScore(entries[i], tiebreaker.Code)
			rightScore := rankingTiebreakerScore(entries[j], tiebreaker.Code)
			if leftScore != rightScore {
				return leftScore > rightScore
			}
		}
		leftManualPriority, leftHasManualPriority := manualPriorities[entries[i].Participant.UserID]
		rightManualPriority, rightHasManualPriority := manualPriorities[entries[j].Participant.UserID]
		if leftHasManualPriority != rightHasManualPriority {
			return leftHasManualPriority
		}
		if leftHasManualPriority && leftManualPriority != rightManualPriority {
			return leftManualPriority < rightManualPriority
		}
		leftName := rankingParticipantSortName(entries[i].Participant)
		rightName := rankingParticipantSortName(entries[j].Participant)
		if leftName != rightName {
			return leftName < rightName
		}
		return entries[i].Participant.UserID < entries[j].Participant.UserID
	})

	previousPoints := 0
	for index := range entries {
		if index == 0 || entries[index].Points != previousPoints || !rankingEntriesTie(entries[index], entries[index-1], enabledTiebreakers, manualPriorities) {
			entries[index].Position = index + 1
			previousPoints = entries[index].Points
			continue
		}
		entries[index].Position = entries[index-1].Position
	}

	return entries
}

func enabledRankingTiebreakers(tiebreakers []domain.RankingTiebreaker) []domain.RankingTiebreaker {
	enabled := make([]domain.RankingTiebreaker, 0, len(tiebreakers))
	for _, tiebreaker := range tiebreakers {
		if tiebreaker.Enabled {
			enabled = append(enabled, tiebreaker)
		}
	}
	sort.SliceStable(enabled, func(i int, j int) bool {
		if enabled[i].Priority != enabled[j].Priority {
			return enabled[i].Priority < enabled[j].Priority
		}
		return enabled[i].Code < enabled[j].Code
	})
	return enabled
}

func rankingManualPriorities(tiebreakers []domain.RankingManualTiebreaker) map[string]int {
	priorities := make(map[string]int, len(tiebreakers))
	for _, tiebreaker := range tiebreakers {
		if strings.TrimSpace(tiebreaker.UserID) == "" || tiebreaker.Priority <= 0 {
			continue
		}
		priorities[tiebreaker.UserID] = tiebreaker.Priority
	}
	return priorities
}

func rankingEntriesTie(left domain.RankingEntry, right domain.RankingEntry, tiebreakers []domain.RankingTiebreaker, manualPriorities map[string]int) bool {
	if left.Points != right.Points {
		return false
	}
	for _, tiebreaker := range tiebreakers {
		if rankingTiebreakerScore(left, tiebreaker.Code) != rankingTiebreakerScore(right, tiebreaker.Code) {
			return false
		}
	}
	leftManualPriority, leftHasManualPriority := manualPriorities[left.Participant.UserID]
	rightManualPriority, rightHasManualPriority := manualPriorities[right.Participant.UserID]
	if leftHasManualPriority != rightHasManualPriority {
		return false
	}
	if leftHasManualPriority && leftManualPriority != rightManualPriority {
		return false
	}
	return true
}

func rankingTiebreakerScore(entry domain.RankingEntry, code string) int {
	switch code {
	case domain.RankingTiebreakerExactScore:
		return entry.RuleCounts[domain.ScoringRuleExactScore]
	case domain.RankingTiebreakerMatchResult:
		return entry.RuleCounts[domain.ScoringRuleMatchResult]
	case domain.RankingTiebreakerGroupPosition:
		return entry.RuleCounts[domain.ScoringRuleGroupPositionExact]
	case domain.RankingTiebreakerUnderdogBonus:
		return entry.RuleCounts[domain.ScoringRuleUnderdogBonus]
	case domain.RankingTiebreakerGlobalPoints:
		total := 0
		for ruleCode, count := range entry.RuleCounts {
			if strings.HasPrefix(ruleCode, "global_") {
				total += count
			}
		}
		return total
	case domain.RankingTiebreakerTotalEventCount:
		return entry.EventCount
	default:
		return 0
	}
}

func rankingParticipantSortName(participant domain.PoolParticipant) string {
	if strings.TrimSpace(participant.Username) != "" {
		return strings.ToLower(strings.TrimSpace(participant.Username))
	}
	if strings.TrimSpace(participant.UserName) != "" {
		return strings.ToLower(strings.TrimSpace(participant.UserName))
	}
	return strings.ToLower(strings.TrimSpace(participant.UserID))
}

func poolHasParticipant(pool domain.Pool, userID string) bool {
	for _, participant := range pool.Participants {
		if participant.UserID == userID {
			return true
		}
	}

	return false
}

func isValidPredictionCloseHours(hours int) bool {
	return hours >= 0 && hours <= domain.MaxPredictionCloseHoursBefore
}

func isMatchPredictionClosed(match domain.Match, closeHours int, now time.Time) bool {
	if match.StartsAt.IsZero() {
		return false
	}

	closesAt := match.StartsAt.Add(-time.Duration(closeHours) * time.Hour)
	return !now.Before(closesAt)
}

func isStandingPredictionClosed(matches []domain.Match, groupID string, closeHours int, now time.Time) bool {
	var firstStartsAt time.Time
	for _, match := range matches {
		if standingPredictionGroupID(match) != groupID || match.StartsAt.IsZero() {
			continue
		}
		if firstStartsAt.IsZero() || match.StartsAt.Before(firstStartsAt) {
			firstStartsAt = match.StartsAt
		}
	}
	if firstStartsAt.IsZero() {
		return false
	}

	closesAt := firstStartsAt.Add(-time.Duration(closeHours) * time.Hour)
	return !now.Before(closesAt)
}

func normalizeStandingTeamIDs(teamIDs []string) ([]string, bool) {
	if len(teamIDs) < 2 || len(teamIDs) > 128 {
		return nil, false
	}

	normalized := make([]string, 0, len(teamIDs))
	seen := make(map[string]struct{}, len(teamIDs))
	for _, teamID := range teamIDs {
		trimmed := strings.TrimSpace(teamID)
		if trimmed == "" {
			return nil, false
		}
		if _, exists := seen[trimmed]; exists {
			return nil, false
		}
		seen[trimmed] = struct{}{}
		normalized = append(normalized, trimmed)
	}

	return normalized, true
}

func standingTeamIDsMatchGroup(matches []domain.Match, groupID string, teamIDs []string) bool {
	validTeamIDs := make(map[string]struct{})
	for _, match := range matches {
		if standingPredictionGroupID(match) != groupID {
			continue
		}
		addStandingTeamID(validTeamIDs, match.HomeTeam, match.HomeSlot)
		addStandingTeamID(validTeamIDs, match.AwayTeam, match.AwaySlot)
	}
	if len(validTeamIDs) < 2 || len(validTeamIDs) != len(teamIDs) {
		return false
	}

	for _, teamID := range teamIDs {
		if _, exists := validTeamIDs[teamID]; !exists {
			return false
		}
	}

	return true
}

func addStandingTeamID(teamIDs map[string]struct{}, team domain.Team, slot string) {
	teamID := standingTeamID(team, slot)
	if teamID == "" {
		return
	}
	teamIDs[teamID] = struct{}{}
}

func standingTeamID(team domain.Team, slot string) string {
	if strings.TrimSpace(team.ID) != "" {
		return strings.TrimSpace(team.ID)
	}
	return strings.TrimSpace(slot)
}

func standingPredictionGroupID(match domain.Match) string {
	stageID := normalizeStandingGroupPart(match.StageID)
	if stageID == "" {
		stageID = "stage-pending"
	}

	groupValue := strings.TrimSpace(match.GroupID)
	if groupValue == "" {
		groupValue = strings.TrimSpace(match.GroupName)
	}
	if groupValue == "" {
		groupValue = "general"
	}

	return "prediction-group-" + stageID + "-" + normalizeStandingGroupPart(groupValue)
}

func normalizeStandingGroupPart(value string) string {
	var builder strings.Builder
	lastWasSeparator := true
	for _, char := range strings.ToLower(strings.TrimSpace(value)) {
		isAlphaNumeric := (char >= 'a' && char <= 'z') || (char >= '0' && char <= '9')
		if isAlphaNumeric {
			builder.WriteRune(char)
			lastWasSeparator = false
			continue
		}
		if !lastWasSeparator {
			builder.WriteByte('-')
			lastWasSeparator = true
		}
	}

	return strings.Trim(builder.String(), "-")
}

func indexPredictionsByMatch(predictions []domain.Prediction) map[string]domain.Prediction {
	indexed := make(map[string]domain.Prediction, len(predictions))
	for _, prediction := range predictions {
		indexed[prediction.MatchID] = prediction
	}

	return indexed
}

func indexMatchResultsByMatch(results []domain.MatchResult) map[string]domain.MatchResult {
	indexed := make(map[string]domain.MatchResult, len(results))
	for _, result := range results {
		indexed[result.MatchID] = result
	}

	return indexed
}

func indexPointTotalsByPrediction(totals []domain.PredictionPointTotal) map[string]domain.PredictionPointTotal {
	indexed := make(map[string]domain.PredictionPointTotal, len(totals))
	for _, total := range totals {
		indexed[total.PredictionID] = total
	}

	return indexed
}

func predictionMatchStatus(hasPrediction bool, closed bool, hasOfficialResult bool, scored bool) domain.PredictionMatchStatusCode {
	switch {
	case scored:
		return domain.PredictionMatchStatusScored
	case hasOfficialResult:
		return domain.PredictionMatchStatusOfficialResult
	case closed:
		return domain.PredictionMatchStatusClosed
	case hasPrediction:
		return domain.PredictionMatchStatusComplete
	default:
		return domain.PredictionMatchStatusPending
	}
}
