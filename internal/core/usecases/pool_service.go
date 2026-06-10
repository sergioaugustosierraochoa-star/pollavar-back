package usecases

import (
	"context"
	"crypto/rand"
	"encoding/base32"
	"errors"
	"io"
	"math"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"pollavar-back/internal/core/domain"
	"pollavar-back/internal/core/ports"
)

const (
	maxInviteCodeAttempts     = 3
	prizePercentageScale      = 1000
	prizeTotalPercentageUnits = 100 * prizePercentageScale
)

var inviteRandomReader io.Reader = rand.Reader

type PoolService struct {
	pools              ports.PoolRepository
	tournaments        ports.TournamentRepository
	predictionActivity ports.PredictionActivityReader
	now                func() time.Time
	inviteCode         func() (string, error)
}

func NewPoolService(pools ports.PoolRepository, tournaments ports.TournamentRepository) PoolService {
	return PoolService{
		pools:       pools,
		tournaments: tournaments,
		now:         time.Now,
		inviteCode:  newInviteCode,
	}
}

func NewPoolServiceWithPredictionActivity(pools ports.PoolRepository, tournaments ports.TournamentRepository, predictionActivity ports.PredictionActivityReader) PoolService {
	service := NewPoolService(pools, tournaments)
	service.predictionActivity = predictionActivity
	return service
}

func (s PoolService) CreatePool(ctx context.Context, input ports.CreatePoolInput) (domain.Pool, error) {
	createdBy := strings.TrimSpace(input.CreatedByUserID)
	name := strings.TrimSpace(input.Name)
	tournamentSlug := strings.ToLower(strings.TrimSpace(input.TournamentSlug))
	currency := normalizePoolCurrency(input.Currency)

	if createdBy == "" || name == "" || tournamentSlug == "" || input.EntryFeeCents < 0 || input.PredictionCloseHoursBefore < 0 || input.PredictionCloseHoursBefore > domain.MaxPredictionCloseHoursBefore {
		return domain.Pool{}, domain.ErrInvalidInput
	}

	tournament, err := s.tournaments.GetBySlug(ctx, tournamentSlug)
	if err != nil {
		return domain.Pool{}, err
	}

	now := s.now().UTC()
	collectionResponsible := strings.TrimSpace(input.CollectionResponsibleUserID)
	if collectionResponsible == "" {
		collectionResponsible = createdBy
	}

	for attempt := 0; attempt < maxInviteCodeAttempts; attempt++ {
		inviteCode, err := s.inviteCode()
		if err != nil {
			return domain.Pool{}, err
		}

		pool := domain.Pool{
			TournamentID:                tournament.ID,
			Name:                        name,
			Description:                 strings.TrimSpace(input.Description),
			InviteCode:                  normalizeInviteCode(inviteCode),
			EntryFeeCents:               input.EntryFeeCents,
			Currency:                    currency,
			CollectionResponsibleUserID: collectionResponsible,
			PredictionCloseHoursBefore:  input.PredictionCloseHoursBefore,
			PredictionMode:              domain.DefaultPredictionMode(),
			MatchResultScoringMode:      domain.DefaultMatchResultScoringMode(),
			RankingTiePolicy:            domain.RankingTiePolicySplitEqual,
			PrizePoolPercentage:         domain.DefaultPrizePoolPercentage,
			CreatedBy:                   createdBy,
			CreatedAt:                   now,
			UpdatedAt:                   now,
			ScoringRules:                domain.DefaultScoringRules(),
		}
		theme, err := buildPoolTheme(poolThemeInputWithTemplate(input.Theme, tournament.ThemeTemplate), name, now)
		if err != nil {
			return domain.Pool{}, err
		}
		pool.Theme = theme

		owner := domain.PoolParticipant{
			UserID:        createdBy,
			Role:          domain.PoolParticipantRoleAdmin,
			PaymentStatus: domain.PaymentStatusPending,
			PrizeEligible: true,
			JoinedAt:      now,
		}

		createdPool, err := s.pools.Create(ctx, pool, owner)
		if err == nil {
			return createdPool, nil
		}
		if !errors.Is(err, domain.ErrPoolInviteCodeAlreadyExists) {
			return domain.Pool{}, err
		}
	}

	return domain.Pool{}, domain.ErrPoolInviteCodeAlreadyExists
}

func (s PoolService) UpdatePoolTheme(ctx context.Context, input ports.UpdatePoolThemeInput) (domain.Pool, error) {
	poolID := strings.TrimSpace(input.PoolID)
	userID := strings.TrimSpace(input.UserID)
	if poolID == "" || userID == "" {
		return domain.Pool{}, domain.ErrUnauthorized
	}

	pool, _, err := requirePoolAdmin(ctx, s.pools, poolID, userID)
	if err != nil {
		return domain.Pool{}, err
	}

	now := s.now().UTC()
	theme, err := buildPoolTheme(input.Theme, pool.Name, now)
	if err != nil {
		return domain.Pool{}, err
	}
	theme.ID = pool.Theme.ID
	theme.PoolID = pool.ID
	theme.CreatedAt = pool.Theme.CreatedAt
	if theme.CreatedAt.IsZero() {
		theme.CreatedAt = now
	}
	theme.UpdatedAt = now

	if err := s.pools.UpdateTheme(ctx, pool.ID, theme); err != nil {
		return domain.Pool{}, err
	}

	return s.pools.GetByIDForUser(ctx, pool.ID, userID)
}

