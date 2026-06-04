package postgres

import (
	"context"
	"database/sql"
	"errors"
	"slices"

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

func (r PredictionRepository) Upsert(ctx context.Context, prediction domain.Prediction) (domain.Prediction, error) {
	savedPrediction, err := scanPrediction(r.db.QueryRow(ctx, upsertPredictionQuery,
		prediction.PoolID,
		prediction.UserID,
		prediction.MatchID,
		prediction.HomeScore,
		prediction.AwayScore,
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

func (r PredictionRepository) SaveMatchResultWithPointEvents(ctx context.Context, poolID string, result domain.MatchResult, recordedBy string, events []domain.PointEvent) (domain.MatchResult, error) {
	userIDs, predictionIDs, ruleCodes, points, explanations := splitPointEvents(events)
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
	if len(events) > 0 {
		_, err := tx.Exec(ctx, upsertPointEventsQuery,
			poolID,
			userIDs,
			predictionIDs,
			ruleCodes,
			points,
			explanations,
			result.RecordedAt,
		)
		if err != nil {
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
	err := row.Scan(
		&prediction.ID,
		&prediction.PoolID,
		&prediction.UserID,
		&prediction.MatchID,
		&prediction.HomeScore,
		&prediction.AwayScore,
		&prediction.CreatedAt,
		&prediction.UpdatedAt,
	)
	if err != nil {
		return domain.Prediction{}, err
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
	err := row.Scan(
		&total.UserID,
		&total.Points,
		&total.EventCount,
	)
	if err != nil {
		return domain.UserPointTotal{}, err
	}

	return total, nil
}

func scanPointEventDetail(row Row) (domain.PointEventDetail, error) {
	var detail domain.PointEventDetail
	var predictionID sql.NullString
	var matchID sql.NullString
	var matchNumber sql.NullInt64
	err := row.Scan(
		&detail.PoolID,
		&detail.UserID,
		&predictionID,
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
	var matchNumber sql.NullInt64
	var homeTeamID sql.NullString
	var homeTeamName sql.NullString
	var homeTeamShortName sql.NullString
	var homeTeamCountryCode sql.NullString
	var awayTeamID sql.NullString
	var awayTeamName sql.NullString
	var awayTeamShortName sql.NullString
	var awayTeamCountryCode sql.NullString
	var homeSlot sql.NullString
	var awaySlot sql.NullString
	var startsAt sql.NullTime
	var venue sql.NullString

	err := row.Scan(
		&match.ID,
		&match.TournamentID,
		&match.StageID,
		&groupID,
		&groupName,
		&matchNumber,
		&homeTeamID,
		&homeTeamName,
		&homeTeamShortName,
		&homeTeamCountryCode,
		&awayTeamID,
		&awayTeamName,
		&awayTeamShortName,
		&awayTeamCountryCode,
		&homeSlot,
		&awaySlot,
		&startsAt,
		&venue,
		&match.Status,
	)
	if err != nil {
		return domain.Match{}, err
	}

	match.GroupID = stringValue(groupID)
	match.GroupName = stringValue(groupName)
	match.MatchNumber = intValue(matchNumber)
	match.HomeTeam = teamValue(homeTeamID, homeTeamName, homeTeamShortName, homeTeamCountryCode)
	match.AwayTeam = teamValue(awayTeamID, awayTeamName, awayTeamShortName, awayTeamCountryCode)
	match.HomeSlot = stringValue(homeSlot)
	match.AwaySlot = stringValue(awaySlot)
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

func splitPointEvents(events []domain.PointEvent) ([]string, []string, []string, []int, []string) {
	userIDs := make([]string, 0, len(events))
	predictionIDs := make([]string, 0, len(events))
	ruleCodes := make([]string, 0, len(events))
	points := make([]int, 0, len(events))
	explanations := make([]string, 0, len(events))
	for _, event := range events {
		userIDs = append(userIDs, event.UserID)
		predictionIDs = append(predictionIDs, event.PredictionID)
		ruleCodes = append(ruleCodes, event.RuleCode)
		points = append(points, event.Points)
		explanations = append(explanations, event.Explanation)
	}

	return userIDs, predictionIDs, ruleCodes, points, explanations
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

const predictionMatchByIDQuery = `
SELECT
    m.id::text,
    m.tournament_id::text,
    m.stage_id::text,
    m.group_id::text,
    g.name,
    m.match_number,
    ht.id::text,
    ht.name,
    ht.short_name,
    ht.country_code,
    at.id::text,
    at.name,
    at.short_name,
    at.country_code,
    m.home_slot,
    m.away_slot,
    m.starts_at,
    m.venue,
    m.status
FROM matches m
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
    m.group_id::text,
    g.name,
    m.match_number,
    ht.id::text,
    ht.name,
    ht.short_name,
    ht.country_code,
    at.id::text,
    at.name,
    at.short_name,
    at.country_code,
    m.home_slot,
    m.away_slot,
    m.starts_at,
    m.venue,
    m.status
FROM matches m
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

const upsertPredictionQuery = `
INSERT INTO predictions (
    pool_id,
    user_id,
    match_id,
    home_score,
    away_score,
    created_at,
    updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (pool_id, user_id, match_id) DO UPDATE
SET
    home_score = EXCLUDED.home_score,
    away_score = EXCLUDED.away_score,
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
    COUNT(*)::int
FROM point_events
WHERE pool_id = $1
GROUP BY user_id
ORDER BY COALESCE(SUM(points), 0) DESC, user_id
`

const pointEventDetailsByPoolUserQuery = `
SELECT
    pe.pool_id::text,
    pe.user_id::text,
    pe.prediction_id::text,
    p.match_id::text,
    m.match_number,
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

const upsertPointEventsQuery = `
INSERT INTO point_events (
    pool_id,
    user_id,
    prediction_id,
    rule_code,
    points,
    explanation,
    created_at
)
SELECT
    $1::uuid,
    input_events.user_id::uuid,
    input_events.prediction_id::uuid,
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
