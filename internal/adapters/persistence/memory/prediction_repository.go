package memory

import (
	"context"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"pollavar-back/internal/core/domain"
)

type PredictionRepository struct {
	mu                sync.RWMutex
	predictions       map[string]domain.Prediction
	standings         map[string]domain.StandingPrediction
	globalTemplates   map[string]domain.GlobalPredictionTemplate
	globalDefinitions map[string]domain.GlobalPredictionDefinition
	globalPredictions map[string]domain.GlobalPrediction
	globalResults     map[string]domain.GlobalPredictionResult
	globalAliases     map[string]domain.GlobalPredictionAlias
	matches           map[string]domain.Match
	results           map[string]domain.MatchResult
	snapshots         map[string]domain.PredictionSnapshot
	bonuses           map[string]domain.MatchUnderdogBonus
	advancementRules  map[string][]domain.AdvancementRule
	officialStandings map[string][]domain.OfficialStanding
	standingAuditLogs []domain.OfficialStandingAuditLog
	auditLogs         []domain.MatchResultAuditLog
	poolAuditLogs     []domain.AuditLog
	pointEvents       []domain.PointEvent
}

func NewPredictionRepository() *PredictionRepository {
	repository := &PredictionRepository{
		predictions:       make(map[string]domain.Prediction),
		standings:         make(map[string]domain.StandingPrediction),
		globalTemplates:   make(map[string]domain.GlobalPredictionTemplate),
		globalDefinitions: make(map[string]domain.GlobalPredictionDefinition),
		globalPredictions: make(map[string]domain.GlobalPrediction),
		globalResults:     make(map[string]domain.GlobalPredictionResult),
		globalAliases:     make(map[string]domain.GlobalPredictionAlias),
		matches:           make(map[string]domain.Match),
		results:           make(map[string]domain.MatchResult),
		snapshots:         make(map[string]domain.PredictionSnapshot),
		bonuses:           make(map[string]domain.MatchUnderdogBonus),
		advancementRules:  make(map[string][]domain.AdvancementRule),
		officialStandings: make(map[string][]domain.OfficialStanding),
	}
	for _, match := range worldCup2026Matches() {
		repository.matches[matchKey(match.TournamentID, match.ID)] = match
	}
	repository.advancementRules["fifa-world-cup-2026"] = worldCup2026AdvancementRules()

	return repository
}