func (s PoolService) UpdatePoolRankingTiePolicy(ctx context.Context, input ports.UpdateRankingTiePolicyInput) (domain.Pool, error) {
	poolID := strings.TrimSpace(input.PoolID)
	userID := strings.TrimSpace(input.UserID)
	rawPolicy := strings.TrimSpace(input.Policy)
	if poolID == "" || userID == "" {
		return domain.Pool{}, domain.ErrUnauthorized
	}
	if rawPolicy == "" {
		return domain.Pool{}, domain.ErrInvalidInput
	}
	policy := normalizeRankingTiePolicy(rawPolicy)
	if policy == "" {
		return domain.Pool{}, domain.ErrInvalidInput
	}

	pool, _, err := requirePoolAdmin(ctx, s.pools, poolID, userID)
	if err != nil {
		return domain.Pool{}, err
	}

	if err := s.pools.UpdateRankingTiePolicy(ctx, pool.ID, policy, s.now().UTC()); err != nil {
		return domain.Pool{}, err
	}
	pool.RankingTiePolicy = policy
	return pool, nil
}

func (s PoolService) ListPoolRankingTiebreakers(ctx context.Context, poolID string, userID string) ([]domain.RankingTiebreaker, error) {
	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedUserID := strings.TrimSpace(userID)
	if normalizedPoolID == "" || normalizedUserID == "" {
		return nil, domain.ErrUnauthorized
	}

	pool, err := s.pools.GetByIDForUser(ctx, normalizedPoolID, normalizedUserID)
	if err != nil {
		return nil, err
	}

	tiebreakers, err := s.pools.ListRankingTiebreakers(ctx, pool.ID)
	if err != nil {
		return nil, err
	}
	return defaultRankingTiebreakers(pool.ID, tiebreakers, s.now().UTC()), nil
}

func (s PoolService) UpdatePoolRankingTiebreakers(ctx context.Context, input ports.UpdateRankingTiebreakersInput) ([]domain.RankingTiebreaker, error) {
	poolID := strings.TrimSpace(input.PoolID)
	userID := strings.TrimSpace(input.UserID)
	if poolID == "" || userID == "" {
		return nil, domain.ErrUnauthorized
	}

	pool, _, err := requirePoolAdmin(ctx, s.pools, poolID, userID)
	if err != nil {
		return nil, err
	}

	tiebreakers, err := normalizeRankingTiebreakerInputs(pool.ID, input.Tiebreakers, s.now().UTC())
	if err != nil {
		return nil, err
	}
	return s.pools.ReplaceRankingTiebreakers(ctx, pool.ID, tiebreakers)
}

func (s PoolService) ListPoolRankingManualTiebreakers(ctx context.Context, poolID string, userID string) ([]domain.RankingManualTiebreaker, error) {
	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedUserID := strings.TrimSpace(userID)
	if normalizedPoolID == "" || normalizedUserID == "" {
		return nil, domain.ErrUnauthorized
	}

	pool, err := s.pools.GetByIDForUser(ctx, normalizedPoolID, normalizedUserID)
	if err != nil {
		return nil, err
	}
	return s.pools.ListRankingManualTiebreakers(ctx, pool.ID)
}

func (s PoolService) UpdatePoolRankingManualTiebreakers(ctx context.Context, input ports.UpdateRankingManualTiebreakersInput) ([]domain.RankingManualTiebreaker, error) {
	poolID := strings.TrimSpace(input.PoolID)
	userID := strings.TrimSpace(input.UserID)
	reason := strings.TrimSpace(input.Reason)
	if poolID == "" || userID == "" {
		return nil, domain.ErrUnauthorized
	}
	if reason == "" {
		return nil, domain.ErrInvalidInput
	}

	pool, normalizedUserID, err := requirePoolAdmin(ctx, s.pools, poolID, userID)
	if err != nil {
		return nil, err
	}

	current, err := s.pools.ListRankingManualTiebreakers(ctx, pool.ID)
	if err != nil {
		return nil, err
	}
	decisions, err := normalizeRankingManualTiebreakerInputs(pool, normalizedUserID, reason, input.Decisions, s.now().UTC())
	if err != nil {
		return nil, err
	}
	audit := domain.RankingManualTiebreakerAuditLog{
		PoolID:   pool.ID,
		ActorID:  normalizedUserID,
		Reason:   reason,
		Previous: current,
		Current:  decisions,
	}
	return s.pools.ReplaceRankingManualTiebreakers(ctx, pool.ID, decisions, audit)
}

func (s PoolService) ListPoolRankingManualTiebreakerAuditLogs(ctx context.Context, poolID string, userID string) ([]domain.RankingManualTiebreakerAuditLog, error) {
	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedUserID := strings.TrimSpace(userID)
	if normalizedPoolID == "" || normalizedUserID == "" {
		return nil, domain.ErrUnauthorized
	}

	pool, err := s.pools.GetByIDForUser(ctx, normalizedPoolID, normalizedUserID)
	if err != nil {
		return nil, err
	}
	return s.pools.ListRankingManualTiebreakerAuditLogs(ctx, pool.ID)
}

func (s PoolService) ListUserPools(ctx context.Context, userID string) ([]domain.Pool, error) {
	normalizedUserID := strings.TrimSpace(userID)
	if normalizedUserID == "" {
		return nil, domain.ErrUnauthorized
	}

	return s.pools.ListByUser(ctx, normalizedUserID)
}

