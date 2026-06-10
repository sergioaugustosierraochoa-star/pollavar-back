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

type PoolRepository struct {
	mu                          sync.RWMutex
	pools                       map[string]domain.Pool
	byInvite                    map[string]string
	payments                    map[string]domain.Payment
	joinRequests                map[string]domain.PoolJoinRequest
	rankingTiebreakers          map[string]domain.RankingTiebreaker
	rankingManualTiebreakers    map[string]domain.RankingManualTiebreaker
	rankingManualAuditLogs      []domain.RankingManualTiebreakerAuditLog
	predictionSettingsOverrides map[string]domain.PredictionSettingsOverride
}

func NewPoolRepository() *PoolRepository {
	return &PoolRepository{
		pools:                       make(map[string]domain.Pool),
		byInvite:                    make(map[string]string),
		payments:                    make(map[string]domain.Payment),
		joinRequests:                make(map[string]domain.PoolJoinRequest),
		rankingTiebreakers:          make(map[string]domain.RankingTiebreaker),
		rankingManualTiebreakers:    make(map[string]domain.RankingManualTiebreaker),
		rankingManualAuditLogs:      make([]domain.RankingManualTiebreakerAuditLog, 0),
		predictionSettingsOverrides: make(map[string]domain.PredictionSettingsOverride),
	}
}

