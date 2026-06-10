package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"pollavar-back/internal/core/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type PoolQueryer interface {
	Queryer
	AuthQueryer
	Begin(ctx context.Context) (PredictionTransaction, error)
}

type PoolRepository struct {
	db PoolQueryer
}

func NewPoolRepository(db PoolQueryer) PoolRepository {
	return PoolRepository{db: db}
}

func (r PoolRepository) Create(ctx context.Context, pool domain.Pool, owner domain.PoolParticipant) (domain.Pool, error) {
	theme := normalizedPoolTheme(pool)
	prizePoolPercentage := pool.PrizePoolPercentage
	if prizePoolPercentage <= 0 {
		prizePoolPercentage = domain.DefaultPrizePoolPercentage
	}
	scoringRuleCodes, scoringRulePoints, scoringRuleEnabled := splitScoringRules(pool.ScoringRules)
	createdPool, err := scanPool(r.db.QueryRow(ctx, createPoolQuery,
		pool.TournamentID,
		pool.Name,
		nullableString(pool.Description),
		pool.InviteCode,
		pool.EntryFeeCents,
		pool.Currency,
		nullableString(pool.CollectionResponsibleUserID),
		pool.PredictionCloseHoursBefore,
		nullableString(pool.CreatedBy),
		pool.CreatedAt,
		pool.UpdatedAt,
		owner.UserID,
		string(owner.Role),
		string(owner.PaymentStatus),
		owner.PrizeEligible,
		owner.JoinedAt,
		theme.DisplayName,
		nullableString(theme.LogoURL),
		nullableString(theme.BannerURL),
		nullableString(theme.MascotURL),
		theme.PrimaryColor,
		theme.SecondaryColor,
		theme.AccentColor,
		theme.CreatedAt,
		theme.UpdatedAt,
		scoringRuleCodes,
		scoringRulePoints,
		scoringRuleEnabled,
		prizePoolPercentage,
	))
	if err != nil {
		return domain.Pool{}, mapCreatePoolError(err)
	}

	createdPool.CurrentUserRole = owner.Role
	createdPool.CurrentUserID = owner.UserID
	return createdPool, nil
}

func (r PoolRepository) ListByUser(ctx context.Context, userID string) ([]domain.Pool, error) {
	rows, err := r.db.Query(ctx, listPoolsByUserQuery, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	pools, err := scanPools(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return pools, nil
}

func (r PoolRepository) GetByIDForUser(ctx context.Context, id string, userID string) (domain.Pool, error) {
	rows, err := r.db.Query(ctx, poolByIDForUserQuery, strings.TrimSpace(id), userID)
	if err != nil {
		return domain.Pool{}, err
	}
	defer rows.Close()

	pools, err := scanPools(rows)
	if err != nil {
		return domain.Pool{}, err
	}
	if err := rows.Err(); err != nil {
		return domain.Pool{}, err
	}
	if len(pools) == 0 {
		return domain.Pool{}, domain.ErrPoolNotFound
	}

	return pools[0], nil
}

func (r PoolRepository) CreateJoinRequestByInviteCode(ctx context.Context, inviteCode string, userID string, requestedAt time.Time) (domain.PoolJoinRequest, error) {
	request, err := scanPoolJoinRequest(r.db.QueryRow(ctx, createJoinRequestByInviteCodeQuery,
		strings.ToUpper(strings.TrimSpace(inviteCode)),
		strings.TrimSpace(userID),
		requestedAt,
	))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.PoolJoinRequest{}, domain.ErrPoolNotFound
		}

		return domain.PoolJoinRequest{}, err
	}

	return request, nil
}

func (r PoolRepository) ListJoinRequests(ctx context.Context, poolID string) ([]domain.PoolJoinRequest, error) {
	rows, err := r.db.Query(ctx, listJoinRequestsQuery, strings.TrimSpace(poolID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	requests, err := scanPoolJoinRequests(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return requests, nil
}

func (r PoolRepository) ApproveJoinRequest(ctx context.Context, poolID string, requestID string, actorID string, reviewedAt time.Time) (domain.PoolJoinRequest, error) {
	request, err := scanPoolJoinRequest(r.db.QueryRow(ctx, approveJoinRequestQuery,
		strings.TrimSpace(poolID),
		strings.TrimSpace(requestID),
		strings.TrimSpace(actorID),
		reviewedAt,
		string(domain.PoolParticipantRoleParticipant),
		string(domain.PaymentStatusConfirmed),
		true,
		string(domain.PaymentStatusConfirmed),
	))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.PoolJoinRequest{}, domain.ErrPoolNotFound
		}
		return domain.PoolJoinRequest{}, err
	}
	return request, nil
}

func (r PoolRepository) RejectJoinRequest(ctx context.Context, poolID string, requestID string, actorID string, reviewedAt time.Time) (domain.PoolJoinRequest, error) {
	request, err := scanPoolJoinRequest(r.db.QueryRow(ctx, rejectJoinRequestQuery,
		strings.TrimSpace(poolID),
		strings.TrimSpace(requestID),
		strings.TrimSpace(actorID),
		reviewedAt,
	))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.PoolJoinRequest{}, domain.ErrPoolNotFound
		}
		return domain.PoolJoinRequest{}, err
	}
	return request, nil
}