func (s PoolService) GetUserPool(ctx context.Context, id string, userID string) (domain.Pool, error) {
	normalizedID := strings.TrimSpace(id)
	normalizedUserID := strings.TrimSpace(userID)
	if normalizedID == "" || normalizedUserID == "" {
		return domain.Pool{}, domain.ErrUnauthorized
	}

	return s.pools.GetByIDForUser(ctx, normalizedID, normalizedUserID)
}

func (s PoolService) JoinPool(ctx context.Context, input ports.JoinPoolInput) (ports.JoinPoolResult, error) {
	userID := strings.TrimSpace(input.UserID)
	inviteCode := normalizeInviteCode(input.InviteCode)
	if userID == "" || inviteCode == "" {
		return ports.JoinPoolResult{}, domain.ErrInvalidInput
	}

	request, err := s.pools.CreateJoinRequestByInviteCode(ctx, inviteCode, userID, s.now().UTC())
	if err != nil {
		return ports.JoinPoolResult{}, err
	}

	return ports.JoinPoolResult{
		Status:  string(request.Status),
		Request: request,
	}, nil
}

func (s PoolService) ListPoolJoinRequests(ctx context.Context, poolID string, userID string) ([]domain.PoolJoinRequest, error) {
	pool, _, err := requirePoolAdmin(ctx, s.pools, poolID, userID)
	if err != nil {
		return nil, err
	}

	return s.pools.ListJoinRequests(ctx, pool.ID)
}

func (s PoolService) ApprovePoolJoinRequest(ctx context.Context, input ports.ReviewPoolJoinRequestInput) (domain.PoolJoinRequest, error) {
	pool, _, err := requirePoolAdmin(ctx, s.pools, input.PoolID, input.ActorID)
	if err != nil {
		return domain.PoolJoinRequest{}, err
	}
	requestID := strings.TrimSpace(input.RequestID)
	if requestID == "" {
		return domain.PoolJoinRequest{}, domain.ErrInvalidInput
	}
	requests, err := s.pools.ListJoinRequests(ctx, pool.ID)
	if err != nil {
		return domain.PoolJoinRequest{}, err
	}
	request, ok := findPendingJoinRequest(requests, requestID)
	if !ok {
		return domain.PoolJoinRequest{}, domain.ErrPoolNotFound
	}
	if pool.EntryFeeCents > 0 {
		payments, err := s.pools.ListPayments(ctx, pool.ID)
		if err != nil {
			return domain.PoolJoinRequest{}, err
		}
		if !hasConfirmedFullPayment(payments, request.UserID, pool.EntryFeeCents) {
			return domain.PoolJoinRequest{}, domain.ErrPaymentRequired
		}
	}

	return s.pools.ApproveJoinRequest(ctx, pool.ID, requestID, strings.TrimSpace(input.ActorID), s.now().UTC())
}

func (s PoolService) RejectPoolJoinRequest(ctx context.Context, input ports.ReviewPoolJoinRequestInput) (domain.PoolJoinRequest, error) {
	pool, _, err := requirePoolAdmin(ctx, s.pools, input.PoolID, input.ActorID)
	if err != nil {
		return domain.PoolJoinRequest{}, err
	}
	requestID := strings.TrimSpace(input.RequestID)
	if requestID == "" {
		return domain.PoolJoinRequest{}, domain.ErrInvalidInput
	}

	return s.pools.RejectJoinRequest(ctx, pool.ID, requestID, strings.TrimSpace(input.ActorID), s.now().UTC())
}

func (s PoolService) ListPoolScoringRules(ctx context.Context, poolID string, userID string) ([]domain.ScoringRule, error) {
	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedUserID := strings.TrimSpace(userID)
	if normalizedPoolID == "" || normalizedUserID == "" {
		return nil, domain.ErrUnauthorized
	}

	pool, err := s.pools.GetByIDForUser(ctx, normalizedPoolID, normalizedUserID)
	if err != nil {
		return nil, err
	}

	rules, err := s.pools.ListScoringRules(ctx, pool.ID)
	if err != nil {
		return nil, err
	}

	return scoringRulesWithDefaults(rules), nil
}

func (s PoolService) UpdatePoolScoringRules(ctx context.Context, input ports.UpdateScoringRulesInput) ([]domain.ScoringRule, error) {
	poolID := strings.TrimSpace(input.PoolID)
	userID := strings.TrimSpace(input.UserID)
	if poolID == "" || userID == "" {
		return nil, domain.ErrUnauthorized
	}

	pool, _, err := requirePoolAdmin(ctx, s.pools, poolID, userID)
	if err != nil {
		return nil, err
	}

	rules, err := normalizeScoringRuleInputs(input.Rules)
	if err != nil {
		return nil, err
	}

	return s.pools.ReplaceScoringRules(ctx, pool.ID, rules)
}

