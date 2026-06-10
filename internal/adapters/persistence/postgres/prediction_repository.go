package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"sort"
	"strings"
	"time"

	"pollavar-back/internal/core/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type PredictionQueryer interface {
	Queryer
	AuthQueryer
	Begin(ctx context.Context) (PredictionTransaction, error)
}

type PredictionTransaction interface {
	Queryer
	AuthQueryer
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
}

type PredictionRepository struct {
	db PredictionQueryer
}

func NewPredictionRepository(db PredictionQueryer) PredictionRepository {
	return PredictionRepository{db: db}
}

func (r PredictionRepository) GetMatch(ctx context.Context, tournamentID string, matchID string) (domain.Match, error) {
	match, err := scanPredictionMatch(r.db.QueryRow(ctx, predictionMatchByIDQuery, tournamentID, matchID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Match{}, domain.ErrMatchNotFound
		}

		return domain.Match{}, err
	}

	return match, nil
}

func (r PredictionRepository) ListMatches(ctx context.Context, tournamentID string) ([]domain.Match, error) {
	rows, err := r.db.Query(ctx, predictionMatchesByTournamentQuery, tournamentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	matches, err := scanPredictionMatches(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return matches, nil
}

func (r PredictionRepository) ListAdvancementRules(ctx context.Context, tournamentID string) ([]domain.AdvancementRule, error) {
	rows, err := r.db.Query(ctx, advancementRulesByTournamentQuery, strings.TrimSpace(tournamentID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	rules, err := scanAdvancementRules(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return rules, nil
}

func (r PredictionRepository) ListOfficialStandings(ctx context.Context, poolID string, stageID string, groupID string) ([]domain.OfficialStanding, error) {
	rows, err := r.db.Query(ctx, officialStandingsQuery, strings.TrimSpace(poolID), nullableString(strings.TrimSpace(stageID)), nullableString(strings.TrimSpace(groupID)))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	standings, err := scanOfficialStandings(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return standings, nil
}

func (r PredictionRepository) ReplaceOfficialStandings(ctx context.Context, poolID string, tournamentID string, stageID string, groupID string, standings []domain.OfficialStanding, actorUserID string, reason string) ([]domain.OfficialStanding, error) {
	if strings.TrimSpace(poolID) == "" || strings.TrimSpace(tournamentID) == "" || strings.TrimSpace(stageID) == "" || len(standings) == 0 {
		return nil, domain.ErrInvalidInput
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	previousRows, err := tx.Query(ctx, officialStandingsForUpdateQuery, poolID, stageID, nullableString(groupID))
	if err != nil {
		return nil, err
	}
	defer previousRows.Close()
	previous, err := scanOfficialStandings(previousRows)
	if err != nil {
		return nil, err
	}

	if _, err := tx.Exec(ctx, deleteOfficialStandingsQuery, poolID, stageID, nullableString(groupID)); err != nil {
		return nil, err
	}
	for _, standing := range standings {
		if _, err := tx.Exec(ctx, insertOfficialStandingQuery,
			poolID,
			tournamentID,
			stageID,
			nullableString(groupID),
			standing.Team.ID,
			standing.Position,
			reason,
			nullableString(actorUserID),
		); err != nil {
			return nil, mapPredictionWriteError(err)
		}
	}
	current, err := r.scanOfficialStandingsInTx(ctx, tx, poolID, stageID, groupID)
	if err != nil {
		return nil, err
	}
	previousPayload, err := json.Marshal(previous)
	if err != nil {
		return nil, err
	}
	currentPayload, err := json.Marshal(current)
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, insertOfficialStandingAuditQuery, nullableString(actorUserID), poolID, stageID, nullableString(groupID), tournamentID, reason, string(previousPayload), string(currentPayload)); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return current, nil
}

func (r PredictionRepository) scanOfficialStandingsInTx(ctx context.Context, tx PredictionTransaction, poolID string, stageID string, groupID string) ([]domain.OfficialStanding, error) {
	rows, err := tx.Query(ctx, officialStandingsQuery, strings.TrimSpace(poolID), nullableString(strings.TrimSpace(stageID)), nullableString(strings.TrimSpace(groupID)))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanOfficialStandings(rows)
}

func (r PredictionRepository) ListOfficialStandingAuditLogs(ctx context.Context, poolID string, stageID string, groupID string) ([]domain.OfficialStandingAuditLog, error) {
	rows, err := r.db.Query(ctx, officialStandingAuditLogsQuery, strings.TrimSpace(poolID), strings.TrimSpace(stageID), strings.TrimSpace(groupID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	logs := make([]domain.OfficialStandingAuditLog, 0)
	for rows.Next() {
		var log domain.OfficialStandingAuditLog
		var previousPayload []byte
		var currentPayload []byte
		if err := rows.Scan(&log.ID, &log.ActorUserID, &log.Action, &log.PoolID, &log.TournamentID, &log.StageID, &log.GroupID, &log.Reason, &previousPayload, &currentPayload, &log.CreatedAt); err != nil {
			return nil, err
		}
		if len(previousPayload) > 0 {
			if err := json.Unmarshal(previousPayload, &log.Previous); err != nil {
				return nil, err
			}
		}
		if len(currentPayload) > 0 {
			if err := json.Unmarshal(currentPayload, &log.Current); err != nil {
				return nil, err
			}
		}
		logs = append(logs, log)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return logs, nil
}

func scanOfficialStandings(rows Rows) ([]domain.OfficialStanding, error) {
	standings := make([]domain.OfficialStanding, 0)
	for rows.Next() {
		var standing domain.OfficialStanding
		var groupID sql.NullString
		var teamName sql.NullString
		var teamShortName sql.NullString
		var teamCountryCode sql.NullString
		var teamLogoURL sql.NullString
		var teamPrimaryColor sql.NullString
		var teamSecondaryColor sql.NullString
		var teamKind sql.NullString
		var updatedBy sql.NullString
		if err := rows.Scan(
			&standing.PoolID,
			&standing.TournamentID,
			&standing.StageID,
			&groupID,
			&standing.Team.ID,
			&teamName,
			&teamShortName,
			&teamCountryCode,
			&teamLogoURL,
			&teamPrimaryColor,
			&teamSecondaryColor,
			&teamKind,
			&standing.Position,
			&standing.Reason,
			&updatedBy,
			&standing.UpdatedAt,
		); err != nil {
			return nil, err
		}
		standing.GroupID = stringValue(groupID)
		standing.Team.Name = stringValue(teamName)
		standing.Team.ShortName = stringValue(teamShortName)
		standing.Team.CountryCode = stringValue(teamCountryCode)
		standing.Team.LogoURL = stringValue(teamLogoURL)
		standing.Team.PrimaryColor = stringValue(teamPrimaryColor)
		standing.Team.SecondaryColor = stringValue(teamSecondaryColor)
		standing.Team.Kind = stringValue(teamKind)
		standing.UpdatedBy = stringValue(updatedBy)
		standings = append(standings, standing)
	}
	return standings, nil
}

func (r PredictionRepository) ListMatchResults(ctx context.Context, poolID string) ([]domain.MatchResult, error) {
	rows, err := r.db.Query(ctx, matchResultsByPoolQuery, poolID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results, err := scanMatchResults(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return results, nil
}

func (r PredictionRepository) HasPoolPredictionActivity(ctx context.Context, poolID string) (bool, error) {
	var hasActivity bool
	err := r.db.QueryRow(ctx, poolPredictionActivityQuery, strings.TrimSpace(poolID)).Scan(&hasActivity)
	if err != nil {
		return false, err
	}

	return hasActivity, nil
}

func (r PredictionRepository) ListMatchResultAuditLogs(ctx context.Context, poolID string, matchID string) ([]domain.MatchResultAuditLog, error) {
	rows, err := r.db.Query(ctx, matchResultAuditLogsByMatchQuery, poolID, matchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	logs, err := scanMatchResultAuditLogs(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return logs, nil
}

func (r PredictionRepository) ListAuditLogs(ctx context.Context, poolID string, filter domain.AuditLogFilter) ([]domain.AuditLog, error) {
	limit := filter.Limit
	if limit <= 0 || limit > 500 {
		limit = 100
	}

	rows, err := r.db.Query(ctx, poolAuditLogsQuery,
		strings.TrimSpace(poolID),
		nullableString(filter.EntityType),
		nullableString(filter.Action),
		nullableString(filter.ActorID),
		filter.From,
		filter.To,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	logs := make([]domain.AuditLog, 0)
	for rows.Next() {
		var log domain.AuditLog
		var actorID sql.NullString
		var actorName sql.NullString
		var entityID sql.NullString
		var metadata []byte
		if err := rows.Scan(&log.ID, &actorID, &actorName, &log.EntityType, &entityID, &log.Action, &metadata, &log.CreatedAt); err != nil {
			return nil, err
		}
		log.ActorUserID = actorID.String
		log.ActorName = actorName.String
		log.EntityID = entityID.String
		log.Metadata = string(metadata)
		logs = append(logs, log)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return logs, nil
}

func (r PredictionRepository) InsertPoolAuditLog(ctx context.Context, poolID string, actorUserID string, action string, metadata string) (domain.AuditLog, error) {
	return scanPoolAuditLog(r.db.QueryRow(ctx, insertPoolAuditLogQuery, strings.TrimSpace(actorUserID), strings.TrimSpace(poolID), strings.TrimSpace(action), metadata))
}

func (r PredictionRepository) ListPredictionReportRows(ctx context.Context, poolID string) ([]domain.PredictionReportRow, error) {
	rows, err := r.db.Query(ctx, predictionReportRowsQuery, strings.TrimSpace(poolID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	reports := make([]domain.PredictionReportRow, 0)
	for rows.Next() {
		report, err := scanPredictionReportRow(rows)
		if err != nil {
			return nil, err
		}
		reports = append(reports, report)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return reports, nil
}

func (r PredictionRepository) ListMatchUnderdogBonuses(ctx context.Context, poolID string) ([]domain.MatchUnderdogBonus, error) {
	rows, err := r.db.Query(ctx, matchUnderdogBonusesByPoolQuery, strings.TrimSpace(poolID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	bonuses, err := scanMatchUnderdogBonuses(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return bonuses, nil
}

func (r PredictionRepository) UpsertMatchUnderdogBonus(ctx context.Context, bonus domain.MatchUnderdogBonus) (domain.MatchUnderdogBonus, error) {
	savedBonus, err := scanMatchUnderdogBonus(r.db.QueryRow(ctx, upsertMatchUnderdogBonusQuery,
		strings.TrimSpace(bonus.PoolID),
		strings.TrimSpace(bonus.MatchID),
		bonus.Enabled,
		nullableString(string(bonus.Outcome)),
		defaultString(strings.TrimSpace(bonus.Source), "manual"),
		nullableFloatPointer(bonus.HomeProbability),
		nullableFloatPointer(bonus.DrawProbability),
		nullableFloatPointer(bonus.AwayProbability),
		nullableTimePointer(bonus.LockedAt),
		bonus.CreatedAt,
		bonus.UpdatedAt,
	))
	if err != nil {
		return domain.MatchUnderdogBonus{}, mapPredictionWriteError(err)
	}

	return savedBonus, nil
}

func (r PredictionRepository) ListGlobalPredictionTemplates(ctx context.Context, poolID string) ([]domain.GlobalPredictionTemplate, error) {
	rows, err := r.db.Query(ctx, globalPredictionTemplatesQuery, strings.TrimSpace(poolID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	templates, err := scanGlobalPredictionTemplates(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return templates, nil
}

func (r PredictionRepository) UpsertGlobalPredictionTemplate(ctx context.Context, template domain.GlobalPredictionTemplate) (domain.GlobalPredictionTemplate, error) {
	savedTemplate, err := scanGlobalPredictionTemplate(r.db.QueryRow(ctx, upsertGlobalPredictionTemplateQuery,
		strings.TrimSpace(template.PoolID),
		strings.TrimSpace(template.Code),
		strings.TrimSpace(template.Label),
		string(template.ValueType),
		strings.TrimSpace(template.Sport),
		strings.TrimSpace(template.Category),
		strings.TrimSpace(template.ResolutionMode),
		template.Enabled,
		template.PointsEnabled,
		template.PrizeEnabled,
		template.Points,
		template.SortOrder,
		template.DefaultEnabled,
		template.CreatedAt,
		template.UpdatedAt,
	))
	if err != nil {
		return domain.GlobalPredictionTemplate{}, mapPredictionWriteError(err)
	}

	return savedTemplate, nil
}

func (r PredictionRepository) ListGlobalPredictionDefinitions(ctx context.Context, poolID string) ([]domain.GlobalPredictionDefinition, error) {
	rows, err := r.db.Query(ctx, globalPredictionDefinitionsByPoolQuery, strings.TrimSpace(poolID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	definitions, err := scanGlobalPredictionDefinitions(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return definitions, nil
}

func (r PredictionRepository) ReplaceGlobalPredictionDefinitions(ctx context.Context, poolID string, definitions []domain.GlobalPredictionDefinition) ([]domain.GlobalPredictionDefinition, error) {
	codes, labels, valueTypes, enabledFlags, pointsEnabledFlags, prizeEnabledFlags, prizeTypes, prizeFixedAmounts, prizePercentages, prizeSharePolicies, points, sortOrders, closesAtValues, createdAtValues, updatedAtValues := splitGlobalPredictionDefinitions(definitions)
	rows, err := r.db.Query(ctx, replaceGlobalPredictionDefinitionsQuery,
		strings.TrimSpace(poolID),
		codes,
		labels,
		valueTypes,
		enabledFlags,
		pointsEnabledFlags,
		prizeEnabledFlags,
		prizeTypes,
		prizeFixedAmounts,
		prizePercentages,
		prizeSharePolicies,
		points,
		sortOrders,
		closesAtValues,
		createdAtValues,
		updatedAtValues,
	)
	if err != nil {
		return nil, mapPredictionWriteError(err)
	}
	defer rows.Close()

	savedDefinitions, err := scanGlobalPredictionDefinitions(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return savedDefinitions, nil
}

func (r PredictionRepository) UpsertGlobalPrediction(ctx context.Context, prediction domain.GlobalPrediction) (domain.GlobalPrediction, error) {
	savedPrediction, err := scanGlobalPrediction(r.db.QueryRow(ctx, upsertGlobalPredictionQuery,
		strings.TrimSpace(prediction.PoolID),
		strings.TrimSpace(prediction.UserID),
		strings.TrimSpace(prediction.DefinitionID),
		strings.TrimSpace(prediction.Code),
		string(prediction.ValueType),
		nullableString(prediction.ValueText),
		nullableIntPointer(prediction.ValueNumber),
		nullableIntPointer(prediction.RangeMin),
		nullableIntPointer(prediction.RangeMax),
		prediction.CreatedAt,
		prediction.UpdatedAt,
	))
	if err != nil {
		return domain.GlobalPrediction{}, mapPredictionWriteError(err)
	}

	return savedPrediction, nil
}

func (r PredictionRepository) ListGlobalPredictionsByPoolUser(ctx context.Context, poolID string, userID string) ([]domain.GlobalPrediction, error) {
	rows, err := r.db.Query(ctx, globalPredictionsByPoolUserQuery, strings.TrimSpace(poolID), strings.TrimSpace(userID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	predictions, err := scanGlobalPredictions(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return predictions, nil
}

func (r PredictionRepository) ListGlobalPredictionsByPoolDefinition(ctx context.Context, poolID string, definitionID string) ([]domain.GlobalPrediction, error) {
	rows, err := r.db.Query(ctx, globalPredictionsByPoolDefinitionQuery, strings.TrimSpace(poolID), strings.TrimSpace(definitionID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	predictions, err := scanGlobalPredictions(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return predictions, nil
}

func (r PredictionRepository) ListGlobalPredictionResults(ctx context.Context, poolID string) ([]domain.GlobalPredictionResult, error) {
	rows, err := r.db.Query(ctx, globalPredictionResultsByPoolQuery, strings.TrimSpace(poolID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results, err := scanGlobalPredictionResults(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return results, nil
}

func (r PredictionRepository) ListGlobalPredictionAliases(ctx context.Context, poolID string, definitionID string) ([]domain.GlobalPredictionAlias, error) {
	rows, err := r.db.Query(ctx, globalPredictionAliasesByDefinitionQuery, strings.TrimSpace(poolID), strings.TrimSpace(definitionID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	aliases, err := scanGlobalPredictionAliases(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return aliases, nil
}

func (r PredictionRepository) SaveGlobalPredictionResultWithPointEvents(ctx context.Context, poolID string, result domain.GlobalPredictionResult, recordedBy string, events []domain.PointEvent) (domain.GlobalPredictionResult, error) {
	globalUserIDs, globalPredictionIDs, globalRuleCodes, globalPoints, globalExplanations := splitGlobalPointEvents(events)
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return domain.GlobalPredictionResult{}, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()

	if _, err := tx.Exec(ctx, lockGlobalPredictionResultScopeQuery, poolID, result.DefinitionID); err != nil {
		return domain.GlobalPredictionResult{}, err
	}
	if _, err := tx.Exec(ctx, lockGlobalPredictionsByDefinitionQuery, poolID, result.DefinitionID); err != nil {
		return domain.GlobalPredictionResult{}, err
	}
	savedResult, err := scanGlobalPredictionResult(tx.QueryRow(ctx, upsertGlobalPredictionResultQuery,
		poolID,
		result.DefinitionID,
		result.Code,
		string(result.ValueType),
		nullableString(result.ValueText),
		nullableIntPointer(result.ValueNumber),
		nullableIntPointer(result.RangeMin),
		nullableIntPointer(result.RangeMax),
		nullableString(recordedBy),
		result.RecordedAt,
		result.CreatedAt,
		result.UpdatedAt,
	))
	if err != nil {
		return domain.GlobalPredictionResult{}, mapPredictionWriteError(err)
	}
	if _, err := tx.Exec(ctx, deleteGlobalPointEventsByDefinitionQuery, poolID, result.DefinitionID); err != nil {
		return domain.GlobalPredictionResult{}, err
	}
	if len(globalPredictionIDs) > 0 {
		if _, err := tx.Exec(ctx, upsertGlobalPointEventsQuery,
			poolID,
			globalUserIDs,
			globalPredictionIDs,
			globalRuleCodes,
			globalPoints,
			globalExplanations,
			result.RecordedAt,
		); err != nil {
			return domain.GlobalPredictionResult{}, mapPredictionWriteError(err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.GlobalPredictionResult{}, err
	}
	committed = true

	return savedResult, nil
}

func (r PredictionRepository) ReplaceGlobalPredictionAliasesWithPointEvents(ctx context.Context, poolID string, definitionID string, targetKey string, aliases []domain.GlobalPredictionAlias, recordedBy string, events []domain.PointEvent) ([]domain.GlobalPredictionAlias, error) {
	aliasTexts, aliasKeys, targetTexts, targetKeys, createdBy, updatedBy, createdAt, updatedAt := splitGlobalPredictionAliases(aliases)
	globalUserIDs, globalPredictionIDs, globalRuleCodes, globalPoints, globalExplanations := splitGlobalPointEvents(events)
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()

	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedDefinitionID := strings.TrimSpace(definitionID)
	normalizedTargetKey := strings.TrimSpace(targetKey)
	if _, err := tx.Exec(ctx, lockGlobalPredictionResultScopeQuery, normalizedPoolID, normalizedDefinitionID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, lockGlobalPredictionsByDefinitionQuery, normalizedPoolID, normalizedDefinitionID); err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, globalPredictionAliasesByDefinitionQuery, normalizedPoolID, normalizedDefinitionID)
	if err != nil {
		return nil, err
	}
	existingAliases, err := scanGlobalPredictionAliases(rows)
	rows.Close()
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	previousAliasTexts := globalPredictionAliasTextsForTarget(existingAliases, normalizedTargetKey)
	currentAliasTexts := globalPredictionAliasTextsForTarget(aliases, normalizedTargetKey)
	if _, err := tx.Exec(ctx,
		insertGlobalPredictionAliasesAuditLogQuery,
		strings.TrimSpace(recordedBy),
		normalizedPoolID,
		normalizedDefinitionID,
		normalizedTargetKey,
		previousAliasTexts,
		currentAliasTexts,
		time.Now().UTC(),
	); err != nil {
		return nil, mapPredictionWriteError(err)
	}
	if _, err := tx.Exec(ctx, deleteGlobalPredictionAliasesByTargetQuery, normalizedPoolID, normalizedDefinitionID, normalizedTargetKey); err != nil {
		return nil, err
	}
	if len(aliases) > 0 {
		if _, err := tx.Exec(ctx, upsertGlobalPredictionAliasesQuery,
			normalizedPoolID,
			normalizedDefinitionID,
			aliasTexts,
			aliasKeys,
			targetTexts,
			targetKeys,
			createdBy,
			updatedBy,
			createdAt,
			updatedAt,
		); err != nil {
			return nil, mapPredictionWriteError(err)
		}
	}
	if _, err := tx.Exec(ctx, deleteGlobalPointEventsByDefinitionQuery, normalizedPoolID, normalizedDefinitionID); err != nil {
		return nil, err
	}
	if len(globalPredictionIDs) > 0 {
		globalEventsCreatedAt := time.Now().UTC()
		if !events[0].CreatedAt.IsZero() {
			globalEventsCreatedAt = events[0].CreatedAt
		}
		if _, err := tx.Exec(ctx, upsertGlobalPointEventsQuery,
			normalizedPoolID,
			globalUserIDs,
			globalPredictionIDs,
			globalRuleCodes,
			globalPoints,
			globalExplanations,
			globalEventsCreatedAt,
		); err != nil {
			return nil, mapPredictionWriteError(err)
		}
	}
	rows, err = tx.Query(ctx, globalPredictionAliasesByDefinitionQuery, normalizedPoolID, normalizedDefinitionID)
	if err != nil {
		return nil, err
	}
	savedAliases, err := scanGlobalPredictionAliases(rows)
	rows.Close()
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	committed = true

	return savedAliases, nil
}

func (r PredictionRepository) EnsurePredictionSnapshot(ctx context.Context, poolID string, matchID string, closesAt time.Time, generatedAt time.Time, checksum string, entries []domain.PredictionSnapshotEntry) (domain.PredictionSnapshot, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return domain.PredictionSnapshot{}, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()

	if _, err := tx.Exec(ctx, lockPredictionSnapshotScopeQuery, poolID, matchID); err != nil {
		return domain.PredictionSnapshot{}, err
	}
	if _, err := tx.Exec(ctx, upsertPredictionClosureQuery, poolID, matchID, closesAt, generatedAt); err != nil {
		return domain.PredictionSnapshot{}, mapPredictionWriteError(err)
	}
	existingSnapshot, err := findPredictionSnapshot(ctx, tx, poolID, matchID)
	if err != nil {
		return domain.PredictionSnapshot{}, err
	}
	if existingSnapshot != nil {
		if err := tx.Commit(ctx); err != nil {
			return domain.PredictionSnapshot{}, err
		}
		committed = true
		return *existingSnapshot, nil
	}

	savedSnapshot, err := scanPredictionSnapshotHeader(tx.QueryRow(ctx, insertPredictionSnapshotQuery,
		poolID,
		matchID,
		generatedAt,
		len(entries),
		nullableString(checksum),
	))
	if err != nil {
		return domain.PredictionSnapshot{}, mapPredictionWriteError(err)
	}
	for _, entry := range entries {
		if _, err := tx.Exec(ctx, insertPredictionSnapshotEntryQuery,
			savedSnapshot.ID,
			nullableString(entry.PredictionID),
			entry.UserID,
			entry.ParticipantName,
			entry.HasPrediction,
			nullableIntPointer(entry.HomeScore),
			nullableIntPointer(entry.AwayScore),
			nullableString(string(entry.Outcome)),
			nullableTimePointer(entry.PredictedAt),
			nullableTimePointer(entry.UpdatedAt),
		); err != nil {
			return domain.PredictionSnapshot{}, mapPredictionWriteError(err)
		}
	}

	snapshot, err := findPredictionSnapshot(ctx, tx, poolID, matchID)
	if err != nil {
		return domain.PredictionSnapshot{}, err
	}
	if snapshot == nil {
		return domain.PredictionSnapshot{}, domain.ErrInvalidInput
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.PredictionSnapshot{}, err
	}
	committed = true

	return *snapshot, nil
}

func (r PredictionRepository) Upsert(ctx context.Context, prediction domain.Prediction) (domain.Prediction, error) {
	hasScore := prediction.HasScore || prediction.Outcome == ""
	outcome := prediction.Outcome
	if outcome == "" && hasScore {
		outcome = outcomeFromScore(prediction.HomeScore, prediction.AwayScore)
	}
	savedPrediction, err := scanPrediction(r.db.QueryRow(ctx, upsertPredictionQuery,
		prediction.PoolID,
		prediction.UserID,
		prediction.MatchID,
		nullablePredictionScore(hasScore, prediction.HomeScore),
		nullablePredictionScore(hasScore, prediction.AwayScore),
		string(outcome),
		prediction.CreatedAt,
		prediction.UpdatedAt,
	))
	if err != nil {
		return domain.Prediction{}, mapPredictionWriteError(err)
	}

	return savedPrediction, nil
}

func (r PredictionRepository) ListByPoolUser(ctx context.Context, poolID string, userID string) ([]domain.Prediction, error) {
	rows, err := r.db.Query(ctx, predictionsByPoolUserQuery, poolID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	predictions, err := scanPredictions(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return predictions, nil
}

func (r PredictionRepository) ListByPoolMatch(ctx context.Context, poolID string, matchID string) ([]domain.Prediction, error) {
	rows, err := r.db.Query(ctx, predictionsByPoolMatchQuery, poolID, matchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	predictions, err := scanPredictions(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return predictions, nil
}

func (r PredictionRepository) ListPointTotalsByPoolUser(ctx context.Context, poolID string, userID string) ([]domain.PredictionPointTotal, error) {
	rows, err := r.db.Query(ctx, pointTotalsByPoolUserQuery, poolID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	totals, err := scanPredictionPointTotals(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return totals, nil
}

func (r PredictionRepository) ListPointTotalsByPool(ctx context.Context, poolID string) ([]domain.UserPointTotal, error) {
	rows, err := r.db.Query(ctx, pointTotalsByPoolQuery, poolID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	totals, err := scanUserPointTotals(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return totals, nil
}

func (r PredictionRepository) ListPointEventDetailsByPoolUser(ctx context.Context, poolID string, userID string) ([]domain.PointEventDetail, error) {
	rows, err := r.db.Query(ctx, pointEventDetailsByPoolUserQuery, poolID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	details, err := scanPointEventDetails(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return details, nil
}

func (r PredictionRepository) SaveMatchResultWithPointEvents(ctx context.Context, poolID string, result domain.MatchResult, recordedBy string, events []domain.PointEvent, standingGroupID string, underdogBonus *domain.MatchUnderdogBonus) (domain.MatchResult, error) {
	matchUserIDs, predictionIDs, matchRuleCodes, matchPoints, matchExplanations, standingUserIDs, standingPredictionIDs, standingRuleCodes, standingPoints, standingExplanations := splitPointEvents(events)
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return domain.MatchResult{}, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()

	if _, err := tx.Exec(ctx, lockMatchResultAuditScopeQuery, poolID, result.MatchID); err != nil {
		return domain.MatchResult{}, err
	}
	previousResult, err := findExistingMatchResultForUpdate(ctx, tx, poolID, result.MatchID)
	if err != nil {
		return domain.MatchResult{}, err
	}
	savedResult, err := scanMatchResult(tx.QueryRow(ctx, upsertMatchResultQuery,
		result.MatchID,
		result.HomeScore,
		result.AwayScore,
		result.ResultStatus,
		nullableString(recordedBy),
		result.RecordedAt,
		poolID,
	))
	if err != nil {
		return domain.MatchResult{}, mapPredictionWriteError(err)
	}
	if _, err := tx.Exec(ctx, insertMatchResultAuditLogQuery,
		nullableString(recordedBy),
		savedResult.MatchID,
		string(matchResultAuditAction(previousResult)),
		poolID,
		previousResult != nil,
		matchResultHomeScore(previousResult),
		matchResultAwayScore(previousResult),
		matchResultStatus(previousResult),
		savedResult.HomeScore,
		savedResult.AwayScore,
		savedResult.ResultStatus,
		result.RecordedAt,
	); err != nil {
		return domain.MatchResult{}, mapPredictionWriteError(err)
	}
	if _, err := tx.Exec(ctx, lockMatchResultPredictionsQuery, poolID, result.MatchID); err != nil {
		return domain.MatchResult{}, err
	}
	if _, err := tx.Exec(ctx, deleteMatchPointEventsQuery, poolID, result.MatchID); err != nil {
		return domain.MatchResult{}, err
	}
	if normalizedStandingGroupID := strings.TrimSpace(standingGroupID); normalizedStandingGroupID != "" {
		if _, err := tx.Exec(ctx, deleteStandingPointEventsByGroupQuery, poolID, normalizedStandingGroupID, domain.ScoringRuleGroupPositionExact); err != nil {
			return domain.MatchResult{}, err
		}
	}
	if len(predictionIDs) > 0 {
		_, err := tx.Exec(ctx, upsertPointEventsQuery,
			poolID,
			matchUserIDs,
			predictionIDs,
			matchRuleCodes,
			matchPoints,
			matchExplanations,
			result.RecordedAt,
		)
		if err != nil {
			return domain.MatchResult{}, mapPredictionWriteError(err)
		}
	}
	if len(standingPredictionIDs) > 0 {
		_, err := tx.Exec(ctx, upsertStandingPointEventsQuery,
			poolID,
			standingUserIDs,
			standingPredictionIDs,
			standingRuleCodes,
			standingPoints,
			standingExplanations,
			result.RecordedAt,
		)
		if err != nil {
			return domain.MatchResult{}, mapPredictionWriteError(err)
		}
	}
	if underdogBonus != nil {
		if _, err := tx.Exec(ctx, lockMatchUnderdogBonusQuery, poolID, result.MatchID, nullableTimePointer(underdogBonus.LockedAt), result.RecordedAt); err != nil {
			return domain.MatchResult{}, mapPredictionWriteError(err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.MatchResult{}, err
	}
	committed = true

	return savedResult, nil
}

func (r PredictionRepository) UpsertStanding(ctx context.Context, prediction domain.StandingPrediction) (domain.StandingPrediction, error) {
	savedPrediction, err := scanStandingPrediction(r.db.QueryRow(ctx, upsertStandingPredictionQuery,
		prediction.PoolID,
		prediction.UserID,
		prediction.GroupID,
		prediction.TeamIDs,
		prediction.CreatedAt,
		prediction.UpdatedAt,
	))
	if err != nil {
		return domain.StandingPrediction{}, mapPredictionWriteError(err)
	}

	return savedPrediction, nil
}

func (r PredictionRepository) ListStandingsByPoolUser(ctx context.Context, poolID string, userID string) ([]domain.StandingPrediction, error) {
	rows, err := r.db.Query(ctx, standingPredictionsByPoolUserQuery, poolID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	predictions, err := scanStandingPredictions(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return predictions, nil
}

func (r PredictionRepository) ListStandingsByPoolGroup(ctx context.Context, poolID string, groupID string) ([]domain.StandingPrediction, error) {
	rows, err := r.db.Query(ctx, standingPredictionsByPoolGroupQuery, poolID, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	predictions, err := scanStandingPredictions(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return predictions, nil
}

func scanMatchResults(rows Rows) ([]domain.MatchResult, error) {
	results := make([]domain.MatchResult, 0)
	for rows.Next() {
		result, err := scanMatchResult(rows)
		if err != nil {
			return nil, err
		}
		results = append(results, result)
	}

	return results, nil
}

func scanMatchResultAuditLogs(rows Rows) ([]domain.MatchResultAuditLog, error) {
	logs := make([]domain.MatchResultAuditLog, 0)
	for rows.Next() {
		log, err := scanMatchResultAuditLog(rows)
		if err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}

	return logs, nil
}

func scanMatchUnderdogBonuses(rows Rows) ([]domain.MatchUnderdogBonus, error) {
	bonuses := make([]domain.MatchUnderdogBonus, 0)
	for rows.Next() {
		bonus, err := scanMatchUnderdogBonus(rows)
		if err != nil {
			return nil, err
		}
		bonuses = append(bonuses, bonus)
	}

	return bonuses, nil
}

func scanGlobalPredictionDefinitions(rows Rows) ([]domain.GlobalPredictionDefinition, error) {
	definitions := make([]domain.GlobalPredictionDefinition, 0)
	for rows.Next() {
		definition, err := scanGlobalPredictionDefinition(rows)
		if err != nil {
			return nil, err
		}
		definitions = append(definitions, definition)
	}

	return definitions, nil
}

func scanGlobalPredictionTemplates(rows Rows) ([]domain.GlobalPredictionTemplate, error) {
	templates := make([]domain.GlobalPredictionTemplate, 0)
	for rows.Next() {
		template, err := scanGlobalPredictionTemplate(rows)
		if err != nil {
			return nil, err
		}
		templates = append(templates, template)
	}

	return templates, nil
}

func scanGlobalPredictions(rows Rows) ([]domain.GlobalPrediction, error) {
	predictions := make([]domain.GlobalPrediction, 0)
	for rows.Next() {
		prediction, err := scanGlobalPrediction(rows)
		if err != nil {
			return nil, err
		}
		predictions = append(predictions, prediction)
	}

	return predictions, nil
}

func scanGlobalPredictionResults(rows Rows) ([]domain.GlobalPredictionResult, error) {
	results := make([]domain.GlobalPredictionResult, 0)
	for rows.Next() {
		result, err := scanGlobalPredictionResult(rows)
		if err != nil {
			return nil, err
		}
		results = append(results, result)
	}

	return results, nil
}

func scanGlobalPredictionAliases(rows Rows) ([]domain.GlobalPredictionAlias, error) {
	aliases := make([]domain.GlobalPredictionAlias, 0)
	for rows.Next() {
		alias, err := scanGlobalPredictionAlias(rows)
		if err != nil {
			return nil, err
		}
		aliases = append(aliases, alias)
	}

	return aliases, nil
}

func scanPredictionPointTotals(rows Rows) ([]domain.PredictionPointTotal, error) {
	totals := make([]domain.PredictionPointTotal, 0)
	for rows.Next() {
		total, err := scanPredictionPointTotal(rows)
		if err != nil {
			return nil, err
		}
		totals = append(totals, total)
	}

	return totals, nil
}

func scanUserPointTotals(rows Rows) ([]domain.UserPointTotal, error) {
	totals := make([]domain.UserPointTotal, 0)
	for rows.Next() {
		total, err := scanUserPointTotal(rows)
		if err != nil {
			return nil, err
		}
		totals = append(totals, total)
	}

	return totals, nil
}

func scanPointEventDetails(rows Rows) ([]domain.PointEventDetail, error) {
	details := make([]domain.PointEventDetail, 0)
	for rows.Next() {
		detail, err := scanPointEventDetail(rows)
		if err != nil {
			return nil, err
		}
		details = append(details, detail)
	}

	return details, nil
}

func scanPredictions(rows Rows) ([]domain.Prediction, error) {
	predictions := make([]domain.Prediction, 0)
	for rows.Next() {
		prediction, err := scanPrediction(rows)
		if err != nil {
			return nil, err
		}
		predictions = append(predictions, prediction)
	}

	return predictions, nil
}

func scanStandingPredictions(rows Rows) ([]domain.StandingPrediction, error) {
	predictions := make([]domain.StandingPrediction, 0)
	for rows.Next() {
		prediction, err := scanStandingPrediction(rows)
		if err != nil {
			return nil, err
		}
		predictions = append(predictions, prediction)
	}

	return predictions, nil
}

func scanPredictionMatches(rows Rows) ([]domain.Match, error) {
	matches := make([]domain.Match, 0)
	for rows.Next() {
		match, err := scanPredictionMatch(rows)
		if err != nil {
			return nil, err
		}
		matches = append(matches, match)
	}

	return matches, nil
}

func scanPrediction(row Row) (domain.Prediction, error) {
	var prediction domain.Prediction
	var homeScore sql.NullInt64
	var awayScore sql.NullInt64
	var outcome string
	err := row.Scan(
		&prediction.ID,
		&prediction.PoolID,
		&prediction.UserID,
		&prediction.MatchID,
		&homeScore,
		&awayScore,
		&outcome,
		&prediction.CreatedAt,
		&prediction.UpdatedAt,
	)
	if err != nil {
		return domain.Prediction{}, err
	}
	prediction.HasScore = homeScore.Valid && awayScore.Valid
	if prediction.HasScore {
		prediction.HomeScore = int(homeScore.Int64)
		prediction.AwayScore = int(awayScore.Int64)
	}
	prediction.Outcome = domain.MatchOutcome(outcome)
	if prediction.Outcome == "" && prediction.HasScore {
		prediction.Outcome = outcomeFromScore(prediction.HomeScore, prediction.AwayScore)
	}

	return prediction, nil
}

func scanMatchResult(row Row) (domain.MatchResult, error) {
	var result domain.MatchResult
	err := row.Scan(
		&result.PoolID,
		&result.MatchID,
		&result.HomeScore,
		&result.AwayScore,
		&result.ResultStatus,
		&result.RecordedAt,
	)
	if err != nil {
		return domain.MatchResult{}, err
	}

	return result, nil
}

func scanMatchResultAuditLog(row Row) (domain.MatchResultAuditLog, error) {
	var log domain.MatchResultAuditLog
	var previousHomeScore sql.NullInt64
	var previousAwayScore sql.NullInt64
	var previousResultStatus sql.NullString
	var currentHomeScore sql.NullInt64
	var currentAwayScore sql.NullInt64
	var currentResultStatus sql.NullString
	var action string
	err := row.Scan(
		&log.ID,
		&log.ActorUserID,
		&action,
		&log.PoolID,
		&log.MatchID,
		&previousHomeScore,
		&previousAwayScore,
		&previousResultStatus,
		&currentHomeScore,
		&currentAwayScore,
		&currentResultStatus,
		&log.CreatedAt,
	)
	if err != nil {
		return domain.MatchResultAuditLog{}, err
	}
	log.Action = domain.MatchResultAuditAction(action)
	if previousHomeScore.Valid && previousAwayScore.Valid && previousResultStatus.Valid {
		log.Previous = &domain.MatchResultSnapshot{
			HomeScore:    int(previousHomeScore.Int64),
			AwayScore:    int(previousAwayScore.Int64),
			ResultStatus: previousResultStatus.String,
		}
	}
	log.Current = domain.MatchResultSnapshot{
		HomeScore:    intValue(currentHomeScore),
		AwayScore:    intValue(currentAwayScore),
		ResultStatus: stringValue(currentResultStatus),
	}

	return log, nil
}

func scanPoolAuditLog(row Row) (domain.AuditLog, error) {
	var log domain.AuditLog
	var actorID sql.NullString
	var actorName sql.NullString
	var entityID sql.NullString
	var metadata []byte
	if err := row.Scan(&log.ID, &actorID, &actorName, &log.EntityType, &entityID, &log.Action, &metadata, &log.CreatedAt); err != nil {
		return domain.AuditLog{}, err
	}
	log.ActorUserID = actorID.String
	log.ActorName = actorName.String
	log.EntityID = entityID.String
	log.Metadata = string(metadata)
	return log, nil
}

func scanPredictionReportRow(row Row) (domain.PredictionReportRow, error) {
	var report domain.PredictionReportRow
	var matchID sql.NullString
	var matchNumber sql.NullInt64
	var definitionCode sql.NullString
	var definitionLabel sql.NullString
	var valueType sql.NullString
	var homeScore sql.NullInt64
	var awayScore sql.NullInt64
	var outcome sql.NullString
	var valueText sql.NullString
	var valueNumber sql.NullInt64
	var rangeMin sql.NullInt64
	var rangeMax sql.NullInt64
	if err := row.Scan(
		&report.Type,
		&report.PoolID,
		&report.UserID,
		&report.UserName,
		&report.Username,
		&report.PredictionID,
		&matchID,
		&matchNumber,
		&definitionCode,
		&definitionLabel,
		&valueType,
		&homeScore,
		&awayScore,
		&outcome,
		&valueText,
		&valueNumber,
		&rangeMin,
		&rangeMax,
		&report.CreatedAt,
		&report.UpdatedAt,
	); err != nil {
		return domain.PredictionReportRow{}, err
	}
	report.MatchID = matchID.String
	report.MatchNumber = int(matchNumber.Int64)
	report.DefinitionCode = definitionCode.String
	report.DefinitionLabel = definitionLabel.String
	report.ValueType = valueType.String
	if homeScore.Valid {
		value := int(homeScore.Int64)
		report.HomeScore = &value
	}
	if awayScore.Valid {
		value := int(awayScore.Int64)
		report.AwayScore = &value
	}
	report.Outcome = domain.MatchOutcome(outcome.String)
	report.ValueText = valueText.String
	if valueNumber.Valid {
		value := int(valueNumber.Int64)
		report.ValueNumber = &value
	}
	if rangeMin.Valid {
		value := int(rangeMin.Int64)
		report.RangeMin = &value
	}
	if rangeMax.Valid {
		value := int(rangeMax.Int64)
		report.RangeMax = &value
	}
	return report, nil
}

func scanMatchUnderdogBonus(row Row) (domain.MatchUnderdogBonus, error) {
	var bonus domain.MatchUnderdogBonus
	var outcome string
	var homeProbability sql.NullFloat64
	var drawProbability sql.NullFloat64
	var awayProbability sql.NullFloat64
	var lockedAt sql.NullTime
	err := row.Scan(
		&bonus.ID,
		&bonus.PoolID,
		&bonus.MatchID,
		&bonus.Enabled,
		&outcome,
		&bonus.Source,
		&homeProbability,
		&drawProbability,
		&awayProbability,
		&lockedAt,
		&bonus.CreatedAt,
		&bonus.UpdatedAt,
	)
	if err != nil {
		return domain.MatchUnderdogBonus{}, err
	}
	bonus.Outcome = domain.MatchOutcome(outcome)
	bonus.HomeProbability = floatPointerValue(homeProbability)
	bonus.DrawProbability = floatPointerValue(drawProbability)
	bonus.AwayProbability = floatPointerValue(awayProbability)
	bonus.LockedAt = timePointerValue(lockedAt)

	return bonus, nil
}

func scanGlobalPredictionTemplate(row Row) (domain.GlobalPredictionTemplate, error) {
	var template domain.GlobalPredictionTemplate
	var valueType string
	err := row.Scan(
		&template.ID,
		&template.PoolID,
		&template.Code,
		&template.Label,
		&valueType,
		&template.Sport,
		&template.Category,
		&template.ResolutionMode,
		&template.Enabled,
		&template.PointsEnabled,
		&template.PrizeEnabled,
		&template.Points,
		&template.SortOrder,
		&template.DefaultEnabled,
		&template.CreatedAt,
		&template.UpdatedAt,
	)
	if err != nil {
		return domain.GlobalPredictionTemplate{}, err
	}
	template.ValueType = domain.GlobalPredictionValueType(valueType)

	return template, nil
}

func scanGlobalPredictionDefinition(row Row) (domain.GlobalPredictionDefinition, error) {
	var definition domain.GlobalPredictionDefinition
	var valueType string
	var closesAt sql.NullTime
	err := row.Scan(
		&definition.ID,
		&definition.PoolID,
		&definition.Code,
		&definition.Label,
		&valueType,
		&definition.Enabled,
		&definition.PointsEnabled,
		&definition.PrizeEnabled,
		&definition.PrizeType,
		&definition.PrizeFixedAmountCents,
		&definition.PrizePercentage,
		&definition.PrizeSharePolicy,
		&definition.Points,
		&definition.SortOrder,
		&closesAt,
		&definition.CreatedAt,
		&definition.UpdatedAt,
	)
	if err != nil {
		return domain.GlobalPredictionDefinition{}, err
	}
	definition.ValueType = domain.GlobalPredictionValueType(valueType)
	definition.ClosesAt = timePointerValue(closesAt)

	return definition, nil
}

func scanGlobalPrediction(row Row) (domain.GlobalPrediction, error) {
	var prediction domain.GlobalPrediction
	var valueType string
	var valueText sql.NullString
	var valueNumber sql.NullInt64
	var rangeMin sql.NullInt64
	var rangeMax sql.NullInt64
	err := row.Scan(
		&prediction.ID,
		&prediction.PoolID,
		&prediction.UserID,
		&prediction.DefinitionID,
		&prediction.Code,
		&valueType,
		&valueText,
		&valueNumber,
		&rangeMin,
		&rangeMax,
		&prediction.CreatedAt,
		&prediction.UpdatedAt,
	)
	if err != nil {
		return domain.GlobalPrediction{}, err
	}
	prediction.ValueType = domain.GlobalPredictionValueType(valueType)
	prediction.ValueText = stringValue(valueText)
	prediction.ValueNumber = intPointerValue(valueNumber)
	prediction.RangeMin = intPointerValue(rangeMin)
	prediction.RangeMax = intPointerValue(rangeMax)

	return prediction, nil
}

func scanGlobalPredictionResult(row Row) (domain.GlobalPredictionResult, error) {
	var result domain.GlobalPredictionResult
	var valueType string
	var valueText sql.NullString
	var valueNumber sql.NullInt64
	var rangeMin sql.NullInt64
	var rangeMax sql.NullInt64
	err := row.Scan(
		&result.ID,
		&result.PoolID,
		&result.DefinitionID,
		&result.Code,
		&valueType,
		&valueText,
		&valueNumber,
		&rangeMin,
		&rangeMax,
		&result.RecordedBy,
		&result.RecordedAt,
		&result.CreatedAt,
		&result.UpdatedAt,
	)
	if err != nil {
		return domain.GlobalPredictionResult{}, err
	}
	result.ValueType = domain.GlobalPredictionValueType(valueType)
	result.ValueText = stringValue(valueText)
	result.ValueNumber = intPointerValue(valueNumber)
	result.RangeMin = intPointerValue(rangeMin)
	result.RangeMax = intPointerValue(rangeMax)

	return result, nil
}

func scanGlobalPredictionAlias(row Row) (domain.GlobalPredictionAlias, error) {
	var alias domain.GlobalPredictionAlias
	err := row.Scan(
		&alias.ID,
		&alias.PoolID,
		&alias.DefinitionID,
		&alias.Code,
		&alias.AliasText,
		&alias.AliasKey,
		&alias.TargetText,
		&alias.TargetKey,
		&alias.CreatedBy,
		&alias.UpdatedBy,
		&alias.CreatedAt,
		&alias.UpdatedAt,
	)
	if err != nil {
		return domain.GlobalPredictionAlias{}, err
	}

	return alias, nil
}

func scanPredictionSnapshotHeader(row Row) (domain.PredictionSnapshot, error) {
	var snapshot domain.PredictionSnapshot
	err := row.Scan(
		&snapshot.ID,
		&snapshot.PoolID,
		&snapshot.MatchID,
		&snapshot.GeneratedAt,
		&snapshot.RowCount,
		&snapshot.Checksum,
	)
	if err != nil {
		return domain.PredictionSnapshot{}, err
	}

	return snapshot, nil
}

func scanPredictionSnapshotRows(rows Rows) (*domain.PredictionSnapshot, error) {
	var snapshot *domain.PredictionSnapshot
	for rows.Next() {
		rowSnapshot, entry, hasEntry, err := scanPredictionSnapshotRow(rows)
		if err != nil {
			return nil, err
		}
		if snapshot == nil {
			snapshot = &rowSnapshot
		}
		if hasEntry {
			snapshot.Entries = append(snapshot.Entries, entry)
		}
	}

	return snapshot, nil
}

func scanPredictionSnapshotRow(row Row) (domain.PredictionSnapshot, domain.PredictionSnapshotEntry, bool, error) {
	var snapshot domain.PredictionSnapshot
	var entry domain.PredictionSnapshotEntry
	var entryID sql.NullString
	var entrySnapshotID sql.NullString
	var predictionID sql.NullString
	var userID sql.NullString
	var participantName sql.NullString
	var hasPrediction sql.NullBool
	var homeScore sql.NullInt64
	var awayScore sql.NullInt64
	var outcome sql.NullString
	var predictedAt sql.NullTime
	var updatedAt sql.NullTime
	err := row.Scan(
		&snapshot.ID,
		&snapshot.PoolID,
		&snapshot.MatchID,
		&snapshot.GeneratedAt,
		&snapshot.RowCount,
		&snapshot.Checksum,
		&entryID,
		&entrySnapshotID,
		&predictionID,
		&userID,
		&participantName,
		&hasPrediction,
		&homeScore,
		&awayScore,
		&outcome,
		&predictedAt,
		&updatedAt,
	)
	if err != nil {
		return domain.PredictionSnapshot{}, domain.PredictionSnapshotEntry{}, false, err
	}
	if !entryID.Valid {
		return snapshot, domain.PredictionSnapshotEntry{}, false, nil
	}

	entry.ID = entryID.String
	entry.SnapshotID = entrySnapshotID.String
	entry.PredictionID = stringValue(predictionID)
	entry.UserID = userID.String
	entry.ParticipantName = participantName.String
	entry.HasPrediction = hasPrediction.Bool
	entry.HomeScore = intPointerValue(homeScore)
	entry.AwayScore = intPointerValue(awayScore)
	entry.Outcome = domain.MatchOutcome(stringValue(outcome))
	entry.PredictedAt = timePointerValue(predictedAt)
	entry.UpdatedAt = timePointerValue(updatedAt)

	return snapshot, entry, true, nil
}

func scanPredictionPointTotal(row Row) (domain.PredictionPointTotal, error) {
	var total domain.PredictionPointTotal
	err := row.Scan(
		&total.PredictionID,
		&total.Points,
		&total.EventCount,
	)
	if err != nil {
		return domain.PredictionPointTotal{}, err
	}

	return total, nil
}

func scanUserPointTotal(row Row) (domain.UserPointTotal, error) {
	var total domain.UserPointTotal
	var ruleCountsJSON string
	err := row.Scan(
		&total.UserID,
		&total.Points,
		&total.EventCount,
		&ruleCountsJSON,
	)
	if err != nil {
		return domain.UserPointTotal{}, err
	}
	if strings.TrimSpace(ruleCountsJSON) != "" {
		if err := json.Unmarshal([]byte(ruleCountsJSON), &total.RuleCounts); err != nil {
			return domain.UserPointTotal{}, err
		}
	}
	if total.RuleCounts == nil {
		total.RuleCounts = map[string]int{}
	}

	return total, nil
}

func scanPointEventDetail(row Row) (domain.PointEventDetail, error) {
	var detail domain.PointEventDetail
	var predictionID sql.NullString
	var standingPredictionID sql.NullString
	var globalPredictionID sql.NullString
	var matchID sql.NullString
	var matchNumber sql.NullInt64
	err := row.Scan(
		&detail.PoolID,
		&detail.UserID,
		&predictionID,
		&standingPredictionID,
		&globalPredictionID,
		&matchID,
		&matchNumber,
		&detail.RuleCode,
		&detail.Points,
		&detail.Explanation,
		&detail.CreatedAt,
	)
	if err != nil {
		return domain.PointEventDetail{}, err
	}
	detail.PredictionID = stringValue(predictionID)
	detail.StandingPredictionID = stringValue(standingPredictionID)
	detail.GlobalPredictionID = stringValue(globalPredictionID)
	detail.MatchID = stringValue(matchID)
	detail.MatchNumber = intValue(matchNumber)

	return detail, nil
}

func scanStandingPrediction(row Row) (domain.StandingPrediction, error) {
	var prediction domain.StandingPrediction
	var teamIDs []string
	err := row.Scan(
		&prediction.ID,
		&prediction.PoolID,
		&prediction.UserID,
		&prediction.GroupID,
		&teamIDs,
		&prediction.CreatedAt,
		&prediction.UpdatedAt,
	)
	if err != nil {
		return domain.StandingPrediction{}, err
	}
	prediction.TeamIDs = slices.Clone(teamIDs)

	return prediction, nil
}

func scanPredictionMatch(row Row) (domain.Match, error) {
	var match domain.Match
	var groupID sql.NullString
	var groupName sql.NullString
	var stageRoundSize sql.NullInt64
	var matchNumber sql.NullInt64
	var homeTeamID sql.NullString
	var homeTeamName sql.NullString
	var homeTeamShortName sql.NullString
	var homeTeamCountryCode sql.NullString
	var homeTeamAliases []string
	var homeTeamLogoURL sql.NullString
	var homeTeamPrimaryColor sql.NullString
	var homeTeamSecondaryColor sql.NullString
	var homeTeamKind sql.NullString
	var awayTeamID sql.NullString
	var awayTeamName sql.NullString
	var awayTeamShortName sql.NullString
	var awayTeamCountryCode sql.NullString
	var awayTeamAliases []string
	var awayTeamLogoURL sql.NullString
	var awayTeamPrimaryColor sql.NullString
	var awayTeamSecondaryColor sql.NullString
	var awayTeamKind sql.NullString
	var homeSlot sql.NullString
	var awaySlot sql.NullString
	var homeSlotType sql.NullString
	var homeSlotSourceID sql.NullString
	var homeSlotRank sql.NullInt64
	var awaySlotType sql.NullString
	var awaySlotSourceID sql.NullString
	var awaySlotRank sql.NullInt64
	var startsAt sql.NullTime
	var venue sql.NullString

	err := row.Scan(
		&match.ID,
		&match.TournamentID,
		&match.StageID,
		&match.StageName,
		&match.StageType,
		&stageRoundSize,
		&groupID,
		&groupName,
		&matchNumber,
		&homeTeamID,
		&homeTeamName,
		&homeTeamShortName,
		&homeTeamCountryCode,
		&homeTeamAliases,
		&homeTeamLogoURL,
		&homeTeamPrimaryColor,
		&homeTeamSecondaryColor,
		&homeTeamKind,
		&awayTeamID,
		&awayTeamName,
		&awayTeamShortName,
		&awayTeamCountryCode,
		&awayTeamAliases,
		&awayTeamLogoURL,
		&awayTeamPrimaryColor,
		&awayTeamSecondaryColor,
		&awayTeamKind,
		&homeSlot,
		&awaySlot,
		&homeSlotType,
		&homeSlotSourceID,
		&homeSlotRank,
		&awaySlotType,
		&awaySlotSourceID,
		&awaySlotRank,
		&startsAt,
		&venue,
		&match.Status,
	)
	if err != nil {
		return domain.Match{}, err
	}

	match.GroupID = stringValue(groupID)
	match.GroupName = stringValue(groupName)
	match.StageRoundSize = intValue(stageRoundSize)
	match.MatchNumber = intValue(matchNumber)
	match.HomeTeam = teamValue(homeTeamID, homeTeamName, homeTeamShortName, homeTeamCountryCode, homeTeamAliases, homeTeamLogoURL, homeTeamPrimaryColor, homeTeamSecondaryColor, homeTeamKind)
	match.AwayTeam = teamValue(awayTeamID, awayTeamName, awayTeamShortName, awayTeamCountryCode, awayTeamAliases, awayTeamLogoURL, awayTeamPrimaryColor, awayTeamSecondaryColor, awayTeamKind)
	match.HomeSlot = stringValue(homeSlot)
	match.AwaySlot = stringValue(awaySlot)
	match.HomeSlotConfig = slotValue(homeSlotType, homeSlotSourceID, homeSlotRank, homeSlot)
	match.AwaySlotConfig = slotValue(awaySlotType, awaySlotSourceID, awaySlotRank, awaySlot)
	match.StartsAt = timeValue(startsAt)
	match.Venue = stringValue(venue)

	return match, nil
}

func findExistingMatchResultForUpdate(ctx context.Context, tx PredictionTransaction, poolID string, matchID string) (*domain.MatchResult, error) {
	rows, err := tx.Query(ctx, matchResultForUpdateQuery, poolID, matchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results, err := scanMatchResults(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(results) == 0 {
		return nil, nil
	}

	return &results[0], nil
}

func findPredictionSnapshot(ctx context.Context, queryer Queryer, poolID string, matchID string) (*domain.PredictionSnapshot, error) {
	rows, err := queryer.Query(ctx, predictionSnapshotByMatchQuery, poolID, matchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	snapshot, err := scanPredictionSnapshotRows(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return snapshot, nil
}

func splitPointEvents(events []domain.PointEvent) ([]string, []string, []string, []int, []string, []string, []string, []string, []int, []string) {
	matchUserIDs := make([]string, 0, len(events))
	predictionIDs := make([]string, 0, len(events))
	matchRuleCodes := make([]string, 0, len(events))
	matchPoints := make([]int, 0, len(events))
	matchExplanations := make([]string, 0, len(events))
	standingUserIDs := make([]string, 0, len(events))
	standingPredictionIDs := make([]string, 0, len(events))
	standingRuleCodes := make([]string, 0, len(events))
	standingPoints := make([]int, 0, len(events))
	standingExplanations := make([]string, 0, len(events))
	for _, event := range events {
		if event.StandingPredictionID != "" {
			standingUserIDs = append(standingUserIDs, event.UserID)
			standingPredictionIDs = append(standingPredictionIDs, event.StandingPredictionID)
			standingRuleCodes = append(standingRuleCodes, event.RuleCode)
			standingPoints = append(standingPoints, event.Points)
			standingExplanations = append(standingExplanations, event.Explanation)
			continue
		}

		matchUserIDs = append(matchUserIDs, event.UserID)
		predictionIDs = append(predictionIDs, event.PredictionID)
		matchRuleCodes = append(matchRuleCodes, event.RuleCode)
		matchPoints = append(matchPoints, event.Points)
		matchExplanations = append(matchExplanations, event.Explanation)
	}

	return matchUserIDs, predictionIDs, matchRuleCodes, matchPoints, matchExplanations, standingUserIDs, standingPredictionIDs, standingRuleCodes, standingPoints, standingExplanations
}

func splitGlobalPointEvents(events []domain.PointEvent) ([]string, []string, []string, []int, []string) {
	userIDs := make([]string, 0, len(events))
	predictionIDs := make([]string, 0, len(events))
	ruleCodes := make([]string, 0, len(events))
	points := make([]int, 0, len(events))
	explanations := make([]string, 0, len(events))
	for _, event := range events {
		if event.GlobalPredictionID == "" {
			continue
		}
		userIDs = append(userIDs, event.UserID)
		predictionIDs = append(predictionIDs, event.GlobalPredictionID)
		ruleCodes = append(ruleCodes, event.RuleCode)
		points = append(points, event.Points)
		explanations = append(explanations, event.Explanation)
	}

	return userIDs, predictionIDs, ruleCodes, points, explanations
}

func splitGlobalPredictionAliases(aliases []domain.GlobalPredictionAlias) ([]string, []string, []string, []string, []string, []string, []time.Time, []time.Time) {
	aliasTexts := make([]string, 0, len(aliases))
	aliasKeys := make([]string, 0, len(aliases))
	targetTexts := make([]string, 0, len(aliases))
	targetKeys := make([]string, 0, len(aliases))
	createdBy := make([]string, 0, len(aliases))
	updatedBy := make([]string, 0, len(aliases))
	createdAt := make([]time.Time, 0, len(aliases))
	updatedAt := make([]time.Time, 0, len(aliases))
	for _, alias := range aliases {
		aliasTexts = append(aliasTexts, alias.AliasText)
		aliasKeys = append(aliasKeys, alias.AliasKey)
		targetTexts = append(targetTexts, alias.TargetText)
		targetKeys = append(targetKeys, alias.TargetKey)
		createdBy = append(createdBy, alias.CreatedBy)
		updatedBy = append(updatedBy, alias.UpdatedBy)
		createdAt = append(createdAt, alias.CreatedAt)
		updatedAt = append(updatedAt, alias.UpdatedAt)
	}

	return aliasTexts, aliasKeys, targetTexts, targetKeys, createdBy, updatedBy, createdAt, updatedAt
}

func globalPredictionAliasTextsForTarget(aliases []domain.GlobalPredictionAlias, targetKey string) []string {
	normalizedTargetKey := strings.TrimSpace(targetKey)
	values := make([]string, 0, len(aliases))
	for _, alias := range aliases {
		if strings.TrimSpace(alias.TargetKey) != normalizedTargetKey {
			continue
		}
		values = append(values, alias.AliasText)
	}
	sort.Strings(values)

	return values
}

func splitGlobalPredictionDefinitions(definitions []domain.GlobalPredictionDefinition) ([]string, []string, []string, []bool, []bool, []bool, []string, []int64, []float64, []string, []int, []int, []*time.Time, []time.Time, []time.Time) {
	codes := make([]string, 0, len(definitions))
	labels := make([]string, 0, len(definitions))
	valueTypes := make([]string, 0, len(definitions))
	enabled := make([]bool, 0, len(definitions))
	pointsEnabled := make([]bool, 0, len(definitions))
	prizeEnabled := make([]bool, 0, len(definitions))
	prizeTypes := make([]string, 0, len(definitions))
	prizeFixedAmounts := make([]int64, 0, len(definitions))
	prizePercentages := make([]float64, 0, len(definitions))
	prizeSharePolicies := make([]string, 0, len(definitions))
	points := make([]int, 0, len(definitions))
	sortOrders := make([]int, 0, len(definitions))
	closesAt := make([]*time.Time, 0, len(definitions))
	createdAt := make([]time.Time, 0, len(definitions))
	updatedAt := make([]time.Time, 0, len(definitions))
	for _, definition := range definitions {
		codes = append(codes, strings.TrimSpace(definition.Code))
		labels = append(labels, strings.TrimSpace(definition.Label))
		valueTypes = append(valueTypes, string(definition.ValueType))
		enabled = append(enabled, definition.Enabled)
		pointsEnabled = append(pointsEnabled, definition.PointsEnabled)
		prizeEnabled = append(prizeEnabled, definition.PrizeEnabled)
		prizeType := strings.TrimSpace(definition.PrizeType)
		if prizeType == "" {
			prizeType = domain.GlobalPredictionPrizeTypeNone
		}
		prizeSharePolicy := strings.TrimSpace(definition.PrizeSharePolicy)
		if prizeSharePolicy == "" {
			prizeSharePolicy = domain.GlobalPredictionPrizeShareSplitEqual
		}
		prizeTypes = append(prizeTypes, prizeType)
		prizeFixedAmounts = append(prizeFixedAmounts, definition.PrizeFixedAmountCents)
		prizePercentages = append(prizePercentages, definition.PrizePercentage)
		prizeSharePolicies = append(prizeSharePolicies, prizeSharePolicy)
		points = append(points, definition.Points)
		sortOrders = append(sortOrders, definition.SortOrder)
		closesAt = append(closesAt, utcTimePointer(definition.ClosesAt))
		createdAt = append(createdAt, definition.CreatedAt)
		updatedAt = append(updatedAt, definition.UpdatedAt)
	}

	return codes, labels, valueTypes, enabled, pointsEnabled, prizeEnabled, prizeTypes, prizeFixedAmounts, prizePercentages, prizeSharePolicies, points, sortOrders, closesAt, createdAt, updatedAt
}

func matchResultAuditAction(previous *domain.MatchResult) domain.MatchResultAuditAction {
	if previous == nil {
		return domain.MatchResultAuditActionCreated
	}
	return domain.MatchResultAuditActionUpdated
}

func matchResultHomeScore(result *domain.MatchResult) int {
	if result == nil {
		return 0
	}
	return result.HomeScore
}

func matchResultAwayScore(result *domain.MatchResult) int {
	if result == nil {
		return 0
	}
	return result.AwayScore
}

func matchResultStatus(result *domain.MatchResult) string {
	if result == nil {
		return ""
	}
	return result.ResultStatus
}

func intPointerValue(value sql.NullInt64) *int {
	if !value.Valid {
		return nil
	}
	converted := int(value.Int64)
	return &converted
}

func floatPointerValue(value sql.NullFloat64) *float64 {
	if !value.Valid {
		return nil
	}
	converted := value.Float64
	return &converted
}

func timePointerValue(value sql.NullTime) *time.Time {
	if !value.Valid {
		return nil
	}
	converted := value.Time
	return &converted
}

func nullableIntPointer(value *int) any {
	if value == nil {
		return nil
	}
	return *value
}

func nullablePredictionScore(hasScore bool, value int) any {
	if !hasScore {
		return nil
	}
	return value
}

func nullableTimePointer(value *time.Time) any {
	if value == nil {
		return nil
	}
	return value.UTC()
}

func utcTimePointer(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	converted := value.UTC()
	return &converted
}

func nullableFloatPointer(value *float64) any {
	if value == nil {
		return nil
	}
	return *value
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

func mapPredictionWriteError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return domain.ErrInvalidInput
	}

	return err
}

const predictionRowFields = `
    id::text,
    pool_id::text,
    user_id::text,
    match_id::text,
    home_score,
    away_score,
    outcome,
    created_at,
    updated_at
`

const standingPredictionRowFields = `
    id::text,
    pool_id::text,
    user_id::text,
    group_id,
    team_ids,
    created_at,
    updated_at
`

const matchUnderdogBonusRowFields = `
    id::text,
    pool_id::text,
    match_id::text,
    enabled,
    COALESCE(underdog_outcome, ''),
    source,
    home_probability::float8,
    draw_probability::float8,
    away_probability::float8,
    locked_at,
    created_at,
    updated_at
`

const matchUnderdogBonusJoinedRowFields = `
    mub.id::text,
    mub.pool_id::text,
    mub.match_id::text,
    mub.enabled,
    COALESCE(mub.underdog_outcome, ''),
    mub.source,
    mub.home_probability::float8,
    mub.draw_probability::float8,
    mub.away_probability::float8,
    mub.locked_at,
    mub.created_at,
    mub.updated_at
`

const globalPredictionDefinitionRowFields = `
    id::text,
    pool_id::text,
    code,
    label,
    value_type,
	    enabled,
	    points_enabled,
	    prize_enabled,
	    prize_type,
	    prize_fixed_amount_cents,
	    prize_percentage::float8,
	    prize_share_policy,
	    points,
    sort_order,
    closes_at,
    created_at,
    updated_at
`

const globalPredictionTemplateRowFields = `
    id::text,
    pool_id::text,
    code,
    label,
    value_type,
    sport,
    category,
    resolution_mode,
    enabled,
    points_enabled,
    prize_enabled,
    points,
    sort_order,
    default_enabled,
    created_at,
    updated_at
`

const globalPredictionRowFields = `
    id::text,
    pool_id::text,
    user_id::text,
    definition_id::text,
    code,
    value_type,
    value_text,
    value_number,
    range_min,
    range_max,
    created_at,
    updated_at
`

const globalPredictionResultRowFields = `
    id::text,
    pool_id::text,
    definition_id::text,
    code,
    value_type,
    value_text,
    value_number,
    range_min,
    range_max,
    COALESCE(recorded_by::text, ''),
    recorded_at,
    created_at,
    updated_at
`

const globalPredictionAliasRowFields = `
    id::text,
    pool_id::text,
    definition_id::text,
    code,
    alias_text,
    alias_key,
    target_text,
    target_key,
    COALESCE(created_by::text, ''),
    COALESCE(updated_by::text, ''),
    created_at,
    updated_at
`

const predictionMatchByIDQuery = `
SELECT
    m.id::text,
    m.tournament_id::text,
    m.stage_id::text,
    s.name,
    s.stage_type,
    s.round_size,
    m.group_id::text,
    g.name,
    m.match_number,
    ht.id::text,
    ht.name,
    ht.short_name,
    ht.country_code,
    COALESCE(
        ARRAY(
            SELECT ta.alias
            FROM team_aliases ta
            WHERE ta.team_id = ht.id
            ORDER BY ta.alias
        ),
        ARRAY[]::TEXT[]
    ),
    COALESCE(ht.logo_url, ''),
    COALESCE(ht.primary_color, ''),
    COALESCE(ht.secondary_color, ''),
    COALESCE(ht.kind, ''),
    at.id::text,
    at.name,
    at.short_name,
    at.country_code,
    COALESCE(
        ARRAY(
            SELECT ta.alias
            FROM team_aliases ta
            WHERE ta.team_id = at.id
            ORDER BY ta.alias
        ),
        ARRAY[]::TEXT[]
    ),
    COALESCE(at.logo_url, ''),
    COALESCE(at.primary_color, ''),
    COALESCE(at.secondary_color, ''),
    COALESCE(at.kind, ''),
    m.home_slot,
    m.away_slot,
    m.home_slot_type,
    m.home_slot_source_id,
    m.home_slot_rank,
    m.away_slot_type,
    m.away_slot_source_id,
    m.away_slot_rank,
    m.starts_at,
    m.venue,
    m.status
FROM matches m
JOIN stages s ON s.id = m.stage_id
LEFT JOIN tournament_groups g ON g.id = m.group_id
LEFT JOIN teams ht ON ht.id = m.home_team_id
LEFT JOIN teams at ON at.id = m.away_team_id
WHERE m.tournament_id = $1 AND m.id = $2
`

const predictionMatchesByTournamentQuery = `
SELECT
    m.id::text,
    m.tournament_id::text,
    m.stage_id::text,
    s.name,
    s.stage_type,
    s.round_size,
    m.group_id::text,
    g.name,
    m.match_number,
    ht.id::text,
    ht.name,
    ht.short_name,
    ht.country_code,
    COALESCE(
        ARRAY(
            SELECT ta.alias
            FROM team_aliases ta
            WHERE ta.team_id = ht.id
            ORDER BY ta.alias
        ),
        ARRAY[]::TEXT[]
    ),
    COALESCE(ht.logo_url, ''),
    COALESCE(ht.primary_color, ''),
    COALESCE(ht.secondary_color, ''),
    COALESCE(ht.kind, ''),
    at.id::text,
    at.name,
    at.short_name,
    at.country_code,
    COALESCE(
        ARRAY(
            SELECT ta.alias
            FROM team_aliases ta
            WHERE ta.team_id = at.id
            ORDER BY ta.alias
        ),
        ARRAY[]::TEXT[]
    ),
    COALESCE(at.logo_url, ''),
    COALESCE(at.primary_color, ''),
    COALESCE(at.secondary_color, ''),
    COALESCE(at.kind, ''),
    m.home_slot,
    m.away_slot,
    m.home_slot_type,
    m.home_slot_source_id,
    m.home_slot_rank,
    m.away_slot_type,
    m.away_slot_source_id,
    m.away_slot_rank,
    m.starts_at,
    m.venue,
    m.status
FROM matches m
JOIN stages s ON s.id = m.stage_id
LEFT JOIN tournament_groups g ON g.id = m.group_id
LEFT JOIN teams ht ON ht.id = m.home_team_id
LEFT JOIN teams at ON at.id = m.away_team_id
WHERE m.tournament_id = $1
ORDER BY m.match_number NULLS LAST, m.starts_at NULLS LAST, m.id
`

const matchResultsByPoolQuery = `
SELECT
    mr.pool_id::text,
    mr.match_id::text,
    mr.home_score,
    mr.away_score,
    mr.result_status,
    mr.recorded_at
FROM match_results mr
JOIN matches m ON m.id = mr.match_id
WHERE mr.pool_id = $1
ORDER BY m.match_number NULLS LAST, m.starts_at NULLS LAST, m.id
`

const poolPredictionActivityQuery = `
SELECT EXISTS (
    SELECT 1 FROM predictions WHERE pool_id = $1
    UNION ALL
    SELECT 1 FROM standing_predictions WHERE pool_id = $1
    UNION ALL
    SELECT 1 FROM match_results WHERE pool_id = $1
    UNION ALL
    SELECT 1 FROM prediction_snapshots WHERE pool_id = $1
    UNION ALL
    SELECT 1 FROM point_events WHERE pool_id = $1
)
`

const matchResultAuditLogsByMatchQuery = `
SELECT
    id::text,
    COALESCE(actor_user_id::text, ''),
    action,
    metadata->>'pool_id',
    COALESCE(metadata->>'match_id', entity_id::text),
    (metadata->'previous'->>'home_score')::int,
    (metadata->'previous'->>'away_score')::int,
    metadata->'previous'->>'result_status',
    (metadata->'current'->>'home_score')::int,
    (metadata->'current'->>'away_score')::int,
    metadata->'current'->>'result_status',
    created_at
FROM audit_logs
WHERE entity_type = 'match_result'
    AND metadata->>'pool_id' = $1
    AND entity_id = $2::uuid
ORDER BY created_at ASC, id ASC
`

const poolAuditLogsQuery = `
SELECT
    audit_logs.id::text,
    audit_logs.actor_user_id::text,
    COALESCE(users.name, ''),
    audit_logs.entity_type,
    audit_logs.entity_id::text,
    audit_logs.action,
    audit_logs.metadata,
    audit_logs.created_at
FROM audit_logs
LEFT JOIN users ON users.id = audit_logs.actor_user_id
WHERE audit_logs.metadata->>'pool_id' = $1
  AND ($2::text IS NULL OR audit_logs.entity_type = $2)
  AND ($3::text IS NULL OR audit_logs.action = $3)
  AND ($4::uuid IS NULL OR audit_logs.actor_user_id = $4)
  AND ($5::timestamptz IS NULL OR audit_logs.created_at >= $5)
  AND ($6::timestamptz IS NULL OR audit_logs.created_at <= $6)
ORDER BY audit_logs.created_at DESC
LIMIT $7
`

const insertPoolAuditLogQuery = `
INSERT INTO audit_logs (
    actor_user_id,
    entity_type,
    entity_id,
    action,
    metadata
) VALUES (
    $1::uuid,
    'pool',
    $2::uuid,
    $3,
    $4::jsonb
)
RETURNING
    id::text,
    actor_user_id::text,
    '',
    entity_type,
    entity_id::text,
    action,
    metadata,
    created_at
`

const predictionReportRowsQuery = `
SELECT
    'match' AS type,
    predictions.pool_id::text,
    predictions.user_id::text,
    users.name AS user_name,
    users.username AS username,
    predictions.id::text,
    predictions.match_id::text,
    matches.match_number,
    NULL::text AS definition_code,
    NULL::text AS definition_label,
    NULL::text AS value_type,
    predictions.home_score,
    predictions.away_score,
    predictions.outcome,
    NULL::text AS value_text,
    NULL::int AS value_number,
    NULL::int AS range_min,
    NULL::int AS range_max,
    predictions.created_at,
    predictions.updated_at
FROM predictions
JOIN users ON users.id = predictions.user_id
JOIN matches ON matches.id = predictions.match_id
WHERE predictions.pool_id = $1::uuid
UNION ALL
SELECT
    'global' AS type,
    global_predictions.pool_id::text,
    global_predictions.user_id::text,
    users.name AS user_name,
    users.username AS username,
    global_predictions.id::text,
    NULL::text AS match_id,
    NULL::int AS match_number,
    global_predictions.code AS definition_code,
    global_prediction_definitions.label AS definition_label,
    global_predictions.value_type,
    NULL::int AS home_score,
    NULL::int AS away_score,
    NULL::text AS outcome,
    global_predictions.value_text,
    global_predictions.value_number,
    global_predictions.range_min,
    global_predictions.range_max,
    global_predictions.created_at,
    global_predictions.updated_at
FROM global_predictions
JOIN users ON users.id = global_predictions.user_id
JOIN global_prediction_definitions ON global_prediction_definitions.id = global_predictions.definition_id
WHERE global_predictions.pool_id = $1::uuid
ORDER BY user_name, type, match_number NULLS LAST, definition_code NULLS LAST
`

const officialStandingsQuery = `
SELECT
    os.pool_id::text,
    os.tournament_id::text,
    os.stage_id::text,
    os.group_id::text,
    os.team_id::text,
    tm.name,
    tm.short_name,
    tm.country_code,
    COALESCE(tm.logo_url, ''),
    COALESCE(tm.primary_color, ''),
    COALESCE(tm.secondary_color, ''),
    COALESCE(tm.kind, ''),
    os.position,
    os.reason,
    os.updated_by::text,
    os.updated_at
FROM official_standings os
JOIN teams tm ON tm.id = os.team_id
WHERE os.pool_id = $1::uuid
  AND ($2::uuid IS NULL OR os.stage_id = $2::uuid)
  AND ($3::uuid IS NULL OR os.group_id IS NOT DISTINCT FROM $3::uuid)
ORDER BY os.stage_id, os.group_id NULLS FIRST, os.position
`

const officialStandingsForUpdateQuery = officialStandingsQuery + `
FOR UPDATE
`

const deleteOfficialStandingsQuery = `
DELETE FROM official_standings
WHERE pool_id = $1::uuid
  AND stage_id = $2::uuid
  AND group_id IS NOT DISTINCT FROM $3::uuid
`

const insertOfficialStandingQuery = `
INSERT INTO official_standings (
    pool_id,
    tournament_id,
    stage_id,
    group_id,
    team_id,
    position,
    reason,
    updated_by
) VALUES (
    $1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::uuid, $6, $7, $8::uuid
)
`

const insertOfficialStandingAuditQuery = `
INSERT INTO audit_logs (
    actor_user_id,
    entity_type,
    entity_id,
    action,
    metadata
) VALUES (
    $1::uuid,
    'official_standing',
    $2::uuid,
    'official_standing_replaced',
    jsonb_build_object(
        'pool_id', $2::text,
        'stage_id', $3::text,
        'group_id', COALESCE($4::text, ''),
        'tournament_id', $5::text,
        'reason', $6::text,
        'previous', $7::jsonb,
        'current', $8::jsonb
    )
)
`

const officialStandingAuditLogsQuery = `
SELECT
    id::text,
    COALESCE(actor_user_id::text, ''),
    action,
    metadata->>'pool_id',
    metadata->>'tournament_id',
    metadata->>'stage_id',
    metadata->>'group_id',
    metadata->>'reason',
    metadata->'previous',
    metadata->'current',
    created_at
FROM audit_logs
WHERE entity_type = 'official_standing'
  AND metadata->>'pool_id' = $1
  AND metadata->>'stage_id' = $2
  AND metadata->>'group_id' = $3
ORDER BY created_at ASC, id ASC
`

const matchUnderdogBonusesByPoolQuery = `
SELECT` + matchUnderdogBonusJoinedRowFields + `
FROM match_underdog_bonuses mub
JOIN matches m ON m.id = mub.match_id
WHERE mub.pool_id = $1::uuid
ORDER BY m.match_number NULLS LAST, m.starts_at NULLS LAST, m.id
`

const upsertMatchUnderdogBonusQuery = `
INSERT INTO match_underdog_bonuses (
    pool_id,
    match_id,
    enabled,
    underdog_outcome,
    source,
    home_probability,
    draw_probability,
    away_probability,
    locked_at,
    created_at,
    updated_at
)
VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, $7, $8, $9, $10, $11)
ON CONFLICT (pool_id, match_id) DO UPDATE SET
    enabled = EXCLUDED.enabled,
    underdog_outcome = EXCLUDED.underdog_outcome,
    source = EXCLUDED.source,
    home_probability = EXCLUDED.home_probability,
    draw_probability = EXCLUDED.draw_probability,
    away_probability = EXCLUDED.away_probability,
    locked_at = COALESCE(match_underdog_bonuses.locked_at, EXCLUDED.locked_at),
    updated_at = EXCLUDED.updated_at
RETURNING` + matchUnderdogBonusRowFields + `
`

const lockMatchUnderdogBonusQuery = `
UPDATE match_underdog_bonuses
SET
    locked_at = COALESCE(locked_at, $3),
    updated_at = $4
WHERE pool_id = $1::uuid AND match_id = $2::uuid
`

const globalPredictionTemplatesQuery = `
SELECT` + globalPredictionTemplateRowFields + `
FROM global_prediction_templates
WHERE pool_id = $1
ORDER BY sort_order ASC, code ASC
`

const upsertGlobalPredictionTemplateQuery = `
INSERT INTO global_prediction_templates (
    pool_id,
    code,
    label,
    value_type,
    sport,
    category,
    resolution_mode,
    enabled,
    points_enabled,
    prize_enabled,
    points,
    sort_order,
    default_enabled,
    created_at,
    updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
ON CONFLICT (pool_id, code) DO UPDATE SET
    label = EXCLUDED.label,
    value_type = EXCLUDED.value_type,
    sport = EXCLUDED.sport,
    category = EXCLUDED.category,
    resolution_mode = EXCLUDED.resolution_mode,
    enabled = EXCLUDED.enabled,
    points_enabled = EXCLUDED.points_enabled,
    prize_enabled = EXCLUDED.prize_enabled,
    points = EXCLUDED.points,
    sort_order = EXCLUDED.sort_order,
    default_enabled = EXCLUDED.default_enabled,
    updated_at = EXCLUDED.updated_at
RETURNING` + globalPredictionTemplateRowFields + `
`

const globalPredictionDefinitionsByPoolQuery = `
SELECT` + globalPredictionDefinitionRowFields + `
FROM global_prediction_definitions
WHERE pool_id = $1
ORDER BY sort_order ASC, code ASC
`

const replaceGlobalPredictionDefinitionsQuery = `
WITH incoming AS (
    SELECT *
    FROM unnest(
        $2::text[],
        $3::text[],
        $4::text[],
	        $5::boolean[],
	        $6::boolean[],
	        $7::boolean[],
	        $8::text[],
	        $9::bigint[],
	        $10::double precision[],
	        $11::text[],
	        $12::integer[],
	        $13::integer[],
	        $14::timestamptz[],
	        $15::timestamptz[],
	        $16::timestamptz[]
	    ) AS definition(code, label, value_type, enabled, points_enabled, prize_enabled, prize_type, prize_fixed_amount_cents, prize_percentage, prize_share_policy, points, sort_order, closes_at, created_at, updated_at)
),
disabled AS (
    UPDATE global_prediction_definitions
    SET enabled = false, updated_at = now()
    WHERE pool_id = $1
        AND code NOT IN (SELECT code FROM incoming)
),
upserted AS (
    INSERT INTO global_prediction_definitions (
        pool_id,
        code,
        label,
        value_type,
	        enabled,
	        points_enabled,
	        prize_enabled,
	        prize_type,
	        prize_fixed_amount_cents,
	        prize_percentage,
	        prize_share_policy,
	        points,
        sort_order,
        closes_at,
        created_at,
        updated_at
    )
    SELECT
        $1,
        code,
        label,
        value_type,
	        enabled,
	        points_enabled,
	        prize_enabled,
	        prize_type,
	        prize_fixed_amount_cents,
	        prize_percentage,
	        prize_share_policy,
	        points,
        sort_order,
        closes_at,
        created_at,
        updated_at
    FROM incoming
    ON CONFLICT (pool_id, code) DO UPDATE SET
        label = EXCLUDED.label,
        value_type = EXCLUDED.value_type,
	        enabled = EXCLUDED.enabled,
	        points_enabled = EXCLUDED.points_enabled,
	        prize_enabled = EXCLUDED.prize_enabled,
	        prize_type = EXCLUDED.prize_type,
	        prize_fixed_amount_cents = EXCLUDED.prize_fixed_amount_cents,
	        prize_percentage = EXCLUDED.prize_percentage,
	        prize_share_policy = EXCLUDED.prize_share_policy,
	        points = EXCLUDED.points,
        sort_order = EXCLUDED.sort_order,
        closes_at = EXCLUDED.closes_at,
        updated_at = EXCLUDED.updated_at
    RETURNING *
)
SELECT` + globalPredictionDefinitionRowFields + `
FROM global_prediction_definitions
WHERE pool_id = $1
ORDER BY sort_order ASC, code ASC
`

const upsertGlobalPredictionQuery = `
INSERT INTO global_predictions (
    pool_id,
    user_id,
    definition_id,
    code,
    value_type,
    value_text,
    value_number,
    range_min,
    range_max,
    created_at,
    updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
ON CONFLICT (pool_id, user_id, definition_id) DO UPDATE SET
    code = EXCLUDED.code,
    value_type = EXCLUDED.value_type,
    value_text = EXCLUDED.value_text,
    value_number = EXCLUDED.value_number,
    range_min = EXCLUDED.range_min,
    range_max = EXCLUDED.range_max,
    updated_at = EXCLUDED.updated_at
RETURNING` + globalPredictionRowFields + `
`

const globalPredictionsByPoolUserQuery = `
SELECT` + globalPredictionRowFields + `
FROM global_predictions
WHERE pool_id = $1 AND user_id = $2
ORDER BY code ASC, updated_at ASC
`

const globalPredictionsByPoolDefinitionQuery = `
SELECT` + globalPredictionRowFields + `
FROM global_predictions
WHERE pool_id = $1 AND definition_id = $2
ORDER BY user_id ASC, updated_at ASC
`

const globalPredictionResultsByPoolQuery = `
SELECT` + globalPredictionResultRowFields + `
FROM global_prediction_results
WHERE pool_id = $1
ORDER BY code ASC, updated_at ASC
`

const globalPredictionAliasesByDefinitionQuery = `
SELECT` + globalPredictionAliasRowFields + `
FROM global_prediction_aliases
WHERE pool_id = $1 AND definition_id = $2
ORDER BY target_key ASC, alias_key ASC
`

const lockGlobalPredictionResultScopeQuery = `
SELECT pg_advisory_xact_lock(hashtext($1::text), hashtext($2::text))
`

const lockGlobalPredictionsByDefinitionQuery = `
SELECT id
FROM global_predictions
WHERE pool_id = $1 AND definition_id = $2
FOR UPDATE
`

const deleteGlobalPredictionAliasesByTargetQuery = `
DELETE FROM global_prediction_aliases
WHERE pool_id = $1 AND definition_id = $2 AND target_key = $3
`

const insertGlobalPredictionAliasesAuditLogQuery = `
INSERT INTO audit_logs (
    actor_user_id,
    entity_type,
    entity_id,
    action,
    metadata,
    created_at
)
VALUES (
    $1::uuid,
    'global_prediction_aliases',
    $3::uuid,
    'global_prediction_aliases_updated',
    jsonb_build_object(
        'pool_id', $2::text,
        'definition_id', $3::text,
        'target_key', $4::text,
        'previous_aliases', to_jsonb($5::text[]),
        'current_aliases', to_jsonb($6::text[])
    ),
    $7
)
`

const upsertGlobalPredictionResultQuery = `
INSERT INTO global_prediction_results (
    pool_id,
    definition_id,
    code,
    value_type,
    value_text,
    value_number,
    range_min,
    range_max,
    recorded_by,
    recorded_at,
    created_at,
    updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9::uuid, $10, $11, $12)
ON CONFLICT (pool_id, definition_id) DO UPDATE SET
    code = EXCLUDED.code,
    value_type = EXCLUDED.value_type,
    value_text = EXCLUDED.value_text,
    value_number = EXCLUDED.value_number,
    range_min = EXCLUDED.range_min,
    range_max = EXCLUDED.range_max,
    recorded_by = EXCLUDED.recorded_by,
    recorded_at = EXCLUDED.recorded_at,
    updated_at = EXCLUDED.updated_at
RETURNING` + globalPredictionResultRowFields + `
`

const upsertGlobalPredictionAliasesQuery = `
INSERT INTO global_prediction_aliases (
    pool_id,
    definition_id,
    code,
    alias_text,
    alias_key,
    target_text,
    target_key,
    created_by,
    updated_by,
    created_at,
    updated_at
)
SELECT
    $1::uuid,
    $2::uuid,
    gpd.code,
    input_aliases.alias_text,
    input_aliases.alias_key,
    input_aliases.target_text,
    input_aliases.target_key,
    input_aliases.created_by::uuid,
    input_aliases.updated_by::uuid,
    input_aliases.created_at,
    input_aliases.updated_at
FROM unnest(
    $3::text[],
    $4::text[],
    $5::text[],
    $6::text[],
    $7::text[],
    $8::text[],
    $9::timestamptz[],
    $10::timestamptz[]
) AS input_aliases(alias_text, alias_key, target_text, target_key, created_by, updated_by, created_at, updated_at)
JOIN global_prediction_definitions gpd
    ON gpd.pool_id = $1::uuid
    AND gpd.id = $2::uuid
ON CONFLICT (pool_id, definition_id, target_key, alias_key) DO UPDATE SET
    code = EXCLUDED.code,
    alias_text = EXCLUDED.alias_text,
    target_text = EXCLUDED.target_text,
    updated_by = EXCLUDED.updated_by,
    updated_at = EXCLUDED.updated_at
`

const deleteGlobalPointEventsByDefinitionQuery = `
DELETE FROM point_events pe
USING global_predictions gp
WHERE pe.pool_id = $1
    AND pe.global_prediction_id = gp.id
    AND gp.pool_id = $1
    AND gp.definition_id = $2
`

const predictionSnapshotByMatchQuery = `
SELECT
    ps.id::text,
    ps.pool_id::text,
    ps.match_id::text,
    ps.generated_at,
    ps.row_count,
    COALESCE(ps.checksum, ''),
    pse.id::text,
    pse.snapshot_id::text,
    pse.prediction_id::text,
    pse.user_id::text,
    pse.participant_name,
    pse.has_prediction,
    pse.home_score,
    pse.away_score,
    pse.outcome,
    pse.predicted_at,
    pse.updated_at
FROM prediction_snapshots ps
LEFT JOIN prediction_snapshot_entries pse ON pse.snapshot_id = ps.id
WHERE ps.pool_id = $1 AND ps.match_id = $2
ORDER BY pse.participant_name ASC NULLS LAST, pse.user_id ASC NULLS LAST
`

const upsertPredictionQuery = `
INSERT INTO predictions (
    pool_id,
    user_id,
    match_id,
    home_score,
    away_score,
    outcome,
    created_at,
    updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (pool_id, user_id, match_id) DO UPDATE
SET
    home_score = EXCLUDED.home_score,
    away_score = EXCLUDED.away_score,
    outcome = EXCLUDED.outcome,
    updated_at = EXCLUDED.updated_at
RETURNING` + predictionRowFields + `
`

const predictionsByPoolUserQuery = `
SELECT
    p.id::text,
    p.pool_id::text,
    p.user_id::text,
    p.match_id::text,
    p.home_score,
    p.away_score,
    p.outcome,
    p.created_at,
    p.updated_at
FROM predictions p
JOIN matches m ON m.id = p.match_id
WHERE p.pool_id = $1 AND p.user_id = $2
ORDER BY m.match_number NULLS LAST, p.updated_at DESC
`

const predictionsByPoolMatchQuery = `
SELECT
    p.id::text,
    p.pool_id::text,
    p.user_id::text,
    p.match_id::text,
    p.home_score,
    p.away_score,
    p.outcome,
    p.created_at,
    p.updated_at
FROM predictions p
WHERE p.pool_id = $1 AND p.match_id = $2
ORDER BY p.updated_at ASC, p.id
`

const pointTotalsByPoolUserQuery = `
SELECT
    prediction_id::text,
    COALESCE(SUM(points), 0)::int,
    COUNT(*)::int
FROM point_events
WHERE pool_id = $1 AND user_id = $2 AND prediction_id IS NOT NULL
GROUP BY prediction_id
`

const pointTotalsByPoolQuery = `
SELECT
    user_id::text,
    COALESCE(SUM(points), 0)::int,
    COALESCE(SUM(rule_count), 0)::int,
    COALESCE(jsonb_object_agg(rule_code, rule_count), '{}'::jsonb)::text
FROM (
    SELECT
        user_id,
        rule_code,
        SUM(points) AS points,
        COUNT(*) AS rule_count
    FROM point_events
    WHERE pool_id = $1
    GROUP BY user_id, rule_code
) AS totals
GROUP BY user_id
ORDER BY COALESCE(SUM(points), 0) DESC, user_id
`

const pointEventDetailsByPoolUserQuery = `
SELECT
    pe.pool_id::text,
    pe.user_id::text,
    COALESCE(pe.prediction_id::text, ''),
    COALESCE(pe.standing_prediction_id::text, ''),
    COALESCE(pe.global_prediction_id::text, ''),
    COALESCE(p.match_id::text, ''),
    COALESCE(m.match_number, 0),
    pe.rule_code,
    pe.points,
    pe.explanation,
    pe.created_at
FROM point_events pe
LEFT JOIN predictions p ON p.id = pe.prediction_id AND p.pool_id = pe.pool_id AND p.user_id = pe.user_id
LEFT JOIN matches m ON m.id = p.match_id
WHERE pe.pool_id = $1 AND pe.user_id = $2
ORDER BY m.match_number NULLS LAST, pe.created_at, pe.id
`

const upsertMatchResultQuery = `
INSERT INTO match_results (
    pool_id,
    match_id,
    home_score,
    away_score,
    result_status,
    recorded_by,
    recorded_at
)
VALUES ($7, $1, $2, $3, $4, $5, $6)
ON CONFLICT (pool_id, match_id) DO UPDATE SET
    home_score = EXCLUDED.home_score,
    away_score = EXCLUDED.away_score,
    result_status = EXCLUDED.result_status,
    recorded_by = EXCLUDED.recorded_by,
    recorded_at = EXCLUDED.recorded_at
RETURNING pool_id::text, match_id::text, home_score, away_score, result_status, recorded_at
`

const lockMatchResultAuditScopeQuery = `
SELECT pg_advisory_xact_lock(hashtext($1::text), hashtext($2::text))
`

const lockPredictionSnapshotScopeQuery = `
SELECT pg_advisory_xact_lock(hashtext($1::text), hashtext($2::text))
`

const insertPredictionSnapshotQuery = `
INSERT INTO prediction_snapshots (
    pool_id,
    match_id,
    generated_at,
    row_count,
    checksum
)
VALUES ($1, $2, $3, $4, $5)
RETURNING id::text, pool_id::text, match_id::text, generated_at, row_count, COALESCE(checksum, '')
`

const upsertPredictionClosureQuery = `
INSERT INTO prediction_closures (
    pool_id,
    match_id,
    closes_at,
    closed_at,
    status,
    snapshot_generated_at,
    created_at
)
VALUES ($1, $2, $3, $4, 'closed', $4, $4)
ON CONFLICT (pool_id, match_id) DO UPDATE SET
    closes_at = EXCLUDED.closes_at,
    closed_at = COALESCE(prediction_closures.closed_at, EXCLUDED.closed_at),
    status = 'closed',
    snapshot_generated_at = COALESCE(prediction_closures.snapshot_generated_at, EXCLUDED.snapshot_generated_at)
`

const insertPredictionSnapshotEntryQuery = `
INSERT INTO prediction_snapshot_entries (
    snapshot_id,
    prediction_id,
    user_id,
    participant_name,
    has_prediction,
    home_score,
    away_score,
    outcome,
    predicted_at,
    updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
`

const matchResultForUpdateQuery = `
SELECT
    pool_id::text,
    match_id::text,
    home_score,
    away_score,
    result_status,
    recorded_at
FROM match_results
WHERE pool_id = $1 AND match_id = $2
FOR UPDATE
`

const insertMatchResultAuditLogQuery = `
INSERT INTO audit_logs (
    actor_user_id,
    entity_type,
    entity_id,
    action,
    metadata,
    created_at
)
VALUES (
    $1::uuid,
    'match_result',
    $2::uuid,
    $3,
    jsonb_build_object(
        'pool_id', $4::text,
        'match_id', $2::uuid::text,
        'previous',
            CASE
                WHEN $5::boolean THEN jsonb_build_object(
                    'home_score', $6::integer,
                    'away_score', $7::integer,
                    'result_status', $8::text
                )
                ELSE NULL
            END,
        'current', jsonb_build_object(
            'home_score', $9::integer,
            'away_score', $10::integer,
            'result_status', $11::text
        )
    ),
    $12
)
`

const lockMatchResultPredictionsQuery = `
SELECT id
FROM predictions
WHERE pool_id = $1 AND match_id = $2
FOR UPDATE
`

const deleteMatchPointEventsQuery = `
DELETE FROM point_events pe
USING predictions p
WHERE pe.pool_id = $1
    AND pe.prediction_id = p.id
    AND p.pool_id = $1
    AND p.match_id = $2
`

const deleteStandingPointEventsByGroupQuery = `
DELETE FROM point_events pe
USING standing_predictions sp
WHERE pe.pool_id = $1
    AND pe.standing_prediction_id = sp.id
    AND sp.pool_id = $1
    AND sp.group_id = $2
    AND pe.rule_code = $3
`

const upsertPointEventsQuery = `
INSERT INTO point_events (
    pool_id,
    user_id,
    prediction_id,
    standing_prediction_id,
    global_prediction_id,
    rule_code,
    points,
    explanation,
    created_at
)
SELECT
    $1::uuid,
    input_events.user_id::uuid,
    input_events.prediction_id::uuid,
    NULL,
    NULL,
    input_events.rule_code,
    input_events.points,
    input_events.explanation,
    $7
FROM unnest(
    $2::text[],
    $3::text[],
    $4::text[],
    $5::integer[],
    $6::text[]
) AS input_events(user_id, prediction_id, rule_code, points, explanation)
ON CONFLICT (pool_id, prediction_id, rule_code) WHERE prediction_id IS NOT NULL DO UPDATE SET
    user_id = EXCLUDED.user_id,
    points = EXCLUDED.points,
    explanation = EXCLUDED.explanation,
    created_at = EXCLUDED.created_at
`

const upsertStandingPointEventsQuery = `
INSERT INTO point_events (
    pool_id,
    user_id,
    prediction_id,
    standing_prediction_id,
    global_prediction_id,
    rule_code,
    points,
    explanation,
    created_at
)
SELECT
    $1::uuid,
    input_events.user_id::uuid,
    NULL,
    input_events.standing_prediction_id::uuid,
    NULL,
    input_events.rule_code,
    input_events.points,
    input_events.explanation,
    $7
FROM unnest(
    $2::text[],
    $3::text[],
    $4::text[],
    $5::integer[],
    $6::text[]
) AS input_events(user_id, standing_prediction_id, rule_code, points, explanation)
ON CONFLICT (pool_id, standing_prediction_id, rule_code) WHERE standing_prediction_id IS NOT NULL DO UPDATE SET
    user_id = EXCLUDED.user_id,
    points = EXCLUDED.points,
    explanation = EXCLUDED.explanation,
    created_at = EXCLUDED.created_at
`

const upsertGlobalPointEventsQuery = `
INSERT INTO point_events (
    pool_id,
    user_id,
    prediction_id,
    standing_prediction_id,
    global_prediction_id,
    rule_code,
    points,
    explanation,
    created_at
)
SELECT
    $1::uuid,
    input_events.user_id::uuid,
    NULL,
    NULL,
    input_events.global_prediction_id::uuid,
    input_events.rule_code,
    input_events.points,
    input_events.explanation,
    $7
FROM unnest(
    $2::text[],
    $3::text[],
    $4::text[],
    $5::integer[],
    $6::text[]
) AS input_events(user_id, global_prediction_id, rule_code, points, explanation)
ON CONFLICT (pool_id, global_prediction_id, rule_code) WHERE global_prediction_id IS NOT NULL DO UPDATE SET
    user_id = EXCLUDED.user_id,
    points = EXCLUDED.points,
    explanation = EXCLUDED.explanation,
    created_at = EXCLUDED.created_at
`

const upsertStandingPredictionQuery = `
INSERT INTO standing_predictions (
    pool_id,
    user_id,
    group_id,
    team_ids,
    created_at,
    updated_at
)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (pool_id, user_id, group_id) DO UPDATE
SET
    team_ids = EXCLUDED.team_ids,
    updated_at = EXCLUDED.updated_at
RETURNING` + standingPredictionRowFields + `
`

const standingPredictionsByPoolUserQuery = `
SELECT
    id::text,
    pool_id::text,
    user_id::text,
    group_id,
    team_ids,
    created_at,
    updated_at
FROM standing_predictions
WHERE pool_id = $1 AND user_id = $2
ORDER BY group_id
`

const standingPredictionsByPoolGroupQuery = `
SELECT
    id::text,
    pool_id::text,
    user_id::text,
    group_id,
    team_ids,
    created_at,
    updated_at
FROM standing_predictions
WHERE pool_id = $1 AND group_id = $2
ORDER BY user_id, id
`