func (r PoolRepository) ListScoringRules(ctx context.Context, poolID string) ([]domain.ScoringRule, error) {
	rows, err := r.db.Query(ctx, listScoringRulesQuery, strings.TrimSpace(poolID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	rules, err := scanScoringRules(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return rules, nil
}

func (r PoolRepository) ReplaceScoringRules(ctx context.Context, poolID string, rules []domain.ScoringRule) ([]domain.ScoringRule, error) {
	codes, points, enabled := splitScoringRules(rules)
	rows, err := r.db.Query(ctx, replaceScoringRulesQuery, strings.TrimSpace(poolID), codes, points, enabled)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	updatedRules, err := scanScoringRules(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return updatedRules, nil
}

func (r PoolRepository) UpdatePredictionSettings(ctx context.Context, poolID string, predictionMode domain.PredictionMode, matchResultScoringMode domain.MatchResultScoringMode, updatedAt time.Time) error {
	var updatedID string
	err := r.db.QueryRow(ctx, updatePredictionSettingsQuery,
		strings.TrimSpace(poolID),
		string(predictionMode),
		string(matchResultScoringMode),
		updatedAt,
	).Scan(&updatedID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrPoolNotFound
		}
		return err
	}

	return nil
}

func (r PoolRepository) UpdateRankingTiePolicy(ctx context.Context, poolID string, policy string, updatedAt time.Time) error {
	var updatedID string
	err := r.db.QueryRow(ctx, updateRankingTiePolicyQuery, strings.TrimSpace(poolID), policy, updatedAt).Scan(&updatedID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrPoolNotFound
		}
		return err
	}
	return nil
}

func (r PoolRepository) UpdatePrizePoolPercentage(ctx context.Context, poolID string, percentage float64, updatedAt time.Time) error {
	var updatedID string
	err := r.db.QueryRow(ctx, updatePrizePoolPercentageQuery, strings.TrimSpace(poolID), percentage, updatedAt).Scan(&updatedID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrPoolNotFound
		}
		return err
	}
	return nil
}

func (r PoolRepository) ListRankingTiebreakers(ctx context.Context, poolID string) ([]domain.RankingTiebreaker, error) {
	rows, err := r.db.Query(ctx, listRankingTiebreakersQuery, strings.TrimSpace(poolID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tiebreakers, err := scanRankingTiebreakers(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tiebreakers, nil
}

func (r PoolRepository) ReplaceRankingTiebreakers(ctx context.Context, poolID string, tiebreakers []domain.RankingTiebreaker) ([]domain.RankingTiebreaker, error) {
	normalizedPoolID := strings.TrimSpace(poolID)
	codes := make([]string, 0, len(tiebreakers))
	priorities := make([]int, 0, len(tiebreakers))
	enabled := make([]bool, 0, len(tiebreakers))
	updatedAt := time.Now().UTC()
	for _, tiebreaker := range tiebreakers {
		codes = append(codes, tiebreaker.Code)
		priorities = append(priorities, tiebreaker.Priority)
		enabled = append(enabled, tiebreaker.Enabled)
		if !tiebreaker.UpdatedAt.IsZero() {
			updatedAt = tiebreaker.UpdatedAt
		}
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, deleteRankingTiebreakersQuery, normalizedPoolID); err != nil {
		return nil, err
	}

	rows, err := tx.Query(ctx, insertRankingTiebreakersQuery, normalizedPoolID, codes, priorities, enabled, updatedAt)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	updated, err := scanRankingTiebreakers(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return updated, nil
}

func (r PoolRepository) ListRankingManualTiebreakers(ctx context.Context, poolID string) ([]domain.RankingManualTiebreaker, error) {
	rows, err := r.db.Query(ctx, listRankingManualTiebreakersQuery, strings.TrimSpace(poolID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	decisions, err := scanRankingManualTiebreakers(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return decisions, nil
}

func (r PoolRepository) ReplaceRankingManualTiebreakers(ctx context.Context, poolID string, decisions []domain.RankingManualTiebreaker, audit domain.RankingManualTiebreakerAuditLog) ([]domain.RankingManualTiebreaker, error) {
	normalizedPoolID := strings.TrimSpace(poolID)
	userIDs := make([]string, 0, len(decisions))
	priorities := make([]int, 0, len(decisions))
	updatedBy := strings.TrimSpace(audit.ActorID)
	reason := strings.TrimSpace(audit.Reason)
	updatedAt := time.Now().UTC()
	for _, decision := range decisions {
		userIDs = append(userIDs, decision.UserID)
		priorities = append(priorities, decision.Priority)
		if !decision.UpdatedAt.IsZero() {
			updatedAt = decision.UpdatedAt
		}
	}

	previousJSON, err := json.Marshal(audit.Previous)
	if err != nil {
		return nil, err
	}
	currentJSON, err := json.Marshal(decisions)
	if err != nil {
		return nil, err
	}
	metadataJSON, err := json.Marshal(map[string]any{
		"pool_id":  normalizedPoolID,
		"reason":   reason,
		"previous": json.RawMessage(previousJSON),
		"current":  json.RawMessage(currentJSON),
	})
	if err != nil {
		return nil, err
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx, replaceRankingManualTiebreakersQuery, normalizedPoolID, userIDs, priorities, reason, updatedBy, updatedAt)
	if err != nil {
		return nil, err
	}
	updated, err := scanRankingManualTiebreakers(rows)
	rows.Close()
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if _, err := tx.Exec(ctx, insertRankingManualTiebreakerAuditLogQuery, normalizedPoolID, updatedBy, reason, metadataJSON); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return updated, nil
}

func (r PoolRepository) ListRankingManualTiebreakerAuditLogs(ctx context.Context, poolID string) ([]domain.RankingManualTiebreakerAuditLog, error) {
	rows, err := r.db.Query(ctx, listRankingManualTiebreakerAuditLogsQuery, strings.TrimSpace(poolID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	logs := make([]domain.RankingManualTiebreakerAuditLog, 0)
	for rows.Next() {
		var log domain.RankingManualTiebreakerAuditLog
		var metadata []byte
		if err := rows.Scan(&log.ID, &log.PoolID, &log.ActorID, &log.Reason, &metadata, &log.CreatedAt); err != nil {
			return nil, err
		}
		var payload struct {
			Previous []domain.RankingManualTiebreaker `json:"previous"`
			Current  []domain.RankingManualTiebreaker `json:"current"`
		}
		if len(metadata) > 0 {
			if err := json.Unmarshal(metadata, &payload); err != nil {
				return nil, err
			}
		}
		log.Previous = payload.Previous
		log.Current = payload.Current
		logs = append(logs, log)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return logs, nil
}

func (r PoolRepository) ListPredictionSettingsOverrides(ctx context.Context, poolID string) ([]domain.PredictionSettingsOverride, error) {
	rows, err := r.db.Query(ctx, listPredictionSettingsOverridesQuery, strings.TrimSpace(poolID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	overrides, err := scanPredictionSettingsOverrides(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return overrides, nil
}

func (r PoolRepository) ReplacePredictionSettingsOverrides(ctx context.Context, poolID string, overrides []domain.PredictionSettingsOverride) ([]domain.PredictionSettingsOverride, error) {
	scopeTypes, stageIDs, matchIDs, predictionModes, scoringModes, underdogEnabled, underdogPoints, createdAt, updatedAt := splitPredictionSettingsOverrides(overrides)
	rows, err := r.db.Query(ctx, replacePredictionSettingsOverridesQuery,
		strings.TrimSpace(poolID),
		scopeTypes,
		stageIDs,
		matchIDs,
		predictionModes,
		scoringModes,
		underdogEnabled,
		underdogPoints,
		createdAt,
		updatedAt,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	savedOverrides, err := scanPredictionSettingsOverrides(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return savedOverrides, nil
}

func (r PoolRepository) UpdateTheme(ctx context.Context, poolID string, theme domain.PoolTheme) error {
	normalizedTheme := normalizedPoolTheme(domain.Pool{
		ID:        strings.TrimSpace(poolID),
		Name:      theme.DisplayName,
		CreatedAt: theme.CreatedAt,
		UpdatedAt: theme.UpdatedAt,
		Theme:     theme,
	})
	var updatedID string
	err := r.db.QueryRow(ctx, updateThemeQuery,
		strings.TrimSpace(poolID),
		normalizedTheme.DisplayName,
		nullableString(normalizedTheme.LogoURL),
		nullableString(normalizedTheme.BannerURL),
		nullableString(normalizedTheme.MascotURL),
		normalizedTheme.PrimaryColor,
		normalizedTheme.SecondaryColor,
		normalizedTheme.AccentColor,
		normalizedTheme.CreatedAt,
		normalizedTheme.UpdatedAt,
	).Scan(&updatedID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrPoolNotFound
		}
		return err
	}

	return nil
}

func (r PoolRepository) ListPrizeRules(ctx context.Context, poolID string) ([]domain.PrizeRule, error) {
	rows, err := r.db.Query(ctx, listPrizeRulesQuery, strings.TrimSpace(poolID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	rules, err := scanPrizeRules(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return rules, nil
}

func (r PoolRepository) ReplacePrizeRules(ctx context.Context, poolID string, rules []domain.PrizeRule) ([]domain.PrizeRule, error) {
	normalizedPoolID := strings.TrimSpace(poolID)
	positions, percentages, descriptions, currency := splitPrizeRules(rules)
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, deletePrizeRulesQuery, normalizedPoolID); err != nil {
		return nil, err
	}

	rows, err := tx.Query(ctx, insertPrizeRulesQuery, normalizedPoolID, currency, positions, percentages, descriptions)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	updatedRules, err := scanPrizeRules(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return updatedRules, nil
}

func (r PoolRepository) ReplacePrizeConfiguration(ctx context.Context, poolID string, percentage float64, rules []domain.PrizeRule, updatedAt time.Time) ([]domain.PrizeRule, error) {
	normalizedPoolID := strings.TrimSpace(poolID)
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var updatedID string
	if err := tx.QueryRow(ctx, updatePrizePoolPercentageQuery, normalizedPoolID, percentage, updatedAt).Scan(&updatedID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrPoolNotFound
		}
		return nil, err
	}

	positions, percentages, descriptions, currency := splitPrizeRules(rules)
	if _, err := tx.Exec(ctx, deletePrizeRulesQuery, normalizedPoolID); err != nil {
		return nil, err
	}

	rows, err := tx.Query(ctx, insertPrizeRulesQuery, normalizedPoolID, currency, positions, percentages, descriptions)
	if err != nil {
		return nil, err
	}
	updatedRules, err := scanPrizeRules(rows)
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

	return updatedRules, nil
}

func (r PoolRepository) ListPayments(ctx context.Context, poolID string) ([]domain.Payment, error) {
	rows, err := r.db.Query(ctx, listPaymentsQuery, strings.TrimSpace(poolID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	payments, err := scanPayments(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return payments, nil
}

func (r PoolRepository) UpsertPayment(ctx context.Context, payment domain.Payment) (domain.Payment, error) {
	savedPayment, err := scanPayment(r.db.QueryRow(ctx, upsertPaymentQuery,
		strings.TrimSpace(payment.PoolID),
		strings.TrimSpace(payment.UserID),
		payment.AmountCents,
		payment.Currency,
		string(payment.Method),
		string(payment.Status),
		nullableString(payment.Reference),
		nullableString(payment.ConfirmedBy),
		payment.ConfirmedAt,
		payment.CreatedAt,
		payment.UpdatedAt,
	))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Payment{}, domain.ErrUserNotFound
		}
		return domain.Payment{}, err
	}

	return savedPayment, nil
}

func scanPools(rows Rows) ([]domain.Pool, error) {
	pools := make([]domain.Pool, 0)
	poolIndexes := make(map[string]int)
	for rows.Next() {
		pool, err := scanPool(rows)
		if err != nil {
			return nil, err
		}
		if existingIndex, exists := poolIndexes[pool.ID]; exists {
			pools[existingIndex].Participants = append(pools[existingIndex].Participants, pool.Participants...)
			continue
		}
		poolIndexes[pool.ID] = len(pools)
		pools = append(pools, pool)
	}

	return pools, nil
}

func scanPool(row Row) (domain.Pool, error) {
	var pool domain.Pool
	var participant domain.PoolParticipant
	var participantRole string
	var paymentStatus string
	var currentUserRole string
	var currentUserID string
	var predictionMode string
	var matchResultScoringMode string
	var rankingTiePolicy string

	err := row.Scan(
		&pool.ID,
		&pool.TournamentID,
		&pool.Name,
		&pool.Description,
		&pool.InviteCode,
		&pool.EntryFeeCents,
		&pool.Currency,
		&pool.CollectionResponsibleUserID,
		&pool.PredictionCloseHoursBefore,
		&predictionMode,
		&matchResultScoringMode,
		&rankingTiePolicy,
		&pool.PrizePoolPercentage,
		&pool.CreatedBy,
		&pool.CreatedAt,
		&pool.UpdatedAt,
		&participant.ID,
		&participant.PoolID,
		&participant.UserID,
		&participant.UserName,
		&participant.Username,
		&participantRole,
		&paymentStatus,
		&participant.PrizeEligible,
		&participant.JoinedAt,
		&currentUserID,
		&currentUserRole,
		&pool.Theme.ID,
		&pool.Theme.PoolID,
		&pool.Theme.DisplayName,
		&pool.Theme.LogoURL,
		&pool.Theme.BannerURL,
		&pool.Theme.MascotURL,
		&pool.Theme.PrimaryColor,
		&pool.Theme.SecondaryColor,
		&pool.Theme.AccentColor,
		&pool.Theme.CreatedAt,
		&pool.Theme.UpdatedAt,
	)
	if err != nil {
		return domain.Pool{}, err
	}

	participant.Role = domain.PoolParticipantRole(participantRole)
	participant.PaymentStatus = domain.PaymentStatus(paymentStatus)
	pool.CurrentUserID = currentUserID
	pool.CurrentUserRole = domain.PoolParticipantRole(currentUserRole)
	pool.PredictionMode = domain.PredictionMode(predictionMode)
	pool.MatchResultScoringMode = domain.MatchResultScoringMode(matchResultScoringMode)
	pool.RankingTiePolicy = rankingTiePolicy
	pool.Participants = []domain.PoolParticipant{participant}

	return pool, nil
}

func scanScoringRules(rows Rows) ([]domain.ScoringRule, error) {
	rules := make([]domain.ScoringRule, 0)
	for rows.Next() {
		var rule domain.ScoringRule
		if err := rows.Scan(&rule.Code, &rule.Points, &rule.Enabled); err != nil {
			return nil, err
		}
		rules = append(rules, rule)
	}

	return rules, nil
}

func scanRankingTiebreakers(rows Rows) ([]domain.RankingTiebreaker, error) {
	tiebreakers := make([]domain.RankingTiebreaker, 0)
	for rows.Next() {
		var tiebreaker domain.RankingTiebreaker
		if err := rows.Scan(
			&tiebreaker.ID,
			&tiebreaker.PoolID,
			&tiebreaker.Code,
			&tiebreaker.Priority,
			&tiebreaker.Enabled,
			&tiebreaker.CreatedAt,
			&tiebreaker.UpdatedAt,
		); err != nil {
			return nil, err
		}
		tiebreakers = append(tiebreakers, tiebreaker)
	}

	return tiebreakers, nil
}

func scanRankingManualTiebreakers(rows Rows) ([]domain.RankingManualTiebreaker, error) {
	decisions := make([]domain.RankingManualTiebreaker, 0)
	for rows.Next() {
		var decision domain.RankingManualTiebreaker
		if err := rows.Scan(
			&decision.ID,
			&decision.PoolID,
			&decision.UserID,
			&decision.Priority,
			&decision.Reason,
			&decision.UpdatedBy,
			&decision.CreatedAt,
			&decision.UpdatedAt,
		); err != nil {
			return nil, err
		}
		decisions = append(decisions, decision)
	}
	return decisions, nil
}

func scanPredictionSettingsOverrides(rows Rows) ([]domain.PredictionSettingsOverride, error) {
	overrides := make([]domain.PredictionSettingsOverride, 0)
	for rows.Next() {
		override, err := scanPredictionSettingsOverride(rows)
		if err != nil {
			return nil, err
		}
		overrides = append(overrides, override)
	}

	return overrides, nil
}

func scanPredictionSettingsOverride(row Row) (domain.PredictionSettingsOverride, error) {
	var override domain.PredictionSettingsOverride
	var scopeType string
	var stageID sql.NullString
	var matchID sql.NullString
	var predictionMode sql.NullString
	var scoringMode sql.NullString
	var underdogEnabled sql.NullBool
	var underdogPoints sql.NullInt64

	if err := row.Scan(
		&override.ID,
		&override.PoolID,
		&scopeType,
		&stageID,
		&matchID,
		&predictionMode,
		&scoringMode,
		&underdogEnabled,
		&underdogPoints,
		&override.CreatedAt,
		&override.UpdatedAt,
	); err != nil {
		return domain.PredictionSettingsOverride{}, err
	}

	override.ScopeType = domain.PredictionSettingsOverrideScope(scopeType)
	override.StageID = stringFromSQLNull(stageID)
	override.MatchID = stringFromSQLNull(matchID)
	if predictionMode.Valid {
		mode := domain.PredictionMode(predictionMode.String)
		override.PredictionMode = &mode
	}
	if scoringMode.Valid {
		mode := domain.MatchResultScoringMode(scoringMode.String)
		override.MatchResultScoringMode = &mode
	}
	if underdogEnabled.Valid {
		enabled := underdogEnabled.Bool
		override.UnderdogBonusEnabled = &enabled
	}
	if underdogPoints.Valid {
		points := int(underdogPoints.Int64)
		override.UnderdogBonusPoints = &points
	}

	return override, nil
}

func scanPayments(rows Rows) ([]domain.Payment, error) {
	payments := make([]domain.Payment, 0)
	for rows.Next() {
		payment, err := scanPayment(rows)
		if err != nil {
			return nil, err
		}
		payments = append(payments, payment)
	}

	return payments, nil
}

func scanPayment(row Row) (domain.Payment, error) {
	var payment domain.Payment
	var method string
	var status string
	if err := row.Scan(
		&payment.ID,
		&payment.PoolID,
		&payment.UserID,
		&payment.AmountCents,
		&payment.Currency,
		&method,
		&status,
		&payment.Reference,
		&payment.ConfirmedBy,
		&payment.ConfirmedAt,
		&payment.CreatedAt,
		&payment.UpdatedAt,
	); err != nil {
		return domain.Payment{}, err
	}

	payment.Method = domain.PaymentMethod(method)
	payment.Status = domain.PaymentStatus(status)
	return payment, nil
}

func scanPrizeRules(rows Rows) ([]domain.PrizeRule, error) {
	rules := make([]domain.PrizeRule, 0)
	for rows.Next() {
		var rule domain.PrizeRule
		if err := rows.Scan(
			&rule.ID,
			&rule.PoolID,
			&rule.Type,
			&rule.Position,
			&rule.Percentage,
			&rule.FixedAmountCents,
			&rule.Currency,
			&rule.Description,
			&rule.CreatedAt,
		); err != nil {
			return nil, err
		}
		rules = append(rules, rule)
	}

	return rules, nil
}

func nullableString(value string) any {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil
	}

	return trimmed
}

func normalizedPoolTheme(pool domain.Pool) domain.PoolTheme {
	theme := pool.Theme
	theme.DisplayName = strings.TrimSpace(theme.DisplayName)
	if theme.DisplayName == "" {
		theme.DisplayName = pool.Name
	}
	theme.LogoURL = strings.TrimSpace(theme.LogoURL)
	theme.BannerURL = strings.TrimSpace(theme.BannerURL)
	theme.MascotURL = strings.TrimSpace(theme.MascotURL)
	theme.PrimaryColor = defaultString(strings.TrimSpace(theme.PrimaryColor), "#0F766E")
	theme.SecondaryColor = defaultString(strings.TrimSpace(theme.SecondaryColor), "#111827")
	theme.AccentColor = defaultString(strings.TrimSpace(theme.AccentColor), "#F59E0B")
	if theme.CreatedAt.IsZero() {
		theme.CreatedAt = pool.CreatedAt
	}
	if theme.UpdatedAt.IsZero() {
		theme.UpdatedAt = pool.UpdatedAt
	}

	return theme
}

func splitScoringRules(rules []domain.ScoringRule) ([]string, []int, []bool) {
	codes := make([]string, 0, len(rules))
	points := make([]int, 0, len(rules))
	enabled := make([]bool, 0, len(rules))
	for _, rule := range rules {
		codes = append(codes, strings.TrimSpace(rule.Code))
		points = append(points, rule.Points)
		enabled = append(enabled, rule.Enabled)
	}

	return codes, points, enabled
}

func splitPrizeRules(rules []domain.PrizeRule) ([]int, []float64, []string, string) {
	positions := make([]int, 0, len(rules))
	percentages := make([]float64, 0, len(rules))
	descriptions := make([]string, 0, len(rules))
	currency := "COP"
	for _, rule := range rules {
		positions = append(positions, rule.Position)
		percentages = append(percentages, rule.Percentage)
		descriptions = append(descriptions, strings.TrimSpace(rule.Description))
		if strings.TrimSpace(rule.Currency) != "" {
			currency = strings.ToUpper(strings.TrimSpace(rule.Currency))
		}
	}

	return positions, percentages, descriptions, currency
}

func splitPredictionSettingsOverrides(overrides []domain.PredictionSettingsOverride) ([]string, []string, []string, []string, []string, []string, []string, []time.Time, []time.Time) {
	scopeTypes := make([]string, 0, len(overrides))
	stageIDs := make([]string, 0, len(overrides))
	matchIDs := make([]string, 0, len(overrides))
	predictionModes := make([]string, 0, len(overrides))
	scoringModes := make([]string, 0, len(overrides))
	underdogEnabled := make([]string, 0, len(overrides))
	underdogPoints := make([]string, 0, len(overrides))
	createdAt := make([]time.Time, 0, len(overrides))
	updatedAt := make([]time.Time, 0, len(overrides))

	for _, override := range overrides {
		scopeTypes = append(scopeTypes, string(override.ScopeType))
		stageIDs = append(stageIDs, strings.TrimSpace(override.StageID))
		matchIDs = append(matchIDs, strings.TrimSpace(override.MatchID))
		predictionModes = append(predictionModes, predictionModeOverrideDBValue(override.PredictionMode))
		scoringModes = append(scoringModes, matchResultScoringModeOverrideDBValue(override.MatchResultScoringMode))
		underdogEnabled = append(underdogEnabled, boolOverrideDBValue(override.UnderdogBonusEnabled))
		underdogPoints = append(underdogPoints, intOverrideDBValue(override.UnderdogBonusPoints))
		createdAt = append(createdAt, override.CreatedAt)
		updatedAt = append(updatedAt, override.UpdatedAt)
	}

	return scopeTypes, stageIDs, matchIDs, predictionModes, scoringModes, underdogEnabled, underdogPoints, createdAt, updatedAt
}

func predictionModeOverrideDBValue(value *domain.PredictionMode) string {
	if value == nil {
		return ""
	}
	return string(*value)
}

func matchResultScoringModeOverrideDBValue(value *domain.MatchResultScoringMode) string {
	if value == nil {
		return ""
	}
	return string(*value)
}

func boolOverrideDBValue(value *bool) string {
	if value == nil {
		return ""
	}
	if *value {
		return "true"
	}
	return "false"
}

func intOverrideDBValue(value *int) string {
	if value == nil {
		return ""
	}
	return strconv.Itoa(*value)
}

func stringFromSQLNull(value sql.NullString) string {
	if !value.Valid {
		return ""
	}
	return value.String
}

func defaultString(value string, fallback string) string {
	if value == "" {
		return fallback
	}

	return value
}

func mapCreatePoolError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return domain.ErrPoolInviteCodeAlreadyExists
	}

	return err
}

func scanPoolJoinRequest(row Row) (domain.PoolJoinRequest, error) {
	var request domain.PoolJoinRequest
	var reviewedAt sql.NullTime
	if err := row.Scan(
		&request.ID,
		&request.PoolID,
		&request.UserID,
		&request.UserName,
		&request.Username,
		&request.Status,
		&request.RequestedAt,
		&reviewedAt,
		&request.ReviewedByID,
	); err != nil {
		return domain.PoolJoinRequest{}, err
	}
	if reviewedAt.Valid {
		request.ReviewedAt = &reviewedAt.Time
	}
	return request, nil
}

func scanPoolJoinRequests(rows Rows) ([]domain.PoolJoinRequest, error) {
	requests := make([]domain.PoolJoinRequest, 0)
	for rows.Next() {
		request, err := scanPoolJoinRequest(rows)
		if err != nil {
			return nil, err
		}
		requests = append(requests, request)
	}
	return requests, nil
}

const poolRowFields = `
    p.id::text,
    p.tournament_id::text,
    p.name,
    COALESCE(p.description, ''),
    p.invite_code,
    p.entry_fee_cents,
    p.currency,
    COALESCE(p.collection_responsible_user_id::text, ''),
    p.prediction_close_hours_before,
    COALESCE(p.prediction_mode, 'score_with_outcome'),
    COALESCE(p.match_result_scoring_mode, 'exclusive'),
    COALESCE(p.ranking_tie_policy, 'split_equal'),
    COALESCE(p.prize_pool_percentage, 100),
    COALESCE(p.created_by::text, ''),
    p.created_at,
    p.updated_at,
    pp.id::text,
    pp.pool_id::text,
    pp.user_id::text,
    COALESCE(u.name, ''),
    COALESCE(u.username, ''),
    pp.role,
    pp.payment_status,
    pp.prize_eligible,
    pp.joined_at,
    viewer.user_id::text,
    viewer.role,
    COALESCE(pt.id::text, ''),
    COALESCE(pt.pool_id::text, p.id::text),
    COALESCE(pt.display_name, p.name),
    COALESCE(pt.logo_url, ''),
    COALESCE(pt.banner_url, ''),
    COALESCE(pt.mascot_url, ''),
    COALESCE(pt.primary_color, '#0F766E'),
    COALESCE(pt.secondary_color, '#111827'),
    COALESCE(pt.accent_color, '#F59E0B'),
    COALESCE(pt.created_at, p.created_at),
    COALESCE(pt.updated_at, p.updated_at)
`

const createPoolQuery = `
WITH created_pool AS (
    INSERT INTO pools (
        tournament_id,
        name,
        description,
        invite_code,
        entry_fee_cents,
        currency,
        collection_responsible_user_id,
        prediction_close_hours_before,
        created_by,
        created_at,
        updated_at,
        prize_pool_percentage
    )
    VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $29)
    RETURNING *
),
created_theme AS (
    INSERT INTO pool_themes (
        pool_id,
        display_name,
        logo_url,
        banner_url,
        mascot_url,
        primary_color,
        secondary_color,
        accent_color,
        created_at,
        updated_at
    )
    SELECT id, $17, $18, $19, $20, $21, $22, $23, $24, $25
    FROM created_pool
    RETURNING *
),
created_owner AS (
    INSERT INTO pool_participants (
        pool_id,
        user_id,
        role,
        payment_status,
        prize_eligible,
        joined_at
    )
    SELECT id, $12, $13, $14, $15, $16
    FROM created_pool
    RETURNING *
),
created_scoring_rules AS (
    INSERT INTO scoring_rules (
        pool_id,
        code,
        points,
        enabled
    )
    SELECT p.id, rule.code, rule.points, rule.enabled
    FROM created_pool p
    JOIN unnest($26::text[], $27::integer[], $28::boolean[]) AS rule(code, points, enabled) ON true
    RETURNING *
)
SELECT` + poolRowFields + `
FROM created_pool p
JOIN created_owner pp ON pp.pool_id = p.id
JOIN created_owner viewer ON viewer.pool_id = p.id AND viewer.user_id = pp.user_id
JOIN users u ON u.id = pp.user_id
LEFT JOIN created_theme pt ON pt.pool_id = p.id
`

const listPoolsByUserQuery = `
SELECT` + poolRowFields + `
FROM pools p
JOIN pool_participants pp ON pp.pool_id = p.id
JOIN pool_participants viewer ON viewer.pool_id = p.id AND viewer.user_id = $1
JOIN users u ON u.id = pp.user_id
LEFT JOIN pool_themes pt ON pt.pool_id = p.id
WHERE pp.user_id = $1
ORDER BY p.created_at DESC, p.name
`

const poolByIDForUserQuery = `
SELECT` + poolRowFields + `
FROM pools p
JOIN pool_participants viewer ON viewer.pool_id = p.id AND viewer.user_id = $2
JOIN pool_participants pp ON pp.pool_id = p.id
JOIN users u ON u.id = pp.user_id
LEFT JOIN pool_themes pt ON pt.pool_id = p.id
WHERE p.id = $1
ORDER BY pp.joined_at ASC
`

const createJoinRequestByInviteCodeQuery = `
WITH target_pool AS (
    SELECT id
    FROM pools
    WHERE invite_code = $1
),
existing_request AS (
    SELECT r.*
    FROM pool_join_requests r
    JOIN target_pool p ON p.id = r.pool_id
    WHERE r.user_id = $2
),
existing_participant AS (
    SELECT 1
    FROM pool_participants pp
    JOIN target_pool p ON p.id = pp.pool_id
    WHERE pp.user_id = $2
),
inserted_request AS (
    INSERT INTO pool_join_requests (
        pool_id,
        user_id,
        status,
        requested_at,
        reviewed_at,
        reviewed_by
    )
    SELECT
        target_pool.id,
        $2::uuid,
        CASE
            WHEN EXISTS (
                SELECT 1
                FROM pool_participants pp
                WHERE pp.pool_id = target_pool.id AND pp.user_id = $2
            ) THEN 'approved'
            ELSE 'pending'
        END,
        $3::timestamptz,
        CASE
            WHEN EXISTS (
                SELECT 1
                FROM pool_participants pp
                WHERE pp.pool_id = target_pool.id AND pp.user_id = $2
            ) THEN $3::timestamptz
            ELSE NULL
        END,
        CASE
            WHEN EXISTS (
                SELECT 1
                FROM pool_participants pp
                WHERE pp.pool_id = target_pool.id AND pp.user_id = $2
            ) THEN $2::uuid
            ELSE NULL
        END
    FROM target_pool
    WHERE NOT EXISTS (SELECT 1 FROM existing_request)
    RETURNING
        id,
        pool_id,
        user_id,
        status,
        requested_at,
        reviewed_at,
        reviewed_by
),
updated_request AS (
    UPDATE pool_join_requests r
    SET
        status = CASE
            WHEN r.status = 'approved' OR EXISTS (SELECT 1 FROM existing_participant) THEN 'approved'
            ELSE 'pending'
        END,
        requested_at = CASE
            WHEN r.status = 'approved' THEN r.requested_at
            ELSE $3::timestamptz
        END,
        reviewed_at = CASE
            WHEN r.status = 'approved' THEN r.reviewed_at
            WHEN EXISTS (SELECT 1 FROM existing_participant) THEN $3::timestamptz
            ELSE NULL
        END,
        reviewed_by = CASE
            WHEN r.status = 'approved' THEN r.reviewed_by
            WHEN EXISTS (SELECT 1 FROM existing_participant) THEN $2::uuid
            ELSE NULL
        END
    FROM target_pool
    WHERE r.pool_id = target_pool.id
      AND r.user_id = $2
      AND EXISTS (SELECT 1 FROM existing_request)
    RETURNING
        r.id,
        r.pool_id,
        r.user_id,
        r.status,
        r.requested_at,
        r.reviewed_at,
        r.reviewed_by
),
request_upsert AS (
    SELECT * FROM inserted_request
    UNION ALL
    SELECT * FROM updated_request
)
SELECT
    r.id,
    r.pool_id,
    r.user_id,
    u.name,
    u.username,
    r.status,
    r.requested_at,
    r.reviewed_at,
    COALESCE(r.reviewed_by::text, '')
FROM request_upsert r
JOIN users u ON u.id = r.user_id
`

const listJoinRequestsQuery = `
SELECT
    r.id,
    r.pool_id,
    r.user_id,
    u.name,
    u.username,
    r.status,
    r.requested_at,
    r.reviewed_at,
    COALESCE(r.reviewed_by::text, '')
FROM pool_join_requests r
JOIN users u ON u.id = r.user_id
WHERE r.pool_id = $1
ORDER BY
    CASE r.status
        WHEN 'pending' THEN 1
        WHEN 'approved' THEN 2
        ELSE 3
    END,
    r.requested_at DESC
`

const approveJoinRequestQuery = `
WITH target_pool AS (
    SELECT id, entry_fee_cents
    FROM pools
    WHERE id = $1
),
reviewed AS (
    UPDATE pool_join_requests
    SET status = 'approved',
        reviewed_at = $4,
        reviewed_by = $3
    WHERE pool_id = $1
      AND id = $2
      AND status = 'pending'
      AND EXISTS (SELECT 1 FROM target_pool)
      AND (
          (SELECT entry_fee_cents FROM target_pool) <= 0
          OR EXISTS (
              SELECT 1
              FROM payments p
              WHERE p.pool_id = pool_join_requests.pool_id
                AND p.user_id = pool_join_requests.user_id
                AND p.status = $8
          )
      )
    RETURNING *
),
participant AS (
    INSERT INTO pool_participants (
        pool_id,
        user_id,
        role,
        payment_status,
        prize_eligible,
        joined_at
    )
    SELECT pool_id, user_id, $5, $6, $7, $4
    FROM reviewed
    ON CONFLICT (pool_id, user_id) DO NOTHING
)
SELECT
    r.id,
    r.pool_id,
    r.user_id,
    u.name,
    u.username,
    r.status,
    r.requested_at,
    r.reviewed_at,
    COALESCE(r.reviewed_by::text, '')
FROM reviewed r
JOIN users u ON u.id = r.user_id
`

const rejectJoinRequestQuery = `
WITH reviewed AS (
    UPDATE pool_join_requests
    SET status = 'rejected',
        reviewed_at = $4,
        reviewed_by = $3
    WHERE pool_id = $1
      AND id = $2
      AND status = 'pending'
    RETURNING *
)
SELECT
    r.id,
    r.pool_id,
    r.user_id,
    u.name,
    u.username,
    r.status,
    r.requested_at,
    r.reviewed_at,
    COALESCE(r.reviewed_by::text, '')
FROM reviewed r
JOIN users u ON u.id = r.user_id
`

const listScoringRulesQuery = `
SELECT code, points, enabled
FROM scoring_rules
WHERE pool_id = $1
ORDER BY CASE code
    WHEN 'exact_score' THEN 1
    WHEN 'score_difference' THEN 2
    WHEN 'match_result' THEN 3
    WHEN 'group_position_exact' THEN 4
    ELSE 99
END, code
`

const replaceScoringRulesQuery = `
WITH inserted AS (
    INSERT INTO scoring_rules (
        pool_id,
        code,
        points,
        enabled
    )
    SELECT $1, rule.code, rule.points, rule.enabled
    FROM unnest($2::text[], $3::integer[], $4::boolean[]) AS rule(code, points, enabled)
    ON CONFLICT (pool_id, code) DO UPDATE SET
        points = EXCLUDED.points,
        enabled = EXCLUDED.enabled
    RETURNING code, points, enabled
)
SELECT code, points, enabled
FROM inserted
ORDER BY CASE code
    WHEN 'exact_score' THEN 1
    WHEN 'score_difference' THEN 2
    WHEN 'match_result' THEN 3
    WHEN 'group_position_exact' THEN 4
    ELSE 99
END, code
`

const updatePredictionSettingsQuery = `
UPDATE pools
SET
    prediction_mode = $2,
    match_result_scoring_mode = $3,
    updated_at = $4
WHERE id = $1
RETURNING id::text
`

const updateRankingTiePolicyQuery = `
UPDATE pools
SET
    ranking_tie_policy = $2::text,
    updated_at = $3::timestamptz
WHERE id = $1::uuid
RETURNING id::text
`

const updatePrizePoolPercentageQuery = `
UPDATE pools
SET
    prize_pool_percentage = $2::numeric,
    updated_at = $3::timestamptz
WHERE id = $1::uuid
RETURNING id::text
`

const listRankingTiebreakersQuery = `
SELECT
    id::text,
    pool_id::text,
    code,
    priority,
    enabled,
    created_at,
    updated_at
FROM pool_ranking_tiebreakers
WHERE pool_id = $1::uuid
ORDER BY priority ASC, code ASC
`

const deleteRankingTiebreakersQuery = `
DELETE FROM pool_ranking_tiebreakers
WHERE pool_id = $1::uuid
`

const insertRankingTiebreakersQuery = `
WITH inserted AS (
    INSERT INTO pool_ranking_tiebreakers (
        pool_id,
        code,
        priority,
        enabled,
        updated_at
    )
    SELECT $1::uuid, tiebreaker.code, tiebreaker.priority, tiebreaker.enabled, $5::timestamptz
    FROM unnest($2::text[], $3::integer[], $4::boolean[]) AS tiebreaker(code, priority, enabled)
    RETURNING id::text, pool_id::text, code, priority, enabled, created_at, updated_at
)
SELECT id, pool_id, code, priority, enabled, created_at, updated_at
FROM inserted
ORDER BY priority ASC, code ASC
`

const listRankingManualTiebreakersQuery = `
SELECT
    id::text,
    pool_id::text,
    user_id::text,
    priority,
    reason,
    updated_by::text,
    created_at,
    updated_at
FROM pool_ranking_manual_tiebreakers
WHERE pool_id = $1::uuid
ORDER BY priority ASC, user_id ASC
`

const replaceRankingManualTiebreakersQuery = `
WITH deleted AS (
    DELETE FROM pool_ranking_manual_tiebreakers
    WHERE pool_id = $1::uuid
),
inserted AS (
    INSERT INTO pool_ranking_manual_tiebreakers (
        pool_id,
        user_id,
        priority,
        reason,
        updated_by,
        updated_at
    )
    SELECT $1::uuid, decision.user_id::uuid, decision.priority, $4, $5::uuid, $6
    FROM unnest($2::text[], $3::integer[]) AS decision(user_id, priority)
    RETURNING id::text, pool_id::text, user_id::text, priority, reason, updated_by::text, created_at, updated_at
)
SELECT id, pool_id, user_id, priority, reason, updated_by, created_at, updated_at
FROM inserted
ORDER BY priority ASC, user_id ASC
`

const insertRankingManualTiebreakerAuditLogQuery = `
INSERT INTO audit_logs (
    pool_id,
    entity_type,
    entity_id,
    action,
    actor_user_id,
    reason,
    metadata
)
VALUES ($1::uuid, 'ranking_manual_tiebreaker', $1::uuid, 'ranking_manual_tiebreakers_replaced', $2::uuid, $3, $4::jsonb)
`

const listRankingManualTiebreakerAuditLogsQuery = `
SELECT
    id::text,
    pool_id::text,
    actor_user_id::text,
    reason,
    metadata,
    created_at
FROM audit_logs
WHERE pool_id = $1::uuid
  AND entity_type = 'ranking_manual_tiebreaker'
  AND action = 'ranking_manual_tiebreakers_replaced'
ORDER BY created_at DESC, id DESC
`

const listPredictionSettingsOverridesQuery = `
SELECT
    id::text,
    pool_id::text,
    scope_type,
    stage_id::text,
    match_id::text,
    prediction_mode,
    match_result_scoring_mode,
    underdog_bonus_enabled,
    underdog_bonus_points,
    created_at,
    updated_at
FROM pool_prediction_settings_overrides
WHERE pool_id = $1
ORDER BY
    CASE scope_type
        WHEN 'stage' THEN 1
        WHEN 'match' THEN 2
        ELSE 99
    END,
    COALESCE(stage_id::text, ''),
    COALESCE(match_id::text, '')
`

const replacePredictionSettingsOverridesQuery = `
WITH target_pool AS (
    SELECT id
    FROM pools
    WHERE id = $1
),
deleted AS (
    DELETE FROM pool_prediction_settings_overrides
    WHERE pool_id = $1
),
inserted AS (
    INSERT INTO pool_prediction_settings_overrides (
        pool_id,
        scope_type,
        stage_id,
        match_id,
        prediction_mode,
        match_result_scoring_mode,
        underdog_bonus_enabled,
        underdog_bonus_points,
        created_at,
        updated_at
    )
    SELECT
        target_pool.id,
        override.scope_type,
        NULLIF(override.stage_id, '')::uuid,
        NULLIF(override.match_id, '')::uuid,
        NULLIF(override.prediction_mode, ''),
        NULLIF(override.match_result_scoring_mode, ''),
        NULLIF(override.underdog_bonus_enabled, '')::boolean,
        NULLIF(override.underdog_bonus_points, '')::integer,
        override.created_at,
        override.updated_at
    FROM target_pool
    JOIN unnest(
        $2::text[],
        $3::text[],
        $4::text[],
        $5::text[],
        $6::text[],
        $7::text[],
        $8::text[],
        $9::timestamptz[],
        $10::timestamptz[]
    ) AS override(
        scope_type,
        stage_id,
        match_id,
        prediction_mode,
        match_result_scoring_mode,
        underdog_bonus_enabled,
        underdog_bonus_points,
        created_at,
        updated_at
    ) ON true
    RETURNING
        id::text,
        pool_id::text,
        scope_type,
        stage_id::text,
        match_id::text,
        prediction_mode,
        match_result_scoring_mode,
        underdog_bonus_enabled,
        underdog_bonus_points,
        created_at,
        updated_at
)
SELECT *
FROM inserted
ORDER BY
    CASE scope_type
        WHEN 'stage' THEN 1
        WHEN 'match' THEN 2
        ELSE 99
    END,
    COALESCE(stage_id::text, ''),
    COALESCE(match_id::text, '')
`

const updateThemeQuery = `
WITH target_pool AS (
    SELECT id
    FROM pools
    WHERE id = $1
),
upserted_theme AS (
    INSERT INTO pool_themes (
        pool_id,
        display_name,
        logo_url,
        banner_url,
        mascot_url,
        primary_color,
        secondary_color,
        accent_color,
        created_at,
        updated_at
    )
    SELECT id, $2, $3, $4, $5, $6, $7, $8, $9, $10
    FROM target_pool
    ON CONFLICT (pool_id) DO UPDATE SET
        display_name = EXCLUDED.display_name,
        logo_url = EXCLUDED.logo_url,
        banner_url = EXCLUDED.banner_url,
        mascot_url = EXCLUDED.mascot_url,
        primary_color = EXCLUDED.primary_color,
        secondary_color = EXCLUDED.secondary_color,
        accent_color = EXCLUDED.accent_color,
        updated_at = EXCLUDED.updated_at
    RETURNING pool_id
),
updated_pool AS (
    UPDATE pools p
    SET updated_at = $10
    FROM upserted_theme ut
    WHERE p.id = ut.pool_id
)
SELECT pool_id::text
FROM upserted_theme
`

const listPrizeRulesQuery = `
SELECT
    id::text,
    pool_id::text,
    prize_type,
    position,
    percentage::float8,
    COALESCE(fixed_amount_cents, 0),
    currency,
    description,
    created_at
FROM prize_rules
WHERE pool_id = $1 AND prize_type = 'ranking'
ORDER BY position ASC, created_at ASC
`

const deletePrizeRulesQuery = `
DELETE FROM prize_rules
WHERE pool_id = $1::uuid AND prize_type = 'ranking'
`

const insertPrizeRulesQuery = `
WITH inserted AS (
    INSERT INTO prize_rules (
        pool_id,
        prize_type,
        position,
        percentage,
        fixed_amount_cents,
        currency,
        description
    )
    SELECT
        $1::uuid,
        'ranking',
        rule.position,
        rule.percentage::numeric,
        NULL,
        $2::text,
        rule.description
    FROM unnest($3::integer[], $4::double precision[], $5::text[]) AS rule(position, percentage, description)
    RETURNING
        id::text,
        pool_id::text,
        prize_type,
        position,
        percentage::float8,
        COALESCE(fixed_amount_cents, 0),
        currency,
        description,
        created_at
)
SELECT *
FROM inserted
ORDER BY position ASC, created_at ASC
`

const listPaymentsQuery = `
SELECT
    id::text,
    pool_id::text,
    user_id::text,
    amount_cents,
    currency,
    payment_method,
    status,
    COALESCE(reference, ''),
    COALESCE(confirmed_by::text, ''),
    confirmed_at,
    created_at,
    updated_at
FROM payments
WHERE pool_id = $1
ORDER BY updated_at DESC, created_at DESC
`

const upsertPaymentQuery = `
WITH target_user AS (
    SELECT $1::uuid AS pool_id, $2::uuid AS user_id
    WHERE EXISTS (
        SELECT 1
        FROM pool_participants
        WHERE pool_id = $1::uuid AND user_id = $2::uuid
    )
    OR EXISTS (
        SELECT 1
        FROM pool_join_requests
        WHERE pool_id = $1::uuid AND user_id = $2::uuid AND status = 'pending'
    )
),
upserted_payment AS (
    INSERT INTO payments (
        pool_id,
        user_id,
        amount_cents,
        currency,
        payment_method,
        status,
        reference,
        confirmed_by,
        confirmed_at,
        created_at,
        updated_at
    )
    SELECT
        pool_id,
        user_id,
        $3::bigint,
        $4::text,
        $5::text,
        $6::text,
        $7::text,
        $8::uuid,
        $9,
        $10::timestamptz,
        $11::timestamptz
    FROM target_user
    ON CONFLICT (pool_id, user_id) DO UPDATE SET
        amount_cents = EXCLUDED.amount_cents,
        currency = EXCLUDED.currency,
        payment_method = EXCLUDED.payment_method,
        status = EXCLUDED.status,
        reference = EXCLUDED.reference,
        confirmed_by = EXCLUDED.confirmed_by,
        confirmed_at = EXCLUDED.confirmed_at,
        updated_at = EXCLUDED.updated_at
    RETURNING *
),
updated_participant AS (
    UPDATE pool_participants pp
    SET payment_status = up.status
    FROM upserted_payment up
    WHERE pp.pool_id = up.pool_id
      AND pp.user_id = up.user_id
      AND up.status = 'confirmed'
),
existing_pending_join_request AS (
    SELECT r.id
    FROM pool_join_requests r
    JOIN upserted_payment up ON up.pool_id = r.pool_id AND up.user_id = r.user_id
    JOIN pool_participants pp ON pp.pool_id = up.pool_id AND pp.user_id = up.user_id
    WHERE up.status <> 'confirmed'
      AND pp.role = 'participant'
),
inserted_pending_join_request AS (
    INSERT INTO pool_join_requests (
        pool_id,
        user_id,
        status,
        requested_at,
        reviewed_at,
        reviewed_by
    )
    SELECT
        upserted_payment.pool_id,
        upserted_payment.user_id,
        'pending',
        $11::timestamptz,
        NULL::timestamptz,
        NULL::uuid
    FROM upserted_payment
    JOIN pool_participants pp ON pp.pool_id = upserted_payment.pool_id AND pp.user_id = upserted_payment.user_id
    WHERE upserted_payment.status <> 'confirmed'
      AND pp.role = 'participant'
      AND NOT EXISTS (SELECT 1 FROM existing_pending_join_request)
),
updated_pending_join_request AS (
    UPDATE pool_join_requests r
    SET
        status = 'pending',
        requested_at = $11::timestamptz,
        reviewed_at = NULL,
        reviewed_by = NULL
    FROM upserted_payment up
    JOIN pool_participants pp ON pp.pool_id = up.pool_id AND pp.user_id = up.user_id
    WHERE r.pool_id = up.pool_id
      AND r.user_id = up.user_id
      AND up.status <> 'confirmed'
      AND pp.role = 'participant'
),
removed_participant AS (
    DELETE FROM pool_participants pp
    USING upserted_payment up
    WHERE pp.pool_id = up.pool_id
      AND pp.user_id = up.user_id
      AND up.status <> 'confirmed'
      AND pp.role = 'participant'
)
SELECT
    id::text,
    pool_id::text,
    user_id::text,
    amount_cents,
    currency,
    payment_method,
    status,
    COALESCE(reference, ''),
    COALESCE(confirmed_by::text, ''),
    confirmed_at,
    created_at,
    updated_at
FROM upserted_payment
`