func (s PoolService) UpdatePoolPredictionSettings(ctx context.Context, input ports.UpdatePredictionSettingsInput) (domain.Pool, error) {
	poolID := strings.TrimSpace(input.PoolID)
	userID := strings.TrimSpace(input.UserID)
	if poolID == "" || userID == "" {
		return domain.Pool{}, domain.ErrUnauthorized
	}

	pool, _, err := requirePoolAdmin(ctx, s.pools, poolID, userID)
	if err != nil {
		return domain.Pool{}, err
	}

	predictionMode, err := normalizePredictionModeInput(input.PredictionMode)
	if err != nil {
		return domain.Pool{}, err
	}
	scoringMode, err := normalizeMatchResultScoringModeInput(input.MatchResultScoringMode)
	if err != nil {
		return domain.Pool{}, err
	}

	if pool.PredictionMode == predictionMode && pool.MatchResultScoringMode == scoringMode {
		return pool, nil
	}

	if s.predictionActivity != nil {
		hasActivity, err := s.predictionActivity.HasPoolPredictionActivity(ctx, pool.ID)
		if err != nil {
			return domain.Pool{}, err
		}
		if hasActivity {
			return domain.Pool{}, domain.ErrPredictionSettingsLocked
		}
	}

	if err := s.pools.UpdatePredictionSettings(ctx, pool.ID, predictionMode, scoringMode, s.now().UTC()); err != nil {
		return domain.Pool{}, err
	}

	return s.pools.GetByIDForUser(ctx, pool.ID, userID)
}

func (s PoolService) ListPoolPrizeRules(ctx context.Context, poolID string, userID string) ([]domain.PrizeRule, error) {
	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedUserID := strings.TrimSpace(userID)
	if normalizedPoolID == "" || normalizedUserID == "" {
		return nil, domain.ErrUnauthorized
	}

	pool, err := s.pools.GetByIDForUser(ctx, normalizedPoolID, normalizedUserID)
	if err != nil {
		return nil, err
	}

	return s.pools.ListPrizeRules(ctx, pool.ID)
}

func (s PoolService) UpdatePoolPrizeRules(ctx context.Context, input ports.UpdatePrizeRulesInput) ([]domain.PrizeRule, error) {
	poolID := strings.TrimSpace(input.PoolID)
	userID := strings.TrimSpace(input.UserID)
	if poolID == "" || userID == "" {
		return nil, domain.ErrUnauthorized
	}

	pool, _, err := requirePoolAdmin(ctx, s.pools, poolID, userID)
	if err != nil {
		return nil, err
	}

	rules, err := normalizePrizeRuleInputs(input.Rules, pool)
	if err != nil {
		return nil, err
	}
	percentage := effectivePrizePoolPercentage(pool.PrizePoolPercentage)
	if input.PrizePoolPercentage != nil {
		percentage, err = normalizePrizePoolPercentage(*input.PrizePoolPercentage)
		if err != nil {
			return nil, err
		}
	}

	return s.pools.ReplacePrizeConfiguration(ctx, pool.ID, percentage, rules, s.now().UTC())
}

func (s PoolService) GetPoolPrizePreview(ctx context.Context, poolID string, userID string) (domain.PrizePreview, error) {
	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedUserID := strings.TrimSpace(userID)
	if normalizedPoolID == "" || normalizedUserID == "" {
		return domain.PrizePreview{}, domain.ErrUnauthorized
	}

	pool, err := s.pools.GetByIDForUser(ctx, normalizedPoolID, normalizedUserID)
	if err != nil {
		return domain.PrizePreview{}, err
	}
	rules, err := s.pools.ListPrizeRules(ctx, pool.ID)
	if err != nil {
		return domain.PrizePreview{}, err
	}
	payments, err := s.pools.ListPayments(ctx, pool.ID)
	if err != nil {
		return domain.PrizePreview{}, err
	}

	return buildPrizePreview(pool, rules, payments), nil
}

func (s PoolService) ListPoolPayments(ctx context.Context, poolID string, userID string) (domain.PaymentCollection, error) {
	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedUserID := strings.TrimSpace(userID)
	if normalizedPoolID == "" || normalizedUserID == "" {
		return domain.PaymentCollection{}, domain.ErrUnauthorized
	}

	pool, _, err := requirePoolPaymentManager(ctx, s.pools, normalizedPoolID, normalizedUserID)
	if err != nil {
		return domain.PaymentCollection{}, err
	}

	payments, err := s.pools.ListPayments(ctx, pool.ID)
	if err != nil {
		return domain.PaymentCollection{}, err
	}

	return buildPaymentCollection(pool, payments), nil
}