func (r *PoolRepository) Create(ctx context.Context, pool domain.Pool, owner domain.PoolParticipant) (domain.Pool, error) {
	if err := ctx.Err(); err != nil {
		return domain.Pool{}, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	inviteCode := strings.ToUpper(strings.TrimSpace(pool.InviteCode))
	if _, exists := r.byInvite[inviteCode]; exists {
		return domain.Pool{}, domain.ErrPoolInviteCodeAlreadyExists
	}

	poolID, err := newID()
	if err != nil {
		return domain.Pool{}, err
	}
	participantID, err := newID()
	if err != nil {
		return domain.Pool{}, err
	}
	themeID, err := newID()
	if err != nil {
		return domain.Pool{}, err
	}

	pool.ID = poolID
	pool.InviteCode = inviteCode
	if pool.PredictionMode == "" {
		pool.PredictionMode = domain.DefaultPredictionMode()
	}
	if pool.MatchResultScoringMode == "" {
		pool.MatchResultScoringMode = domain.DefaultMatchResultScoringMode()
	}
	pool.CurrentUserRole = owner.Role
	pool.CurrentUserID = owner.UserID
	pool.Theme.ID = themeID
	pool.Theme.PoolID = pool.ID
	owner.ID = participantID
	owner.PoolID = pool.ID
	pool.Participants = []domain.PoolParticipant{owner}

	r.pools[pool.ID] = clonePool(pool)
	r.byInvite[pool.InviteCode] = pool.ID

	return clonePool(pool), nil
}

func (r *PoolRepository) ListByUser(ctx context.Context, userID string) ([]domain.Pool, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	pools := make([]domain.Pool, 0)
	for _, pool := range r.pools {
		if participant, ok := findPoolParticipant(pool, userID); ok {
			clonedPool := clonePool(pool)
			clonedPool.CurrentUserRole = participant.Role
			clonedPool.CurrentUserID = userID
			clonedPool.Participants = []domain.PoolParticipant{participant}
			pools = append(pools, clonedPool)
		}
	}
	sort.Slice(pools, func(i int, j int) bool {
		return pools[i].CreatedAt.After(pools[j].CreatedAt)
	})

	return pools, nil
}

func (r *PoolRepository) GetByIDForUser(ctx context.Context, id string, userID string) (domain.Pool, error) {
	if err := ctx.Err(); err != nil {
		return domain.Pool{}, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	pool, exists := r.pools[strings.TrimSpace(id)]
	participant, ok := findPoolParticipant(pool, userID)
	if !exists || !ok {
		return domain.Pool{}, domain.ErrPoolNotFound
	}

	clonedPool := clonePool(pool)
	clonedPool.CurrentUserRole = participant.Role
	clonedPool.CurrentUserID = userID
	return clonedPool, nil
}

func (r *PoolRepository) CreateJoinRequestByInviteCode(ctx context.Context, inviteCode string, userID string, requestedAt time.Time) (domain.PoolJoinRequest, error) {
	if err := ctx.Err(); err != nil {
		return domain.PoolJoinRequest{}, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	poolID, exists := r.byInvite[strings.ToUpper(strings.TrimSpace(inviteCode))]
	if !exists {
		return domain.PoolJoinRequest{}, domain.ErrPoolNotFound
	}

	pool := r.pools[poolID]
	status := domain.PoolJoinRequestStatusPending
	var reviewedAt *time.Time
	reviewedBy := ""
	if _, ok := findPoolParticipant(pool, userID); ok {
		status = domain.PoolJoinRequestStatusApproved
		reviewedAt = &requestedAt
		reviewedBy = userID
	}

	key := poolJoinRequestKey(poolID, userID)
	request, exists := r.joinRequests[key]
	if !exists {
		requestID, err := newID()
		if err != nil {
			return domain.PoolJoinRequest{}, err
		}
		request = domain.PoolJoinRequest{
			ID:          requestID,
			PoolID:      poolID,
			UserID:      userID,
			UserName:    userID,
			Username:    userID,
			RequestedAt: requestedAt,
		}
	}
	request.Status = status
	request.RequestedAt = requestedAt
	request.ReviewedAt = reviewedAt
	request.ReviewedByID = reviewedBy
	r.joinRequests[key] = request
	return request, nil
}

func (r *PoolRepository) ListJoinRequests(ctx context.Context, poolID string) ([]domain.PoolJoinRequest, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	if _, exists := r.pools[strings.TrimSpace(poolID)]; !exists {
		return nil, domain.ErrPoolNotFound
	}

	requests := make([]domain.PoolJoinRequest, 0)
	for _, request := range r.joinRequests {
		if request.PoolID == strings.TrimSpace(poolID) {
			requests = append(requests, request)
		}
	}
	sort.Slice(requests, func(i int, j int) bool {
		if requests[i].Status != requests[j].Status {
			return requests[i].Status == domain.PoolJoinRequestStatusPending
		}
		return requests[i].RequestedAt.After(requests[j].RequestedAt)
	})
	return requests, nil
}

func (r *PoolRepository) ApproveJoinRequest(ctx context.Context, poolID string, requestID string, actorID string, reviewedAt time.Time) (domain.PoolJoinRequest, error) {
	return r.reviewJoinRequest(ctx, poolID, requestID, actorID, reviewedAt, domain.PoolJoinRequestStatusApproved)
}

func (r *PoolRepository) RejectJoinRequest(ctx context.Context, poolID string, requestID string, actorID string, reviewedAt time.Time) (domain.PoolJoinRequest, error) {
	return r.reviewJoinRequest(ctx, poolID, requestID, actorID, reviewedAt, domain.PoolJoinRequestStatusRejected)
}

func (r *PoolRepository) ListScoringRules(ctx context.Context, poolID string) ([]domain.ScoringRule, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	pool, exists := r.pools[strings.TrimSpace(poolID)]
	if !exists {
		return nil, domain.ErrPoolNotFound
	}

	return slices.Clone(pool.ScoringRules), nil
}

func (r *PoolRepository) ReplaceScoringRules(ctx context.Context, poolID string, rules []domain.ScoringRule) ([]domain.ScoringRule, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	pool, exists := r.pools[strings.TrimSpace(poolID)]
	if !exists {
		return nil, domain.ErrPoolNotFound
	}

	pool.ScoringRules = slices.Clone(rules)
	r.pools[pool.ID] = clonePool(pool)

	return slices.Clone(pool.ScoringRules), nil
}

func (r *PoolRepository) UpdatePredictionSettings(ctx context.Context, poolID string, predictionMode domain.PredictionMode, matchResultScoringMode domain.MatchResultScoringMode, updatedAt time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	pool, exists := r.pools[strings.TrimSpace(poolID)]
	if !exists {
		return domain.ErrPoolNotFound
	}

	pool.PredictionMode = predictionMode
	pool.MatchResultScoringMode = matchResultScoringMode
	pool.UpdatedAt = updatedAt
	r.pools[pool.ID] = clonePool(pool)

	return nil
}

func (r *PoolRepository) UpdateRankingTiePolicy(ctx context.Context, poolID string, policy string, updatedAt time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	pool, exists := r.pools[strings.TrimSpace(poolID)]
	if !exists {
		return domain.ErrPoolNotFound
	}

	pool.RankingTiePolicy = policy
	pool.UpdatedAt = updatedAt
	r.pools[pool.ID] = clonePool(pool)

	return nil
}

func (r *PoolRepository) ListRankingTiebreakers(ctx context.Context, poolID string) ([]domain.RankingTiebreaker, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	normalizedPoolID := strings.TrimSpace(poolID)
	tiebreakers := make([]domain.RankingTiebreaker, 0)
	for _, tiebreaker := range r.rankingTiebreakers {
		if tiebreaker.PoolID == normalizedPoolID {
			tiebreakers = append(tiebreakers, tiebreaker)
		}
	}
	sort.SliceStable(tiebreakers, func(i int, j int) bool {
		if tiebreakers[i].Priority != tiebreakers[j].Priority {
			return tiebreakers[i].Priority < tiebreakers[j].Priority
		}
		return tiebreakers[i].Code < tiebreakers[j].Code
	})
	return tiebreakers, nil
}

func (r *PoolRepository) ReplaceRankingTiebreakers(ctx context.Context, poolID string, tiebreakers []domain.RankingTiebreaker) ([]domain.RankingTiebreaker, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	normalizedPoolID := strings.TrimSpace(poolID)
	for key, tiebreaker := range r.rankingTiebreakers {
		if tiebreaker.PoolID == normalizedPoolID {
			delete(r.rankingTiebreakers, key)
		}
	}
	replaced := make([]domain.RankingTiebreaker, 0, len(tiebreakers))
	for _, tiebreaker := range tiebreakers {
		tiebreaker.PoolID = normalizedPoolID
		if tiebreaker.ID == "" {
			id, err := newID()
			if err != nil {
				return nil, err
			}
			tiebreaker.ID = id
		}
		r.rankingTiebreakers[normalizedPoolID+"|"+tiebreaker.Code] = tiebreaker
		replaced = append(replaced, tiebreaker)
	}
	sort.SliceStable(replaced, func(i int, j int) bool {
		if replaced[i].Priority != replaced[j].Priority {
			return replaced[i].Priority < replaced[j].Priority
		}
		return replaced[i].Code < replaced[j].Code
	})
	return replaced, nil
}

func (r *PoolRepository) ListRankingManualTiebreakers(ctx context.Context, poolID string) ([]domain.RankingManualTiebreaker, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	normalizedPoolID := strings.TrimSpace(poolID)
	decisions := make([]domain.RankingManualTiebreaker, 0)
	for _, decision := range r.rankingManualTiebreakers {
		if decision.PoolID == normalizedPoolID {
			decisions = append(decisions, decision)
		}
	}
	sortRankingManualTiebreakers(decisions)
	return decisions, nil
}

func (r *PoolRepository) ReplaceRankingManualTiebreakers(ctx context.Context, poolID string, decisions []domain.RankingManualTiebreaker, audit domain.RankingManualTiebreakerAuditLog) ([]domain.RankingManualTiebreaker, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	normalizedPoolID := strings.TrimSpace(poolID)
	for key, decision := range r.rankingManualTiebreakers {
		if decision.PoolID == normalizedPoolID {
			delete(r.rankingManualTiebreakers, key)
		}
	}
	replaced := make([]domain.RankingManualTiebreaker, 0, len(decisions))
	for _, decision := range decisions {
		decision.PoolID = normalizedPoolID
		if decision.ID == "" {
			id, err := newID()
			if err != nil {
				return nil, err
			}
			decision.ID = id
		}
		r.rankingManualTiebreakers[normalizedPoolID+"|"+decision.UserID] = decision
		replaced = append(replaced, decision)
	}
	sortRankingManualTiebreakers(replaced)
	if audit.PoolID != "" {
		if audit.ID == "" {
			id, err := newID()
			if err != nil {
				return nil, err
			}
			audit.ID = id
		}
		audit.PoolID = normalizedPoolID
		audit.Current = replaced
		r.rankingManualAuditLogs = append(r.rankingManualAuditLogs, audit)
	}
	return replaced, nil
}

func (r *PoolRepository) ListRankingManualTiebreakerAuditLogs(ctx context.Context, poolID string) ([]domain.RankingManualTiebreakerAuditLog, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	normalizedPoolID := strings.TrimSpace(poolID)
	logs := make([]domain.RankingManualTiebreakerAuditLog, 0)
	for _, log := range r.rankingManualAuditLogs {
		if log.PoolID == normalizedPoolID {
			logs = append(logs, log)
		}
	}
	sort.SliceStable(logs, func(i int, j int) bool {
		return logs[i].CreatedAt.After(logs[j].CreatedAt)
	})
	return logs, nil
}

func (r *PoolRepository) ListPredictionSettingsOverrides(ctx context.Context, poolID string) ([]domain.PredictionSettingsOverride, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	normalizedPoolID := strings.TrimSpace(poolID)
	if _, exists := r.pools[normalizedPoolID]; !exists {
		return nil, domain.ErrPoolNotFound
	}

	overrides := make([]domain.PredictionSettingsOverride, 0)
	for _, override := range r.predictionSettingsOverrides {
		if override.PoolID == normalizedPoolID {
			overrides = append(overrides, clonePredictionSettingsOverride(override))
		}
	}
	sortPredictionSettingsOverrides(overrides)

	return overrides, nil
}

func (r *PoolRepository) ReplacePredictionSettingsOverrides(ctx context.Context, poolID string, overrides []domain.PredictionSettingsOverride) ([]domain.PredictionSettingsOverride, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	normalizedPoolID := strings.TrimSpace(poolID)
	if _, exists := r.pools[normalizedPoolID]; !exists {
		return nil, domain.ErrPoolNotFound
	}

	for key, override := range r.predictionSettingsOverrides {
		if override.PoolID == normalizedPoolID {
			delete(r.predictionSettingsOverrides, key)
		}
	}

	saved := make([]domain.PredictionSettingsOverride, 0, len(overrides))
	for _, override := range overrides {
		nextOverride := clonePredictionSettingsOverride(override)
		if nextOverride.ID == "" {
			overrideID, err := newID()
			if err != nil {
				return nil, err
			}
			nextOverride.ID = overrideID
		}
		nextOverride.PoolID = normalizedPoolID
		r.predictionSettingsOverrides[predictionSettingsOverrideKey(nextOverride)] = clonePredictionSettingsOverride(nextOverride)
		saved = append(saved, clonePredictionSettingsOverride(nextOverride))
	}
	sortPredictionSettingsOverrides(saved)

	return saved, nil
}

func (r *PoolRepository) UpdateTheme(ctx context.Context, poolID string, theme domain.PoolTheme) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	normalizedPoolID := strings.TrimSpace(poolID)
	pool, exists := r.pools[normalizedPoolID]
	if !exists {
		return domain.ErrPoolNotFound
	}

	theme.ID = pool.Theme.ID
	theme.PoolID = pool.ID
	if theme.CreatedAt.IsZero() {
		theme.CreatedAt = pool.Theme.CreatedAt
	}
	pool.Theme = clonePoolTheme(theme)
	pool.UpdatedAt = theme.UpdatedAt
	r.pools[normalizedPoolID] = clonePool(pool)

	return nil
}

func (r *PoolRepository) ListPrizeRules(ctx context.Context, poolID string) ([]domain.PrizeRule, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	pool, exists := r.pools[strings.TrimSpace(poolID)]
	if !exists {
		return nil, domain.ErrPoolNotFound
	}

	return slices.Clone(pool.PrizeRules), nil
}

func (r *PoolRepository) ReplacePrizeRules(ctx context.Context, poolID string, rules []domain.PrizeRule) ([]domain.PrizeRule, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	pool, exists := r.pools[strings.TrimSpace(poolID)]
	if !exists {
		return nil, domain.ErrPoolNotFound
	}

	pool.PrizeRules = slices.Clone(rules)
	for index := range pool.PrizeRules {
		if pool.PrizeRules[index].ID == "" {
			prizeRuleID, err := newID()
			if err != nil {
				return nil, err
			}
			pool.PrizeRules[index].ID = prizeRuleID
		}
		pool.PrizeRules[index].PoolID = pool.ID
	}
	sort.Slice(pool.PrizeRules, func(i int, j int) bool {
		return pool.PrizeRules[i].Position < pool.PrizeRules[j].Position
	})
	r.pools[pool.ID] = clonePool(pool)

	return slices.Clone(pool.PrizeRules), nil
}

func (r *PoolRepository) ReplacePrizeConfiguration(ctx context.Context, poolID string, percentage float64, rules []domain.PrizeRule, updatedAt time.Time) ([]domain.PrizeRule, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	normalizedPoolID := strings.TrimSpace(poolID)
	pool, exists := r.pools[normalizedPoolID]
	if !exists {
		return nil, domain.ErrPoolNotFound
	}

	pool.PrizePoolPercentage = percentage
	pool.UpdatedAt = updatedAt
	pool.PrizeRules = slices.Clone(rules)
	for index := range pool.PrizeRules {
		if pool.PrizeRules[index].ID == "" {
			prizeRuleID, err := newID()
			if err != nil {
				return nil, err
			}
			pool.PrizeRules[index].ID = prizeRuleID
		}
		pool.PrizeRules[index].PoolID = pool.ID
	}
	sort.Slice(pool.PrizeRules, func(i int, j int) bool {
		return pool.PrizeRules[i].Position < pool.PrizeRules[j].Position
	})
	r.pools[normalizedPoolID] = clonePool(pool)

	return slices.Clone(pool.PrizeRules), nil
}

func (r *PoolRepository) UpdatePrizePoolPercentage(ctx context.Context, poolID string, percentage float64, updatedAt time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	normalizedPoolID := strings.TrimSpace(poolID)
	pool, exists := r.pools[normalizedPoolID]
	if !exists {
		return domain.ErrPoolNotFound
	}

	pool.PrizePoolPercentage = percentage
	pool.UpdatedAt = updatedAt
	r.pools[normalizedPoolID] = clonePool(pool)

	return nil
}

func (r *PoolRepository) ListPayments(ctx context.Context, poolID string) ([]domain.Payment, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	normalizedPoolID := strings.TrimSpace(poolID)
	if _, exists := r.pools[normalizedPoolID]; !exists {
		return nil, domain.ErrPoolNotFound
	}

	payments := make([]domain.Payment, 0)
	for _, payment := range r.payments {
		if payment.PoolID == normalizedPoolID {
			payments = append(payments, clonePayment(payment))
		}
	}
	sort.Slice(payments, func(i int, j int) bool {
		return payments[i].UpdatedAt.After(payments[j].UpdatedAt)
	})

	return payments, nil
}

func (r *PoolRepository) UpsertPayment(ctx context.Context, payment domain.Payment) (domain.Payment, error) {
	if err := ctx.Err(); err != nil {
		return domain.Payment{}, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	poolID := strings.TrimSpace(payment.PoolID)
	userID := strings.TrimSpace(payment.UserID)
	pool, exists := r.pools[poolID]
	if !exists {
		return domain.Payment{}, domain.ErrPoolNotFound
	}
	participantIndex := -1
	for index, participant := range pool.Participants {
		if participant.UserID == userID {
			participantIndex = index
			break
		}
	}
	if participantIndex < 0 {
		hasPendingJoinRequest := false
		for _, request := range r.joinRequests {
			if request.PoolID == poolID && request.UserID == userID && request.Status == domain.PoolJoinRequestStatusPending {
				hasPendingJoinRequest = true
				break
			}
		}
		if !hasPendingJoinRequest {
			return domain.Payment{}, domain.ErrUserNotFound
		}
	}

	key := paymentKey(poolID, userID)
	if existingPayment, exists := r.payments[key]; exists {
		payment.ID = existingPayment.ID
		payment.CreatedAt = existingPayment.CreatedAt
	} else {
		paymentID, err := newID()
		if err != nil {
			return domain.Payment{}, err
		}
		payment.ID = paymentID
	}
	payment.PoolID = poolID
	payment.UserID = userID

	if participantIndex >= 0 {
		if payment.Status == domain.PaymentStatusConfirmed {
			pool.Participants[participantIndex].PaymentStatus = payment.Status
		} else if pool.Participants[participantIndex].Role == domain.PoolParticipantRoleParticipant {
			pool.Participants = append(pool.Participants[:participantIndex], pool.Participants[participantIndex+1:]...)
			requestKey := poolJoinRequestKey(pool.ID, userID)
			request := r.joinRequests[requestKey]
			if request.ID == "" {
				requestID, err := newID()
				if err != nil {
					return domain.Payment{}, err
				}
				request.ID = requestID
				request.PoolID = pool.ID
				request.UserID = userID
			}
			request.Status = domain.PoolJoinRequestStatusPending
			request.RequestedAt = payment.UpdatedAt
			request.ReviewedAt = nil
			request.ReviewedByID = ""
			r.joinRequests[requestKey] = request
		} else {
			pool.Participants[participantIndex].PaymentStatus = payment.Status
		}
		r.pools[pool.ID] = clonePool(pool)
	}
	r.payments[key] = clonePayment(payment)

	return clonePayment(payment), nil
}

func paymentKey(poolID string, userID string) string {
	return strings.TrimSpace(poolID) + ":" + strings.TrimSpace(userID)
}

func poolJoinRequestKey(poolID string, userID string) string {
	return strings.TrimSpace(poolID) + ":" + strings.TrimSpace(userID)
}

func (r *PoolRepository) reviewJoinRequest(ctx context.Context, poolID string, requestID string, actorID string, reviewedAt time.Time, status domain.PoolJoinRequestStatus) (domain.PoolJoinRequest, error) {
	if err := ctx.Err(); err != nil {
		return domain.PoolJoinRequest{}, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	pool, exists := r.pools[strings.TrimSpace(poolID)]
	if !exists {
		return domain.PoolJoinRequest{}, domain.ErrPoolNotFound
	}

	key := ""
	var request domain.PoolJoinRequest
	for requestKey, candidate := range r.joinRequests {
		if candidate.PoolID == strings.TrimSpace(poolID) && candidate.ID == strings.TrimSpace(requestID) {
			key = requestKey
			request = candidate
			break
		}
	}
	if key == "" || request.Status != domain.PoolJoinRequestStatusPending {
		return domain.PoolJoinRequest{}, domain.ErrPoolNotFound
	}

	if status == domain.PoolJoinRequestStatusApproved && pool.EntryFeeCents > 0 {
		payment, ok := r.payments[paymentKey(pool.ID, request.UserID)]
		if !ok || payment.Status != domain.PaymentStatusConfirmed {
			return domain.PoolJoinRequest{}, domain.ErrPaymentRequired
		}
	}

	request.Status = status
	request.ReviewedAt = &reviewedAt
	request.ReviewedByID = strings.TrimSpace(actorID)
	r.joinRequests[key] = request

	if status == domain.PoolJoinRequestStatusApproved {
		if _, ok := findPoolParticipant(pool, request.UserID); !ok {
			participantID, err := newID()
			if err != nil {
				return domain.PoolJoinRequest{}, err
			}
			pool.Participants = append(pool.Participants, domain.PoolParticipant{
				ID:            participantID,
				PoolID:        pool.ID,
				UserID:        request.UserID,
				Role:          domain.PoolParticipantRoleParticipant,
				PaymentStatus: domain.PaymentStatusConfirmed,
				PrizeEligible: true,
				JoinedAt:      reviewedAt,
			})
			r.pools[pool.ID] = clonePool(pool)
		}
	}

	return request, nil
}

func predictionSettingsOverrideKey(override domain.PredictionSettingsOverride) string {
	targetID := strings.TrimSpace(override.StageID)
	if override.ScopeType == domain.PredictionSettingsOverrideScopeMatch {
		targetID = strings.TrimSpace(override.MatchID)
	}

	return strings.TrimSpace(override.PoolID) + ":" + string(override.ScopeType) + ":" + targetID
}

func sortPredictionSettingsOverrides(overrides []domain.PredictionSettingsOverride) {
	sort.Slice(overrides, func(i int, j int) bool {
		if overrides[i].ScopeType != overrides[j].ScopeType {
			return overrides[i].ScopeType < overrides[j].ScopeType
		}
		if overrides[i].StageID != overrides[j].StageID {
			return overrides[i].StageID < overrides[j].StageID
		}
		return overrides[i].MatchID < overrides[j].MatchID
	})
}

func sortRankingManualTiebreakers(decisions []domain.RankingManualTiebreaker) {
	sort.SliceStable(decisions, func(i int, j int) bool {
		if decisions[i].Priority != decisions[j].Priority {
			return decisions[i].Priority < decisions[j].Priority
		}
		return decisions[i].UserID < decisions[j].UserID
	})
}

func hasPoolParticipant(pool domain.Pool, userID string) bool {
	_, ok := findPoolParticipant(pool, userID)
	return ok
}

func findPoolParticipant(pool domain.Pool, userID string) (domain.PoolParticipant, bool) {
	for _, participant := range pool.Participants {
		if participant.UserID == userID {
			return participant, true
		}
	}

	return domain.PoolParticipant{}, false
}

func clonePool(pool domain.Pool) domain.Pool {
	pool.Participants = slices.Clone(pool.Participants)
	pool.PrizeRules = slices.Clone(pool.PrizeRules)
	pool.ScoringRules = slices.Clone(pool.ScoringRules)
	return pool
}

func clonePredictionSettingsOverride(override domain.PredictionSettingsOverride) domain.PredictionSettingsOverride {
	if override.PredictionMode != nil {
		predictionMode := *override.PredictionMode
		override.PredictionMode = &predictionMode
	}
	if override.MatchResultScoringMode != nil {
		matchResultScoringMode := *override.MatchResultScoringMode
		override.MatchResultScoringMode = &matchResultScoringMode
	}
	if override.UnderdogBonusEnabled != nil {
		underdogBonusEnabled := *override.UnderdogBonusEnabled
		override.UnderdogBonusEnabled = &underdogBonusEnabled
	}
	if override.UnderdogBonusPoints != nil {
		underdogBonusPoints := *override.UnderdogBonusPoints
		override.UnderdogBonusPoints = &underdogBonusPoints
	}
	return override
}

func clonePoolTheme(theme domain.PoolTheme) domain.PoolTheme {
	return theme
}

func clonePayment(payment domain.Payment) domain.Payment {
	if payment.ConfirmedAt != nil {
		confirmedAt := *payment.ConfirmedAt
		payment.ConfirmedAt = &confirmedAt
	}
	return payment
}