func (r *PredictionRepository) GetMatch(ctx context.Context, tournamentID string, matchID string) (domain.Match, error) {
	if err := ctx.Err(); err != nil {
		return domain.Match{}, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	match, exists := r.matches[matchKey(tournamentID, matchID)]
	if !exists {
		return domain.Match{}, domain.ErrMatchNotFound
	}

	return match, nil
}

func (r *PredictionRepository) ListMatches(ctx context.Context, tournamentID string) ([]domain.Match, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	normalizedTournamentID := strings.TrimSpace(tournamentID)
	matches := make([]domain.Match, 0)
	for _, match := range r.matches {
		if match.TournamentID == normalizedTournamentID {
			matches = append(matches, match)
		}
	}
	sort.Slice(matches, func(i int, j int) bool {
		if matches[i].MatchNumber != matches[j].MatchNumber {
			return matches[i].MatchNumber < matches[j].MatchNumber
		}
		if !matches[i].StartsAt.Equal(matches[j].StartsAt) {
			return matches[i].StartsAt.Before(matches[j].StartsAt)
		}
		return matches[i].ID < matches[j].ID
	})

	return slices.Clone(matches), nil
}

func (r *PredictionRepository) ListAdvancementRules(ctx context.Context, tournamentID string) ([]domain.AdvancementRule, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	return slices.Clone(r.advancementRules[strings.TrimSpace(tournamentID)]), nil
}

func (r *PredictionRepository) ListOfficialStandings(ctx context.Context, poolID string, stageID string, groupID string) ([]domain.OfficialStanding, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()

	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedStageID := strings.TrimSpace(stageID)
	normalizedGroupID := strings.TrimSpace(groupID)
	standings := make([]domain.OfficialStanding, 0)
	for key, rows := range r.officialStandings {
		keyPoolID, keyStageID, keyGroupID := officialStandingKeyParts(key)
		if keyPoolID != normalizedPoolID {
			continue
		}
		if normalizedStageID != "" && keyStageID != normalizedStageID {
			continue
		}
		if normalizedGroupID != "" && keyGroupID != normalizedGroupID {
			continue
		}
		standings = append(standings, rows...)
	}
	sortOfficialStandings(standings)
	return slices.Clone(standings), nil
}

func (r *PredictionRepository) ReplaceOfficialStandings(ctx context.Context, poolID string, tournamentID string, stageID string, groupID string, standings []domain.OfficialStanding, actorUserID string, reason string) ([]domain.OfficialStanding, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedTournamentID := strings.TrimSpace(tournamentID)
	normalizedStageID := strings.TrimSpace(stageID)
	normalizedGroupID := strings.TrimSpace(groupID)
	if normalizedPoolID == "" || normalizedTournamentID == "" || normalizedStageID == "" || len(standings) == 0 {
		return nil, domain.ErrInvalidInput
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	key := officialStandingKey(normalizedPoolID, normalizedStageID, normalizedGroupID)
	previous := slices.Clone(r.officialStandings[key])
	now := time.Now().UTC()
	saved := make([]domain.OfficialStanding, 0, len(standings))
	for _, standing := range standings {
		standing.PoolID = normalizedPoolID
		standing.TournamentID = normalizedTournamentID
		standing.StageID = normalizedStageID
		standing.GroupID = normalizedGroupID
		standing.Reason = strings.TrimSpace(reason)
		standing.UpdatedBy = strings.TrimSpace(actorUserID)
		standing.UpdatedAt = now
		saved = append(saved, standing)
	}
	sortOfficialStandings(saved)
	r.officialStandings[key] = saved

	auditID, err := newID()
	if err != nil {
		return nil, err
	}
	r.standingAuditLogs = append(r.standingAuditLogs, domain.OfficialStandingAuditLog{
		ID:           auditID,
		PoolID:       normalizedPoolID,
		TournamentID: normalizedTournamentID,
		StageID:      normalizedStageID,
		GroupID:      normalizedGroupID,
		ActorUserID:  strings.TrimSpace(actorUserID),
		Action:       domain.OfficialStandingAuditActionReplaced,
		Previous:     previous,
		Current:      slices.Clone(saved),
		Reason:       strings.TrimSpace(reason),
		CreatedAt:    now,
	})

	return slices.Clone(saved), nil
}

func (r *PredictionRepository) ListOfficialStandingAuditLogs(ctx context.Context, poolID string, stageID string, groupID string) ([]domain.OfficialStandingAuditLog, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()

	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedStageID := strings.TrimSpace(stageID)
	normalizedGroupID := strings.TrimSpace(groupID)
	logs := make([]domain.OfficialStandingAuditLog, 0)
	for _, log := range r.standingAuditLogs {
		if log.PoolID != normalizedPoolID || log.StageID != normalizedStageID || log.GroupID != normalizedGroupID {
			continue
		}
		logs = append(logs, log)
	}
	sort.SliceStable(logs, func(i int, j int) bool {
		return logs[i].CreatedAt.Before(logs[j].CreatedAt)
	})
	return logs, nil
}

func (r *PredictionRepository) ListMatchResults(ctx context.Context, poolID string) ([]domain.MatchResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	normalizedPoolID := strings.TrimSpace(poolID)
	results := make([]domain.MatchResult, 0)
	for key, result := range r.results {
		if strings.HasPrefix(key, matchResultKeyPrefix(normalizedPoolID)) {
			results = append(results, result)
		}
	}
	sort.Slice(results, func(i int, j int) bool {
		return results[i].MatchID < results[j].MatchID
	})

	return slices.Clone(results), nil
}

func (r *PredictionRepository) HasPoolPredictionActivity(ctx context.Context, poolID string) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	normalizedPoolID := strings.TrimSpace(poolID)
	for _, prediction := range r.predictions {
		if prediction.PoolID == normalizedPoolID {
			return true, nil
		}
	}
	for _, prediction := range r.standings {
		if prediction.PoolID == normalizedPoolID {
			return true, nil
		}
	}
	for _, prediction := range r.globalPredictions {
		if prediction.PoolID == normalizedPoolID {
			return true, nil
		}
	}
	for key := range r.globalResults {
		if strings.HasPrefix(key, matchResultKeyPrefix(normalizedPoolID)) {
			return true, nil
		}
	}
	for key := range r.results {
		if strings.HasPrefix(key, matchResultKeyPrefix(normalizedPoolID)) {
			return true, nil
		}
	}
	for snapshotKey := range r.snapshots {
		if strings.HasPrefix(snapshotKey, matchResultKeyPrefix(normalizedPoolID)) {
			return true, nil
		}
	}
	for _, event := range r.pointEvents {
		if event.PoolID == normalizedPoolID {
			return true, nil
		}
	}

	return false, nil
}

func (r *PredictionRepository) ListMatchResultAuditLogs(ctx context.Context, poolID string, matchID string) ([]domain.MatchResultAuditLog, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedMatchID := strings.TrimSpace(matchID)
	logs := make([]domain.MatchResultAuditLog, 0)
	for _, log := range r.auditLogs {
		if log.PoolID == normalizedPoolID && log.MatchID == normalizedMatchID {
			logs = append(logs, cloneMatchResultAuditLog(log))
		}
	}
	sort.Slice(logs, func(i int, j int) bool {
		if !logs[i].CreatedAt.Equal(logs[j].CreatedAt) {
			return logs[i].CreatedAt.Before(logs[j].CreatedAt)
		}
		return logs[i].ID < logs[j].ID
	})

	return logs, nil
}

func (r *PredictionRepository) ListAuditLogs(ctx context.Context, poolID string, filter domain.AuditLogFilter) ([]domain.AuditLog, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	limit := filter.Limit
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	logs := make([]domain.AuditLog, 0)
	for i := len(r.poolAuditLogs) - 1; i >= 0; i-- {
		log := r.poolAuditLogs[i]
		if !strings.Contains(log.Metadata, strings.TrimSpace(poolID)) {
			continue
		}
		if filter.EntityType != "" && log.EntityType != strings.TrimSpace(filter.EntityType) {
			continue
		}
		if filter.Action != "" && log.Action != strings.TrimSpace(filter.Action) {
			continue
		}
		if filter.ActorID != "" && log.ActorUserID != strings.TrimSpace(filter.ActorID) {
			continue
		}
		if filter.From != nil && log.CreatedAt.Before(*filter.From) {
			continue
		}
		if filter.To != nil && log.CreatedAt.After(*filter.To) {
			continue
		}
		logs = append(logs, log)
		if len(logs) >= limit {
			break
		}
	}

	return logs, nil
}

func (r *PredictionRepository) InsertPoolAuditLog(ctx context.Context, poolID string, actorUserID string, action string, metadata string) (domain.AuditLog, error) {
	if err := ctx.Err(); err != nil {
		return domain.AuditLog{}, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	id, err := newID()
	if err != nil {
		return domain.AuditLog{}, err
	}
	log := domain.AuditLog{
		ID:          id,
		ActorUserID: strings.TrimSpace(actorUserID),
		EntityType:  "pool",
		EntityID:    strings.TrimSpace(poolID),
		Action:      strings.TrimSpace(action),
		Metadata:    metadata,
		CreatedAt:   time.Now().UTC(),
	}
	r.poolAuditLogs = append(r.poolAuditLogs, log)
	return log, nil
}

func (r *PredictionRepository) ListPredictionReportRows(ctx context.Context, poolID string) ([]domain.PredictionReportRow, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	rows := make([]domain.PredictionReportRow, 0)
	for _, prediction := range r.predictions {
		if prediction.PoolID != strings.TrimSpace(poolID) {
			continue
		}
		var homeScore *int
		var awayScore *int
		if prediction.HasScore {
			home := prediction.HomeScore
			away := prediction.AwayScore
			homeScore = &home
			awayScore = &away
		}
		rows = append(rows, domain.PredictionReportRow{
			Type:         "match",
			PoolID:       prediction.PoolID,
			UserID:       prediction.UserID,
			PredictionID: prediction.ID,
			MatchID:      prediction.MatchID,
			HomeScore:    homeScore,
			AwayScore:    awayScore,
			Outcome:      prediction.Outcome,
			CreatedAt:    prediction.CreatedAt,
			UpdatedAt:    prediction.UpdatedAt,
		})
	}
	for _, prediction := range r.globalPredictions {
		if prediction.PoolID != strings.TrimSpace(poolID) {
			continue
		}
		rows = append(rows, domain.PredictionReportRow{
			Type:           "global",
			PoolID:         prediction.PoolID,
			UserID:         prediction.UserID,
			PredictionID:   prediction.ID,
			DefinitionCode: prediction.Code,
			ValueType:      string(prediction.ValueType),
			ValueText:      prediction.ValueText,
			ValueNumber:    prediction.ValueNumber,
			RangeMin:       prediction.RangeMin,
			RangeMax:       prediction.RangeMax,
			CreatedAt:      prediction.CreatedAt,
			UpdatedAt:      prediction.UpdatedAt,
		})
	}
	return rows, nil
}

func (r *PredictionRepository) ListMatchUnderdogBonuses(ctx context.Context, poolID string) ([]domain.MatchUnderdogBonus, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	normalizedPoolID := strings.TrimSpace(poolID)
	bonuses := make([]domain.MatchUnderdogBonus, 0)
	for key, bonus := range r.bonuses {
		if strings.HasPrefix(key, matchResultKeyPrefix(normalizedPoolID)) {
			bonuses = append(bonuses, cloneMatchUnderdogBonus(bonus))
		}
	}
	sort.Slice(bonuses, func(i int, j int) bool {
		return bonuses[i].MatchID < bonuses[j].MatchID
	})

	return bonuses, nil
}

func (r *PredictionRepository) UpsertMatchUnderdogBonus(ctx context.Context, bonus domain.MatchUnderdogBonus) (domain.MatchUnderdogBonus, error) {
	if err := ctx.Err(); err != nil {
		return domain.MatchUnderdogBonus{}, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	bonus.PoolID = strings.TrimSpace(bonus.PoolID)
	bonus.MatchID = strings.TrimSpace(bonus.MatchID)
	if bonus.PoolID == "" || bonus.MatchID == "" || (bonus.Enabled && bonus.Outcome == "") {
		return domain.MatchUnderdogBonus{}, domain.ErrInvalidInput
	}
	key := matchResultKey(bonus.PoolID, bonus.MatchID)
	existing, exists := r.bonuses[key]
	if exists {
		bonus.ID = existing.ID
		bonus.CreatedAt = existing.CreatedAt
		bonus.LockedAt = existing.LockedAt
	} else {
		id, err := newID()
		if err != nil {
			return domain.MatchUnderdogBonus{}, err
		}
		bonus.ID = id
	}
	bonus.Source = strings.TrimSpace(bonus.Source)
	if bonus.Source == "" {
		bonus.Source = "manual"
	}
	r.bonuses[key] = cloneMatchUnderdogBonus(bonus)

	return cloneMatchUnderdogBonus(bonus), nil
}

func (r *PredictionRepository) ListGlobalPredictionTemplates(ctx context.Context, poolID string) ([]domain.GlobalPredictionTemplate, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	normalizedPoolID := strings.TrimSpace(poolID)
	if normalizedPoolID == "" {
		return nil, domain.ErrInvalidInput
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	templates := make([]domain.GlobalPredictionTemplate, 0, len(r.globalTemplates))
	for _, template := range r.globalTemplates {
		if template.PoolID == normalizedPoolID {
			templates = append(templates, template)
		}
	}
	sortGlobalPredictionTemplates(templates)

	return templates, nil
}

func (r *PredictionRepository) UpsertGlobalPredictionTemplate(ctx context.Context, template domain.GlobalPredictionTemplate) (domain.GlobalPredictionTemplate, error) {
	if err := ctx.Err(); err != nil {
		return domain.GlobalPredictionTemplate{}, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	template.PoolID = strings.TrimSpace(template.PoolID)
	template.Code = strings.TrimSpace(template.Code)
	template.Label = strings.TrimSpace(template.Label)
	template.Sport = strings.TrimSpace(template.Sport)
	template.Category = strings.TrimSpace(template.Category)
	template.ResolutionMode = strings.TrimSpace(template.ResolutionMode)
	if template.PoolID == "" || template.Code == "" || template.Label == "" || template.ValueType == "" || template.Sport == "" || template.Category == "" || template.ResolutionMode == "" {
		return domain.GlobalPredictionTemplate{}, domain.ErrInvalidInput
	}
	key := globalPredictionTemplateKey(template.PoolID, template.Code)
	if existing, exists := r.globalTemplates[key]; exists {
		template.ID = existing.ID
		template.CreatedAt = existing.CreatedAt
	} else {
		id, err := newID()
		if err != nil {
			return domain.GlobalPredictionTemplate{}, err
		}
		template.ID = id
	}
	r.globalTemplates[key] = template

	return template, nil
}

func (r *PredictionRepository) ListGlobalPredictionDefinitions(ctx context.Context, poolID string) ([]domain.GlobalPredictionDefinition, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	normalizedPoolID := strings.TrimSpace(poolID)
	definitions := make([]domain.GlobalPredictionDefinition, 0)
	for key, definition := range r.globalDefinitions {
		if strings.HasPrefix(key, matchResultKeyPrefix(normalizedPoolID)) {
			definitions = append(definitions, cloneGlobalPredictionDefinition(definition))
		}
	}
	sort.Slice(definitions, func(i int, j int) bool {
		if definitions[i].SortOrder != definitions[j].SortOrder {
			return definitions[i].SortOrder < definitions[j].SortOrder
		}
		return definitions[i].Code < definitions[j].Code
	})

	return definitions, nil
}

func (r *PredictionRepository) ReplaceGlobalPredictionDefinitions(ctx context.Context, poolID string, definitions []domain.GlobalPredictionDefinition) ([]domain.GlobalPredictionDefinition, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	normalizedPoolID := strings.TrimSpace(poolID)
	if normalizedPoolID == "" || len(definitions) == 0 {
		return nil, domain.ErrInvalidInput
	}
	incoming := make(map[string]struct{}, len(definitions))
	for _, definition := range definitions {
		definition.PoolID = normalizedPoolID
		definition.Code = strings.TrimSpace(definition.Code)
		definition.Label = strings.TrimSpace(definition.Label)
		key := globalDefinitionKey(definition.PoolID, definition.Code)
		incoming[key] = struct{}{}
		if existing, exists := r.globalDefinitions[key]; exists {
			definition.ID = existing.ID
			definition.CreatedAt = existing.CreatedAt
		} else {
			id, err := newID()
			if err != nil {
				return nil, err
			}
			definition.ID = id
		}
		r.globalDefinitions[key] = cloneGlobalPredictionDefinition(definition)
	}
	for key, definition := range r.globalDefinitions {
		if !strings.HasPrefix(key, matchResultKeyPrefix(normalizedPoolID)) {
			continue
		}
		if _, exists := incoming[key]; exists {
			continue
		}
		definition.Enabled = false
		r.globalDefinitions[key] = cloneGlobalPredictionDefinition(definition)
	}

	return r.listGlobalPredictionDefinitionsLocked(normalizedPoolID), nil
}

func (r *PredictionRepository) UpsertGlobalPrediction(ctx context.Context, prediction domain.GlobalPrediction) (domain.GlobalPrediction, error) {
	if err := ctx.Err(); err != nil {
		return domain.GlobalPrediction{}, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	prediction.PoolID = strings.TrimSpace(prediction.PoolID)
	prediction.UserID = strings.TrimSpace(prediction.UserID)
	prediction.DefinitionID = strings.TrimSpace(prediction.DefinitionID)
	prediction.Code = strings.TrimSpace(prediction.Code)
	if prediction.PoolID == "" || prediction.UserID == "" || prediction.DefinitionID == "" || prediction.Code == "" {
		return domain.GlobalPrediction{}, domain.ErrInvalidInput
	}
	key := globalPredictionKey(prediction.PoolID, prediction.UserID, prediction.DefinitionID)
	if existing, exists := r.globalPredictions[key]; exists {
		prediction.ID = existing.ID
		prediction.CreatedAt = existing.CreatedAt
	} else {
		id, err := newID()
		if err != nil {
			return domain.GlobalPrediction{}, err
		}
		prediction.ID = id
	}
	r.globalPredictions[key] = cloneGlobalPrediction(prediction)

	return cloneGlobalPrediction(prediction), nil
}

func (r *PredictionRepository) ListGlobalPredictionsByPoolUser(ctx context.Context, poolID string, userID string) ([]domain.GlobalPrediction, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedUserID := strings.TrimSpace(userID)
	predictions := make([]domain.GlobalPrediction, 0)
	for _, prediction := range r.globalPredictions {
		if prediction.PoolID == normalizedPoolID && prediction.UserID == normalizedUserID {
			predictions = append(predictions, cloneGlobalPrediction(prediction))
		}
	}
	sortGlobalPredictions(predictions)

	return predictions, nil
}

func (r *PredictionRepository) ListGlobalPredictionsByPoolDefinition(ctx context.Context, poolID string, definitionID string) ([]domain.GlobalPrediction, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedDefinitionID := strings.TrimSpace(definitionID)
	predictions := make([]domain.GlobalPrediction, 0)
	for _, prediction := range r.globalPredictions {
		if prediction.PoolID == normalizedPoolID && prediction.DefinitionID == normalizedDefinitionID {
			predictions = append(predictions, cloneGlobalPrediction(prediction))
		}
	}
	sortGlobalPredictions(predictions)

	return predictions, nil
}

func (r *PredictionRepository) ListGlobalPredictionResults(ctx context.Context, poolID string) ([]domain.GlobalPredictionResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	normalizedPoolID := strings.TrimSpace(poolID)
	results := make([]domain.GlobalPredictionResult, 0)
	for key, result := range r.globalResults {
		if strings.HasPrefix(key, matchResultKeyPrefix(normalizedPoolID)) {
			results = append(results, cloneGlobalPredictionResult(result))
		}
	}
	sort.Slice(results, func(i int, j int) bool {
		if results[i].Code != results[j].Code {
			return results[i].Code < results[j].Code
		}
		return results[i].ID < results[j].ID
	})

	return results, nil
}

func (r *PredictionRepository) ListGlobalPredictionAliases(ctx context.Context, poolID string, definitionID string) ([]domain.GlobalPredictionAlias, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedDefinitionID := strings.TrimSpace(definitionID)
	aliases := make([]domain.GlobalPredictionAlias, 0)
	for _, alias := range r.globalAliases {
		if alias.PoolID == normalizedPoolID && alias.DefinitionID == normalizedDefinitionID {
			aliases = append(aliases, cloneGlobalPredictionAlias(alias))
		}
	}
	sortGlobalPredictionAliases(aliases)

	return aliases, nil
}

func (r *PredictionRepository) SaveGlobalPredictionResultWithPointEvents(ctx context.Context, poolID string, result domain.GlobalPredictionResult, _ string, events []domain.PointEvent) (domain.GlobalPredictionResult, error) {
	if err := ctx.Err(); err != nil {
		return domain.GlobalPredictionResult{}, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	normalizedPoolID := strings.TrimSpace(poolID)
	result.PoolID = normalizedPoolID
	result.DefinitionID = strings.TrimSpace(result.DefinitionID)
	result.Code = strings.TrimSpace(result.Code)
	if result.PoolID == "" || result.DefinitionID == "" || result.Code == "" {
		return domain.GlobalPredictionResult{}, domain.ErrInvalidInput
	}
	key := globalDefinitionResultKey(result.PoolID, result.DefinitionID)
	if existing, exists := r.globalResults[key]; exists {
		result.ID = existing.ID
		result.CreatedAt = existing.CreatedAt
	} else {
		id, err := newID()
		if err != nil {
			return domain.GlobalPredictionResult{}, err
		}
		result.ID = id
	}
	r.globalResults[key] = cloneGlobalPredictionResult(result)

	globalPredictionIDs := make(map[string]struct{})
	for _, prediction := range r.globalPredictions {
		if prediction.PoolID == normalizedPoolID && prediction.DefinitionID == result.DefinitionID {
			globalPredictionIDs[prediction.ID] = struct{}{}
		}
	}
	filteredEvents := r.pointEvents[:0]
	for _, event := range r.pointEvents {
		_, shouldReplaceGlobalEvent := globalPredictionIDs[event.GlobalPredictionID]
		if event.PoolID == normalizedPoolID && shouldReplaceGlobalEvent {
			continue
		}
		filteredEvents = append(filteredEvents, event)
	}
	r.pointEvents = append(filteredEvents, slices.Clone(events)...)

	return cloneGlobalPredictionResult(result), nil
}

func (r *PredictionRepository) ReplaceGlobalPredictionAliasesWithPointEvents(ctx context.Context, poolID string, definitionID string, targetKey string, aliases []domain.GlobalPredictionAlias, _ string, events []domain.PointEvent) ([]domain.GlobalPredictionAlias, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedDefinitionID := strings.TrimSpace(definitionID)
	normalizedTargetKey := strings.TrimSpace(targetKey)
	if normalizedPoolID == "" || normalizedDefinitionID == "" || normalizedTargetKey == "" {
		return nil, domain.ErrInvalidInput
	}
	for key, alias := range r.globalAliases {
		if alias.PoolID == normalizedPoolID &&
			alias.DefinitionID == normalizedDefinitionID &&
			alias.TargetKey == normalizedTargetKey {
			delete(r.globalAliases, key)
		}
	}
	savedAliases := make([]domain.GlobalPredictionAlias, 0, len(aliases))
	for _, alias := range aliases {
		alias.PoolID = normalizedPoolID
		alias.DefinitionID = normalizedDefinitionID
		alias.TargetKey = normalizedTargetKey
		key := globalPredictionAliasKey(alias.PoolID, alias.DefinitionID, alias.TargetKey, alias.AliasKey)
		if existing, exists := r.globalAliases[key]; exists {
			alias.ID = existing.ID
			alias.CreatedAt = existing.CreatedAt
			if alias.CreatedBy == "" {
				alias.CreatedBy = existing.CreatedBy
			}
		} else {
			id, err := newID()
			if err != nil {
				return nil, err
			}
			alias.ID = id
		}
		r.globalAliases[key] = cloneGlobalPredictionAlias(alias)
		savedAliases = append(savedAliases, cloneGlobalPredictionAlias(alias))
	}

	globalPredictionIDs := make(map[string]struct{})
	for _, prediction := range r.globalPredictions {
		if prediction.PoolID == normalizedPoolID && prediction.DefinitionID == normalizedDefinitionID {
			globalPredictionIDs[prediction.ID] = struct{}{}
		}
	}
	filteredEvents := r.pointEvents[:0]
	for _, event := range r.pointEvents {
		_, shouldReplaceGlobalEvent := globalPredictionIDs[event.GlobalPredictionID]
		if event.PoolID == normalizedPoolID && shouldReplaceGlobalEvent {
			continue
		}
		filteredEvents = append(filteredEvents, event)
	}
	r.pointEvents = append(filteredEvents, slices.Clone(events)...)
	sortGlobalPredictionAliases(savedAliases)

	return savedAliases, nil
}

func (r *PredictionRepository) EnsurePredictionSnapshot(ctx context.Context, poolID string, matchID string, _ time.Time, generatedAt time.Time, checksum string, entries []domain.PredictionSnapshotEntry) (domain.PredictionSnapshot, error) {
	if err := ctx.Err(); err != nil {
		return domain.PredictionSnapshot{}, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedMatchID := strings.TrimSpace(matchID)
	if normalizedPoolID == "" || normalizedMatchID == "" {
		return domain.PredictionSnapshot{}, domain.ErrInvalidInput
	}
	key := matchResultKey(normalizedPoolID, normalizedMatchID)
	if snapshot, exists := r.snapshots[key]; exists {
		return clonePredictionSnapshot(snapshot), nil
	}

	snapshotID, err := newID()
	if err != nil {
		return domain.PredictionSnapshot{}, err
	}
	snapshot := domain.PredictionSnapshot{
		ID:          snapshotID,
		PoolID:      normalizedPoolID,
		MatchID:     normalizedMatchID,
		GeneratedAt: generatedAt,
		RowCount:    len(entries),
		Checksum:    strings.TrimSpace(checksum),
		Entries:     make([]domain.PredictionSnapshotEntry, 0, len(entries)),
	}
	for _, entry := range entries {
		entryID, err := newID()
		if err != nil {
			return domain.PredictionSnapshot{}, err
		}
		entry.ID = entryID
		entry.SnapshotID = snapshot.ID
		entry.UserID = strings.TrimSpace(entry.UserID)
		entry.ParticipantName = strings.TrimSpace(entry.ParticipantName)
		snapshot.Entries = append(snapshot.Entries, clonePredictionSnapshotEntry(entry))
	}

	r.snapshots[key] = clonePredictionSnapshot(snapshot)
	return clonePredictionSnapshot(snapshot), nil
}

func (r *PredictionRepository) Upsert(ctx context.Context, prediction domain.Prediction) (domain.Prediction, error) {
	if err := ctx.Err(); err != nil {
		return domain.Prediction{}, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	prediction.PoolID = strings.TrimSpace(prediction.PoolID)
	prediction.UserID = strings.TrimSpace(prediction.UserID)
	prediction.MatchID = strings.TrimSpace(prediction.MatchID)
	prediction.HasScore = prediction.HasScore || prediction.Outcome == ""
	if prediction.Outcome == "" && prediction.HasScore {
		prediction.Outcome = outcomeFromScore(prediction.HomeScore, prediction.AwayScore)
	}
	key := predictionKey(prediction.PoolID, prediction.UserID, prediction.MatchID)
	existing, exists := r.predictions[key]
	if exists {
		prediction.ID = existing.ID
		prediction.CreatedAt = existing.CreatedAt
	} else {
		id, err := newID()
		if err != nil {
			return domain.Prediction{}, err
		}
		prediction.ID = id
	}
	r.predictions[key] = prediction

	return prediction, nil
}

func (r *PredictionRepository) ListByPoolUser(ctx context.Context, poolID string, userID string) ([]domain.Prediction, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	predictions := make([]domain.Prediction, 0)
	prefix := predictionKeyPrefix(poolID, userID)
	for key, prediction := range r.predictions {
		if strings.HasPrefix(key, prefix) {
			predictions = append(predictions, prediction)
		}
	}
	sort.Slice(predictions, func(i int, j int) bool {
		return predictions[i].MatchID < predictions[j].MatchID
	})

	return slices.Clone(predictions), nil
}

func (r *PredictionRepository) ListByPoolMatch(ctx context.Context, poolID string, matchID string) ([]domain.Prediction, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	predictions := make([]domain.Prediction, 0)
	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedMatchID := strings.TrimSpace(matchID)
	for _, prediction := range r.predictions {
		if prediction.PoolID == normalizedPoolID && prediction.MatchID == normalizedMatchID {
			predictions = append(predictions, prediction)
		}
	}
	sort.Slice(predictions, func(i int, j int) bool {
		return predictions[i].UserID < predictions[j].UserID
	})

	return slices.Clone(predictions), nil
}

func (r *PredictionRepository) ListPointTotalsByPoolUser(ctx context.Context, poolID string, userID string) ([]domain.PredictionPointTotal, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedUserID := strings.TrimSpace(userID)
	totalsByPrediction := make(map[string]domain.PredictionPointTotal)
	for _, event := range r.pointEvents {
		if event.PoolID != normalizedPoolID || event.UserID != normalizedUserID || event.PredictionID == "" {
			continue
		}
		total := totalsByPrediction[event.PredictionID]
		total.PredictionID = event.PredictionID
		total.Points += event.Points
		total.EventCount++
		totalsByPrediction[event.PredictionID] = total
	}

	totals := make([]domain.PredictionPointTotal, 0, len(totalsByPrediction))
	for _, total := range totalsByPrediction {
		totals = append(totals, total)
	}
	sort.Slice(totals, func(i int, j int) bool {
		return totals[i].PredictionID < totals[j].PredictionID
	})

	return totals, nil
}

func (r *PredictionRepository) ListPointTotalsByPool(ctx context.Context, poolID string) ([]domain.UserPointTotal, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	normalizedPoolID := strings.TrimSpace(poolID)
	totalsByUser := make(map[string]domain.UserPointTotal)
	for _, event := range r.pointEvents {
		if event.PoolID != normalizedPoolID {
			continue
		}
		total := totalsByUser[event.UserID]
		total.UserID = event.UserID
		total.Points += event.Points
		total.EventCount++
		if total.RuleCounts == nil {
			total.RuleCounts = make(map[string]int)
		}
		total.RuleCounts[event.RuleCode]++
		totalsByUser[event.UserID] = total
	}

	totals := make([]domain.UserPointTotal, 0, len(totalsByUser))
	for _, total := range totalsByUser {
		totals = append(totals, total)
	}
	sort.Slice(totals, func(i int, j int) bool {
		if totals[i].Points != totals[j].Points {
			return totals[i].Points > totals[j].Points
		}
		return totals[i].UserID < totals[j].UserID
	})

	return totals, nil
}

func (r *PredictionRepository) ListPointEventDetailsByPoolUser(ctx context.Context, poolID string, userID string) ([]domain.PointEventDetail, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedUserID := strings.TrimSpace(userID)
	details := make([]domain.PointEventDetail, 0)
	for _, event := range r.pointEvents {
		if event.PoolID != normalizedPoolID || event.UserID != normalizedUserID {
			continue
		}
		detail := domain.PointEventDetail{
			PoolID:               event.PoolID,
			UserID:               event.UserID,
			PredictionID:         event.PredictionID,
			StandingPredictionID: event.StandingPredictionID,
			GlobalPredictionID:   event.GlobalPredictionID,
			RuleCode:             event.RuleCode,
			Points:               event.Points,
			Explanation:          event.Explanation,
			CreatedAt:            event.CreatedAt,
		}
		if prediction, exists := r.predictionByIDForPoolUser(event.PredictionID, event.PoolID, event.UserID); exists {
			detail.MatchID = prediction.MatchID
			if match, exists := r.matchByID(prediction.MatchID); exists {
				detail.MatchNumber = match.MatchNumber
			}
		}
		details = append(details, detail)
	}
	sort.Slice(details, func(i int, j int) bool {
		leftHasMatch := details[i].MatchNumber > 0
		rightHasMatch := details[j].MatchNumber > 0
		if leftHasMatch != rightHasMatch {
			return leftHasMatch
		}
		if leftHasMatch && details[i].MatchNumber != details[j].MatchNumber {
			return details[i].MatchNumber < details[j].MatchNumber
		}
		if !details[i].CreatedAt.Equal(details[j].CreatedAt) {
			return details[i].CreatedAt.Before(details[j].CreatedAt)
		}
		return details[i].RuleCode < details[j].RuleCode
	})

	return details, nil
}

func (r *PredictionRepository) SaveMatchResultWithPointEvents(ctx context.Context, poolID string, result domain.MatchResult, recordedBy string, events []domain.PointEvent, standingGroupID string, underdogBonus *domain.MatchUnderdogBonus) (domain.MatchResult, error) {
	if err := ctx.Err(); err != nil {
		return domain.MatchResult{}, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedMatchID := strings.TrimSpace(result.MatchID)
	if normalizedPoolID == "" || normalizedMatchID == "" {
		return domain.MatchResult{}, domain.ErrInvalidInput
	}
	auditID, err := newID()
	if err != nil {
		return domain.MatchResult{}, err
	}
	previousResult, hadPreviousResult := r.results[matchResultKey(normalizedPoolID, normalizedMatchID)]
	result.PoolID = normalizedPoolID
	result.MatchID = normalizedMatchID
	r.results[matchResultKey(normalizedPoolID, normalizedMatchID)] = result
	auditLog := domain.MatchResultAuditLog{
		ID:          auditID,
		PoolID:      normalizedPoolID,
		MatchID:     normalizedMatchID,
		ActorUserID: strings.TrimSpace(recordedBy),
		Action:      domain.MatchResultAuditActionCreated,
		Current:     matchResultSnapshot(result),
		CreatedAt:   result.RecordedAt,
	}
	if hadPreviousResult {
		previousSnapshot := matchResultSnapshot(previousResult)
		auditLog.Previous = &previousSnapshot
		auditLog.Action = domain.MatchResultAuditActionUpdated
	}
	r.auditLogs = append(r.auditLogs, auditLog)

	predictionIDs := make(map[string]struct{})
	for _, prediction := range r.predictions {
		if prediction.PoolID == normalizedPoolID && prediction.MatchID == normalizedMatchID {
			predictionIDs[prediction.ID] = struct{}{}
		}
	}
	standingPredictionIDs := make(map[string]struct{})
	normalizedStandingGroupID := strings.TrimSpace(standingGroupID)
	if normalizedStandingGroupID != "" {
		for _, prediction := range r.standings {
			if prediction.PoolID == normalizedPoolID && prediction.GroupID == normalizedStandingGroupID {
				standingPredictionIDs[prediction.ID] = struct{}{}
			}
		}
	}

	filteredEvents := r.pointEvents[:0]
	for _, event := range r.pointEvents {
		_, shouldReplaceMatchEvent := predictionIDs[event.PredictionID]
		_, shouldReplaceStandingEvent := standingPredictionIDs[event.StandingPredictionID]
		shouldReplaceStandingEvent = shouldReplaceStandingEvent && event.RuleCode == domain.ScoringRuleGroupPositionExact
		if event.PoolID == normalizedPoolID && (shouldReplaceMatchEvent || shouldReplaceStandingEvent) {
			continue
		}
		filteredEvents = append(filteredEvents, event)
	}
	r.pointEvents = append(filteredEvents, slices.Clone(events)...)
	if underdogBonus != nil {
		key := matchResultKey(normalizedPoolID, normalizedMatchID)
		existing := r.bonuses[key]
		if existing.ID != "" {
			existing.LockedAt = underdogBonus.LockedAt
			existing.UpdatedAt = underdogBonus.UpdatedAt
			if existing.UpdatedAt.IsZero() {
				existing.UpdatedAt = result.RecordedAt
			}
			r.bonuses[key] = cloneMatchUnderdogBonus(existing)
		}
	}

	return result, nil
}

func (r *PredictionRepository) UpsertStanding(ctx context.Context, prediction domain.StandingPrediction) (domain.StandingPrediction, error) {
	if err := ctx.Err(); err != nil {
		return domain.StandingPrediction{}, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	prediction.PoolID = strings.TrimSpace(prediction.PoolID)
	prediction.UserID = strings.TrimSpace(prediction.UserID)
	prediction.GroupID = strings.TrimSpace(prediction.GroupID)
	key := standingPredictionKey(prediction.PoolID, prediction.UserID, prediction.GroupID)
	existing, exists := r.standings[key]
	if exists {
		prediction.ID = existing.ID
		prediction.CreatedAt = existing.CreatedAt
	} else {
		id, err := newID()
		if err != nil {
			return domain.StandingPrediction{}, err
		}
		prediction.ID = id
	}
	prediction.TeamIDs = slices.Clone(prediction.TeamIDs)
	r.standings[key] = prediction

	return cloneStandingPrediction(prediction), nil
}

func (r *PredictionRepository) predictionByIDForPoolUser(predictionID string, poolID string, userID string) (domain.Prediction, bool) {
	for _, prediction := range r.predictions {
		if prediction.ID == predictionID && prediction.PoolID == poolID && prediction.UserID == userID {
			return prediction, true
		}
	}

	return domain.Prediction{}, false
}

func (r *PredictionRepository) matchByID(matchID string) (domain.Match, bool) {
	for _, match := range r.matches {
		if match.ID == matchID {
			return match, true
		}
	}

	return domain.Match{}, false
}

func (r *PredictionRepository) ListStandingsByPoolUser(ctx context.Context, poolID string, userID string) ([]domain.StandingPrediction, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	standings := make([]domain.StandingPrediction, 0)
	prefix := standingPredictionKeyPrefix(poolID, userID)
	for key, prediction := range r.standings {
		if strings.HasPrefix(key, prefix) {
			standings = append(standings, cloneStandingPrediction(prediction))
		}
	}
	sort.Slice(standings, func(i int, j int) bool {
		return standings[i].GroupID < standings[j].GroupID
	})

	return standings, nil
}

func (r *PredictionRepository) ListStandingsByPoolGroup(ctx context.Context, poolID string, groupID string) ([]domain.StandingPrediction, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedGroupID := strings.TrimSpace(groupID)
	standings := make([]domain.StandingPrediction, 0)
	for _, prediction := range r.standings {
		if prediction.PoolID == normalizedPoolID && prediction.GroupID == normalizedGroupID {
			standings = append(standings, cloneStandingPrediction(prediction))
		}
	}
	sort.Slice(standings, func(i int, j int) bool {
		if standings[i].UserID != standings[j].UserID {
			return standings[i].UserID < standings[j].UserID
		}
		return standings[i].ID < standings[j].ID
	})

	return standings, nil
}

func matchKey(tournamentID string, matchID string) string {
	return strings.TrimSpace(tournamentID) + ":" + strings.TrimSpace(matchID)
}

func predictionKey(poolID string, userID string, matchID string) string {
	return predictionKeyPrefix(poolID, userID) + strings.TrimSpace(matchID)
}

func matchResultKey(poolID string, matchID string) string {
	return matchResultKeyPrefix(poolID) + strings.TrimSpace(matchID)
}

func officialStandingKey(poolID string, stageID string, groupID string) string {
	return strings.TrimSpace(poolID) + ":" + strings.TrimSpace(stageID) + ":" + strings.TrimSpace(groupID)
}

func officialStandingKeyParts(key string) (string, string, string) {
	parts := strings.SplitN(key, ":", 3)
	if len(parts) != 3 {
		return "", "", ""
	}
	return parts[0], parts[1], parts[2]
}

func sortOfficialStandings(standings []domain.OfficialStanding) {
	sort.SliceStable(standings, func(i int, j int) bool {
		if standings[i].StageID != standings[j].StageID {
			return standings[i].StageID < standings[j].StageID
		}
		if standings[i].GroupID != standings[j].GroupID {
			return standings[i].GroupID < standings[j].GroupID
		}
		return standings[i].Position < standings[j].Position
	})
}

func matchResultKeyPrefix(poolID string) string {
	return strings.TrimSpace(poolID) + ":"
}

func predictionKeyPrefix(poolID string, userID string) string {
	return strings.TrimSpace(poolID) + ":" + strings.TrimSpace(userID) + ":"
}

func standingPredictionKey(poolID string, userID string, groupID string) string {
	return standingPredictionKeyPrefix(poolID, userID) + strings.TrimSpace(groupID)
}

func standingPredictionKeyPrefix(poolID string, userID string) string {
	return predictionKeyPrefix(poolID, userID)
}

func globalDefinitionKey(poolID string, code string) string {
	return matchResultKeyPrefix(poolID) + strings.TrimSpace(code)
}

func globalPredictionTemplateKey(poolID string, code string) string {
	return strings.TrimSpace(poolID) + ":" + strings.TrimSpace(code)
}

func globalPredictionKey(poolID string, userID string, definitionID string) string {
	return predictionKeyPrefix(poolID, userID) + strings.TrimSpace(definitionID)
}

func globalDefinitionResultKey(poolID string, definitionID string) string {
	return matchResultKeyPrefix(poolID) + strings.TrimSpace(definitionID)
}

func globalPredictionAliasKey(poolID string, definitionID string, targetKey string, aliasKey string) string {
	return matchResultKeyPrefix(poolID) + strings.TrimSpace(definitionID) + ":" + strings.TrimSpace(targetKey) + ":" + strings.TrimSpace(aliasKey)
}

func (r *PredictionRepository) listGlobalPredictionDefinitionsLocked(poolID string) []domain.GlobalPredictionDefinition {
	definitions := make([]domain.GlobalPredictionDefinition, 0)
	for key, definition := range r.globalDefinitions {
		if strings.HasPrefix(key, matchResultKeyPrefix(poolID)) {
			definitions = append(definitions, cloneGlobalPredictionDefinition(definition))
		}
	}
	sort.Slice(definitions, func(i int, j int) bool {
		if definitions[i].SortOrder != definitions[j].SortOrder {
			return definitions[i].SortOrder < definitions[j].SortOrder
		}
		return definitions[i].Code < definitions[j].Code
	})

	return definitions
}

func sortGlobalPredictionTemplates(templates []domain.GlobalPredictionTemplate) {
	sort.Slice(templates, func(i int, j int) bool {
		if templates[i].SortOrder != templates[j].SortOrder {
			return templates[i].SortOrder < templates[j].SortOrder
		}
		return templates[i].Code < templates[j].Code
	})
}

func sortGlobalPredictions(predictions []domain.GlobalPrediction) {
	sort.Slice(predictions, func(i int, j int) bool {
		if predictions[i].Code != predictions[j].Code {
			return predictions[i].Code < predictions[j].Code
		}
		if predictions[i].UserID != predictions[j].UserID {
			return predictions[i].UserID < predictions[j].UserID
		}
		return predictions[i].ID < predictions[j].ID
	})
}

func cloneStandingPrediction(prediction domain.StandingPrediction) domain.StandingPrediction {
	prediction.TeamIDs = slices.Clone(prediction.TeamIDs)
	return prediction
}

func cloneMatchResultAuditLog(log domain.MatchResultAuditLog) domain.MatchResultAuditLog {
	if log.Previous != nil {
		previous := *log.Previous
		log.Previous = &previous
	}
	return log
}

func clonePredictionSnapshot(snapshot domain.PredictionSnapshot) domain.PredictionSnapshot {
	entries := snapshot.Entries
	snapshot.Entries = make([]domain.PredictionSnapshotEntry, 0, len(entries))
	for _, entry := range entries {
		snapshot.Entries = append(snapshot.Entries, clonePredictionSnapshotEntry(entry))
	}
	return snapshot
}

func clonePredictionSnapshotEntry(entry domain.PredictionSnapshotEntry) domain.PredictionSnapshotEntry {
	if entry.HomeScore != nil {
		homeScore := *entry.HomeScore
		entry.HomeScore = &homeScore
	}
	if entry.AwayScore != nil {
		awayScore := *entry.AwayScore
		entry.AwayScore = &awayScore
	}
	if entry.PredictedAt != nil {
		predictedAt := *entry.PredictedAt
		entry.PredictedAt = &predictedAt
	}
	if entry.UpdatedAt != nil {
		updatedAt := *entry.UpdatedAt
		entry.UpdatedAt = &updatedAt
	}
	return entry
}

func cloneMatchUnderdogBonus(bonus domain.MatchUnderdogBonus) domain.MatchUnderdogBonus {
	if bonus.HomeProbability != nil {
		value := *bonus.HomeProbability
		bonus.HomeProbability = &value
	}
	if bonus.DrawProbability != nil {
		value := *bonus.DrawProbability
		bonus.DrawProbability = &value
	}
	if bonus.AwayProbability != nil {
		value := *bonus.AwayProbability
		bonus.AwayProbability = &value
	}
	if bonus.LockedAt != nil {
		lockedAt := *bonus.LockedAt
		bonus.LockedAt = &lockedAt
	}
	return bonus
}

func cloneGlobalPredictionDefinition(definition domain.GlobalPredictionDefinition) domain.GlobalPredictionDefinition {
	if definition.ClosesAt != nil {
		closesAt := *definition.ClosesAt
		definition.ClosesAt = &closesAt
	}
	return definition
}

func cloneGlobalPrediction(prediction domain.GlobalPrediction) domain.GlobalPrediction {
	if prediction.ValueNumber != nil {
		value := *prediction.ValueNumber
		prediction.ValueNumber = &value
	}
	if prediction.RangeMin != nil {
		value := *prediction.RangeMin
		prediction.RangeMin = &value
	}
	if prediction.RangeMax != nil {
		value := *prediction.RangeMax
		prediction.RangeMax = &value
	}
	return prediction
}

func cloneGlobalPredictionResult(result domain.GlobalPredictionResult) domain.GlobalPredictionResult {
	if result.ValueNumber != nil {
		value := *result.ValueNumber
		result.ValueNumber = &value
	}
	if result.RangeMin != nil {
		value := *result.RangeMin
		result.RangeMin = &value
	}
	if result.RangeMax != nil {
		value := *result.RangeMax
		result.RangeMax = &value
	}
	return result
}

func cloneGlobalPredictionAlias(alias domain.GlobalPredictionAlias) domain.GlobalPredictionAlias {
	return alias
}

func sortGlobalPredictionAliases(aliases []domain.GlobalPredictionAlias) {
	sort.Slice(aliases, func(i int, j int) bool {
		if aliases[i].TargetKey != aliases[j].TargetKey {
			return aliases[i].TargetKey < aliases[j].TargetKey
		}
		if aliases[i].AliasKey != aliases[j].AliasKey {
			return aliases[i].AliasKey < aliases[j].AliasKey
		}
		return aliases[i].ID < aliases[j].ID
	})
}

func matchResultSnapshot(result domain.MatchResult) domain.MatchResultSnapshot {
	return domain.MatchResultSnapshot{
		HomeScore:    result.HomeScore,
		AwayScore:    result.AwayScore,
		ResultStatus: result.ResultStatus,
	}
}

func outcomeFromScore(homeScore int, awayScore int) domain.MatchOutcome {
	switch {
	case homeScore > awayScore:
		return domain.MatchOutcomeHome
	case awayScore > homeScore:
		return domain.MatchOutcomeAway
	default:
		return domain.MatchOutcomeDraw
	}
}