func (s PoolService) UpsertPoolPayment(ctx context.Context, input ports.UpsertPoolPaymentInput) (domain.Payment, error) {
	poolID := strings.TrimSpace(input.PoolID)
	actorUserID := strings.TrimSpace(input.ActorUserID)
	targetUserID := strings.TrimSpace(input.TargetUserID)
	method := normalizePaymentMethod(input.Method)
	status := normalizePaymentStatus(input.Status)
	if poolID == "" || actorUserID == "" || targetUserID == "" {
		return domain.Payment{}, domain.ErrUnauthorized
	}
	if input.AmountCents < 0 || !isKnownPaymentMethod(method) || !isKnownPaymentStatus(status) {
		return domain.Payment{}, domain.ErrInvalidInput
	}

	pool, normalizedActorUserID, err := requirePoolPaymentManager(ctx, s.pools, poolID, actorUserID)
	if err != nil {
		return domain.Payment{}, err
	}
	if !poolIncludesParticipant(pool, targetUserID) {
		requests, err := s.pools.ListJoinRequests(ctx, pool.ID)
		if err != nil {
			return domain.Payment{}, err
		}
		if !hasPendingJoinRequestForUser(requests, targetUserID) {
			return domain.Payment{}, domain.ErrUserNotFound
		}
	}

	now := s.now().UTC()
	payment := domain.Payment{
		PoolID:      pool.ID,
		UserID:      targetUserID,
		AmountCents: input.AmountCents,
		Currency:    normalizePaymentCurrency(input.Currency, pool.Currency),
		Method:      method,
		Status:      status,
		Reference:   strings.TrimSpace(input.Reference),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if status == domain.PaymentStatusConfirmed || status == domain.PaymentStatusRejected {
		payment.ConfirmedBy = normalizedActorUserID
		payment.ConfirmedAt = &now
	}

	return s.pools.UpsertPayment(ctx, payment)
}

func normalizePoolCurrency(value string) string {
	normalized := strings.ToUpper(strings.TrimSpace(value))
	if normalized == "" {
		return "COP"
	}

	return normalized
}

func normalizePaymentCurrency(value string, fallback string) string {
	normalized := normalizePoolCurrency(value)
	if strings.TrimSpace(value) == "" {
		return normalizePoolCurrency(fallback)
	}
	return normalized
}

func normalizePaymentMethod(value string) domain.PaymentMethod {
	normalized := strings.ToLower(strings.TrimSpace(value))
	if normalized == "" {
		return domain.PaymentMethodCash
	}
	return domain.PaymentMethod(normalized)
}

func normalizePaymentStatus(value string) domain.PaymentStatus {
	normalized := strings.ToLower(strings.TrimSpace(value))
	if normalized == "" {
		return domain.PaymentStatusPending
	}
	return domain.PaymentStatus(normalized)
}

func isKnownPaymentMethod(method domain.PaymentMethod) bool {
	switch method {
	case domain.PaymentMethodCash, domain.PaymentMethodBankTransfer, domain.PaymentMethodDeposit:
		return true
	default:
		return false
	}
}

func isKnownPaymentStatus(status domain.PaymentStatus) bool {
	switch status {
	case domain.PaymentStatusPending, domain.PaymentStatusConfirmed, domain.PaymentStatusRejected:
		return true
	default:
		return false
	}
}

func poolIncludesParticipant(pool domain.Pool, userID string) bool {
	for _, participant := range pool.Participants {
		if participant.UserID == userID {
			return true
		}
	}
	return false
}

func findPendingJoinRequest(requests []domain.PoolJoinRequest, requestID string) (domain.PoolJoinRequest, bool) {
	for _, request := range requests {
		if request.ID == requestID && request.Status == domain.PoolJoinRequestStatusPending {
			return request, true
		}
	}
	return domain.PoolJoinRequest{}, false
}

func hasPendingJoinRequestForUser(requests []domain.PoolJoinRequest, userID string) bool {
	for _, request := range requests {
		if request.UserID == userID && request.Status == domain.PoolJoinRequestStatusPending {
			return true
		}
	}
	return false
}

func hasConfirmedFullPayment(payments []domain.Payment, userID string, entryFeeCents int64) bool {
	for _, payment := range payments {
		if payment.UserID == userID && payment.Status == domain.PaymentStatusConfirmed && payment.AmountCents >= entryFeeCents {
			return true
		}
	}
	return false
}

func buildPaymentCollection(pool domain.Pool, payments []domain.Payment) domain.PaymentCollection {
	collection := domain.PaymentCollection{
		PoolID:   pool.ID,
		Currency: normalizePoolCurrency(pool.Currency),
		Payments: payments,
	}
	for _, payment := range payments {
		if payment.Status == domain.PaymentStatusConfirmed {
			collection.ConfirmedTotalCents += payment.AmountCents
		}
	}
	return collection
}

func normalizePrizeRuleInputs(inputs []ports.PrizeRuleInput, pool domain.Pool) ([]domain.PrizeRule, error) {
	if len(inputs) == 0 || len(inputs) > domain.MaxPrizeWinners {
		return nil, domain.ErrInvalidInput
	}

	nowCurrency := normalizePoolCurrency(pool.Currency)
	seenPositions := make(map[int]struct{}, len(inputs))
	rules := make([]domain.PrizeRule, 0, len(inputs))
	totalPercentageUnits := 0
	for _, input := range inputs {
		description := strings.TrimSpace(input.Description)
		percentage, percentageUnits, validPercentage := normalizePrizePercentage(input.Percentage)
		if input.Position < 1 || input.Position > domain.MaxPrizeWinners || !validPercentage || strings.ContainsAny(description, "<>") {
			return nil, domain.ErrInvalidInput
		}
		if _, exists := seenPositions[input.Position]; exists {
			return nil, domain.ErrInvalidInput
		}

		seenPositions[input.Position] = struct{}{}
		totalPercentageUnits += percentageUnits
		if description == "" {
			description = defaultPrizeDescription(input.Position)
		}
		rules = append(rules, domain.PrizeRule{
			PoolID:      pool.ID,
			Type:        domain.PrizeRuleRanking,
			Position:    input.Position,
			Percentage:  percentage,
			Currency:    nowCurrency,
			Description: description,
		})
	}
	if totalPercentageUnits != prizeTotalPercentageUnits {
		return nil, domain.ErrInvalidInput
	}

	sort.Slice(rules, func(i int, j int) bool {
		return rules[i].Position < rules[j].Position
	})

	return rules, nil
}

func normalizePrizePercentage(percentage float64) (float64, int, bool) {
	if math.IsNaN(percentage) || math.IsInf(percentage, 0) || percentage <= 0 || percentage > 100 {
		return 0, 0, false
	}
	percentageUnits := int(math.Round(percentage * prizePercentageScale))
	if percentageUnits <= 0 || percentageUnits > prizeTotalPercentageUnits {
		return 0, 0, false
	}
	return float64(percentageUnits) / prizePercentageScale, percentageUnits, true
}

func normalizePrizePoolPercentage(percentage float64) (float64, error) {
	normalized, _, valid := normalizePrizePercentage(percentage)
	if !valid {
		return 0, domain.ErrInvalidInput
	}
	return normalized, nil
}

func normalizeRankingTiePolicy(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", domain.RankingTiePolicySplitEqual:
		return domain.RankingTiePolicySplitEqual
	case domain.RankingTiePolicyAutomatic:
		return domain.RankingTiePolicyAutomatic
	case domain.RankingTiePolicyManual:
		return domain.RankingTiePolicyManual
	default:
		return ""
	}
}

func defaultRankingTiebreakerCodes() []string {
	return []string{
		domain.RankingTiebreakerExactScore,
		domain.RankingTiebreakerMatchResult,
		domain.RankingTiebreakerGroupPosition,
		domain.RankingTiebreakerUnderdogBonus,
		domain.RankingTiebreakerGlobalPoints,
		domain.RankingTiebreakerTotalEventCount,
	}
}

func normalizeRankingTiebreakerCode(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case domain.RankingTiebreakerExactScore:
		return domain.RankingTiebreakerExactScore
	case domain.RankingTiebreakerMatchResult:
		return domain.RankingTiebreakerMatchResult
	case domain.RankingTiebreakerGroupPosition:
		return domain.RankingTiebreakerGroupPosition
	case domain.RankingTiebreakerUnderdogBonus:
		return domain.RankingTiebreakerUnderdogBonus
	case domain.RankingTiebreakerGlobalPoints:
		return domain.RankingTiebreakerGlobalPoints
	case domain.RankingTiebreakerTotalEventCount:
		return domain.RankingTiebreakerTotalEventCount
	default:
		return ""
	}
}

func normalizeRankingTiebreakerInputs(poolID string, inputs []ports.RankingTiebreakerInput, now time.Time) ([]domain.RankingTiebreaker, error) {
	if len(inputs) == 0 || len(inputs) > len(defaultRankingTiebreakerCodes()) {
		return nil, domain.ErrInvalidInput
	}
	seen := make(map[string]struct{}, len(inputs))
	tiebreakers := make([]domain.RankingTiebreaker, 0, len(inputs))
	for index, input := range inputs {
		code := normalizeRankingTiebreakerCode(input.Code)
		if code == "" {
			return nil, domain.ErrInvalidInput
		}
		if _, exists := seen[code]; exists {
			return nil, domain.ErrInvalidInput
		}
		seen[code] = struct{}{}
		tiebreakers = append(tiebreakers, domain.RankingTiebreaker{
			PoolID:    poolID,
			Code:      code,
			Priority:  index + 1,
			Enabled:   input.Enabled,
			CreatedAt: now,
			UpdatedAt: now,
		})
	}
	return tiebreakers, nil
}

func defaultRankingTiebreakers(poolID string, configured []domain.RankingTiebreaker, now time.Time) []domain.RankingTiebreaker {
	byCode := make(map[string]domain.RankingTiebreaker, len(configured))
	for _, tiebreaker := range configured {
		code := normalizeRankingTiebreakerCode(tiebreaker.Code)
		if code == "" {
			continue
		}
		tiebreaker.Code = code
		tiebreaker.PoolID = poolID
		byCode[code] = tiebreaker
	}

	result := make([]domain.RankingTiebreaker, 0, len(defaultRankingTiebreakerCodes()))
	for index, code := range defaultRankingTiebreakerCodes() {
		tiebreaker, exists := byCode[code]
		if !exists {
			tiebreaker = domain.RankingTiebreaker{
				PoolID:    poolID,
				Code:      code,
				Priority:  index + 1,
				Enabled:   false,
				CreatedAt: now,
				UpdatedAt: now,
			}
		}
		result = append(result, tiebreaker)
	}
	sort.SliceStable(result, func(i int, j int) bool {
		if result[i].Priority != result[j].Priority {
			return result[i].Priority < result[j].Priority
		}
		return result[i].Code < result[j].Code
	})
	return result
}

func normalizeRankingManualTiebreakerInputs(pool domain.Pool, updatedBy string, reason string, inputs []ports.RankingManualTiebreakerInput, now time.Time) ([]domain.RankingManualTiebreaker, error) {
	if len(inputs) > len(pool.Participants) {
		return nil, domain.ErrInvalidInput
	}

	participants := make(map[string]struct{}, len(pool.Participants))
	for _, participant := range pool.Participants {
		participants[participant.UserID] = struct{}{}
	}

	seen := make(map[string]struct{}, len(inputs))
	decisions := make([]domain.RankingManualTiebreaker, 0, len(inputs))
	for index, input := range inputs {
		userID := strings.TrimSpace(input.UserID)
		if userID == "" {
			return nil, domain.ErrInvalidInput
		}
		if _, ok := participants[userID]; !ok {
			return nil, domain.ErrInvalidInput
		}
		if _, ok := seen[userID]; ok {
			return nil, domain.ErrInvalidInput
		}
		seen[userID] = struct{}{}
		decisions = append(decisions, domain.RankingManualTiebreaker{
			PoolID:    pool.ID,
			UserID:    userID,
			Priority:  index + 1,
			Reason:    reason,
			UpdatedBy: updatedBy,
			UpdatedAt: now,
		})
	}
	return decisions, nil
}

func defaultPrizeDescription(position int) string {
	return "Posicion " + strconv.Itoa(position)
}

func buildPrizePreview(pool domain.Pool, rules []domain.PrizeRule, payments []domain.Payment) domain.PrizePreview {
	preview := domain.PrizePreview{
		PoolID:           pool.ID,
		Currency:         normalizePoolCurrency(pool.Currency),
		RankingTiePolicy: normalizeRankingTiePolicy(pool.RankingTiePolicy),
		Rules:            sortedPrizeRules(rules),
	}
	for _, payment := range payments {
		if payment.Status == domain.PaymentStatusConfirmed {
			preview.ConfirmedTotalCents += payment.AmountCents
		}
	}
	preview.PrizePoolPercentage, preview.PrizePoolTotalCents, preview.AdminFeeCents = calculatePrizePoolTotals(
		preview.ConfirmedTotalCents,
		pool.PrizePoolPercentage,
	)

	preview.Payouts = buildPrizePayouts(preview.PrizePoolTotalCents, preview.Rules)
	return preview
}

func calculatePrizePoolTotals(confirmedTotalCents int64, percentage float64) (float64, int64, int64) {
	effectivePercentage := effectivePrizePoolPercentage(percentage)
	prizePoolTotalCents := int64(math.Round(float64(confirmedTotalCents) * effectivePercentage / 100))
	adminFeeCents := confirmedTotalCents - prizePoolTotalCents
	if adminFeeCents < 0 {
		adminFeeCents = 0
	}
	return effectivePercentage, prizePoolTotalCents, adminFeeCents
}

func effectivePrizePoolPercentage(percentage float64) float64 {
	if percentage <= 0 || percentage > 100 || math.IsNaN(percentage) || math.IsInf(percentage, 0) {
		return domain.DefaultPrizePoolPercentage
	}
	return percentage
}

func sortedPrizeRules(rules []domain.PrizeRule) []domain.PrizeRule {
	sortedRules := append([]domain.PrizeRule(nil), rules...)
	sort.Slice(sortedRules, func(i int, j int) bool {
		return sortedRules[i].Position < sortedRules[j].Position
	})
	return sortedRules
}

func buildPrizePayouts(confirmedTotalCents int64, rules []domain.PrizeRule) []domain.PrizePayout {
	payouts := make([]domain.PrizePayout, 0, len(rules))
	allocatedCents := int64(0)
	for index, rule := range sortedPrizeRules(rules) {
		estimatedAmountCents := int64(math.Round(float64(confirmedTotalCents) * rule.Percentage / 100))
		if index == len(rules)-1 {
			estimatedAmountCents = confirmedTotalCents - allocatedCents
		}
		allocatedCents += estimatedAmountCents
		payouts = append(payouts, domain.PrizePayout{
			Position:             rule.Position,
			Percentage:           rule.Percentage,
			EstimatedAmountCents: estimatedAmountCents,
			Description:          rule.Description,
		})
	}

	return payouts
}

func normalizeScoringRuleInputs(inputs []ports.ScoringRuleInput) ([]domain.ScoringRule, error) {
	if len(inputs) == 0 {
		return nil, domain.ErrInvalidInput
	}

	rulesByCode := make(map[string]domain.ScoringRule, len(domain.DefaultScoringRules()))
	for _, rule := range domain.DefaultScoringRules() {
		rulesByCode[rule.Code] = rule
	}

	seen := make(map[string]struct{}, len(inputs))
	for _, input := range inputs {
		code := strings.TrimSpace(input.Code)
		if !isKnownScoringRule(code) {
			return nil, domain.ErrInvalidInput
		}
		if _, exists := seen[code]; exists {
			return nil, domain.ErrInvalidInput
		}
		if input.Points < 0 || input.Points > domain.MaxScoringRulePoints {
			return nil, domain.ErrInvalidInput
		}

		seen[code] = struct{}{}
		rulesByCode[code] = domain.ScoringRule{
			Code:    code,
			Points:  input.Points,
			Enabled: input.Enabled,
		}
	}

	return scoringRulesInDefaultOrder(rulesByCode), nil
}

func scoringRulesWithDefaults(rules []domain.ScoringRule) []domain.ScoringRule {
	rulesByCode := make(map[string]domain.ScoringRule, len(domain.DefaultScoringRules()))
	for _, rule := range domain.DefaultScoringRules() {
		rulesByCode[rule.Code] = rule
	}
	for _, rule := range rules {
		code := strings.TrimSpace(rule.Code)
		if !isKnownScoringRule(code) || rule.Points < 0 || rule.Points > domain.MaxScoringRulePoints {
			continue
		}
		rulesByCode[code] = domain.ScoringRule{
			Code:    code,
			Points:  rule.Points,
			Enabled: rule.Enabled,
		}
	}

	return scoringRulesInDefaultOrder(rulesByCode)
}

func scoringRulesInDefaultOrder(rulesByCode map[string]domain.ScoringRule) []domain.ScoringRule {
	defaults := domain.DefaultScoringRules()
	rules := make([]domain.ScoringRule, 0, len(defaults))
	for _, defaultRule := range defaults {
		rules = append(rules, rulesByCode[defaultRule.Code])
	}

	return rules
}

func normalizePredictionModeInput(value string) (domain.PredictionMode, error) {
	switch domain.PredictionMode(strings.TrimSpace(value)) {
	case domain.PredictionModeScore:
		return domain.PredictionModeScore, nil
	case domain.PredictionModeOutcome:
		return domain.PredictionModeOutcome, nil
	case domain.PredictionModeScoreWithOutcome:
		return domain.PredictionModeScoreWithOutcome, nil
	default:
		return "", domain.ErrInvalidInput
	}
}

func normalizeMatchResultScoringModeInput(value string) (domain.MatchResultScoringMode, error) {
	switch domain.MatchResultScoringMode(strings.TrimSpace(value)) {
	case domain.MatchResultScoringModeExclusive:
		return domain.MatchResultScoringModeExclusive, nil
	case domain.MatchResultScoringModeCumulative:
		return domain.MatchResultScoringModeCumulative, nil
	default:
		return "", domain.ErrInvalidInput
	}
}

func isKnownScoringRule(code string) bool {
	switch code {
	case domain.ScoringRuleExactScore, domain.ScoringRuleScoreDifference, domain.ScoringRuleMatchResult, domain.ScoringRuleGroupPositionExact, domain.ScoringRuleUnderdogBonus:
		return true
	default:
		return false
	}
}

func normalizeInviteCode(value string) string {
	return strings.ToUpper(strings.TrimSpace(value))
}

func buildPoolTheme(input ports.PoolThemeInput, poolName string, now time.Time) (domain.PoolTheme, error) {
	theme := domain.PoolTheme{
		DisplayName:    strings.TrimSpace(input.DisplayName),
		LogoURL:        strings.TrimSpace(input.LogoURL),
		BannerURL:      strings.TrimSpace(input.BannerURL),
		MascotURL:      strings.TrimSpace(input.MascotURL),
		PrimaryColor:   normalizeThemeColor(input.PrimaryColor, "#0F766E"),
		SecondaryColor: normalizeThemeColor(input.SecondaryColor, "#111827"),
		AccentColor:    normalizeThemeColor(input.AccentColor, "#F59E0B"),
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if theme.DisplayName == "" {
		theme.DisplayName = poolName
	}
	if strings.ContainsAny(theme.DisplayName, "<>") {
		return domain.PoolTheme{}, domain.ErrInvalidInput
	}
	if !isValidThemeColor(theme.PrimaryColor) || !isValidThemeColor(theme.SecondaryColor) || !isValidThemeColor(theme.AccentColor) {
		return domain.PoolTheme{}, domain.ErrInvalidInput
	}
	if !isValidThemeAssetURL(theme.LogoURL) || !isValidThemeAssetURL(theme.BannerURL) || !isValidThemeAssetURL(theme.MascotURL) {
		return domain.PoolTheme{}, domain.ErrInvalidInput
	}

	return theme, nil
}

func poolThemeInputWithTemplate(input ports.PoolThemeInput, template domain.TournamentTheme) ports.PoolThemeInput {
	input.LogoURL = defaultString(strings.TrimSpace(input.LogoURL), strings.TrimSpace(template.LogoURL))
	input.BannerURL = defaultString(strings.TrimSpace(input.BannerURL), strings.TrimSpace(template.BannerURL))
	input.MascotURL = defaultString(strings.TrimSpace(input.MascotURL), strings.TrimSpace(template.MascotURL))
	input.PrimaryColor = defaultString(strings.TrimSpace(input.PrimaryColor), strings.TrimSpace(template.PrimaryColor))
	input.SecondaryColor = defaultString(strings.TrimSpace(input.SecondaryColor), strings.TrimSpace(template.SecondaryColor))
	input.AccentColor = defaultString(strings.TrimSpace(input.AccentColor), strings.TrimSpace(template.AccentColor))

	return input
}

func normalizeThemeColor(value string, fallback string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return fallback
	}

	return strings.ToUpper(trimmed)
}

func isValidThemeColor(value string) bool {
	if len(value) != 4 && len(value) != 7 {
		return false
	}
	if value[0] != '#' {
		return false
	}
	for _, char := range value[1:] {
		if (char < '0' || char > '9') && (char < 'A' || char > 'F') {
			return false
		}
	}

	return true
}

func isValidThemeAssetURL(value string) bool {
	if value == "" {
		return true
	}
	if strings.HasPrefix(value, "/") {
		return !strings.HasPrefix(value, "//")
	}

	parsed, err := url.Parse(value)
	if err != nil {
		return false
	}

	return (parsed.Scheme == "https" || parsed.Scheme == "http") && parsed.Host != ""
}

func defaultString(value string, fallback string) string {
	if value == "" {
		return fallback
	}

	return value
}

func newInviteCode() (string, error) {
	var b [8]byte
	if _, err := io.ReadFull(inviteRandomReader, b[:]); err != nil {
		return "", err
	}

	return strings.TrimRight(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b[:]), "="), nil
}
