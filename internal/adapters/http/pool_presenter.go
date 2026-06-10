package httpadapter

import (
	"time"

	"pollavar-back/internal/core/domain"
	"pollavar-back/internal/core/ports"
)

type poolResponse struct {
	ID                          string                    `json:"id"`
	TournamentID                string                    `json:"tournament_id"`
	Name                        string                    `json:"name"`
	Description                 string                    `json:"description"`
	InviteCode                  string                    `json:"invite_code"`
	EntryFeeCents               int64                     `json:"entry_fee_cents"`
	Currency                    string                    `json:"currency"`
	CollectionResponsibleUserID string                    `json:"collection_responsible_user_id"`
	PredictionCloseHoursBefore  int                       `json:"prediction_close_hours_before"`
	PredictionMode              string                    `json:"prediction_mode"`
	MatchResultScoringMode      string                    `json:"match_result_scoring_mode"`
	RankingTiePolicy            string                    `json:"ranking_tie_policy"`
	PrizePoolPercentage         float64                   `json:"prize_pool_percentage"`
	CreatedBy                   string                    `json:"created_by"`
	CreatedAt                   time.Time                 `json:"created_at"`
	UpdatedAt                   time.Time                 `json:"updated_at"`
	CurrentUserRole             string                    `json:"current_user_role"`
	Permissions                 poolPermissionsResponse   `json:"permissions"`
	Theme                       poolThemeResponse         `json:"theme"`
	Participants                []poolParticipantResponse `json:"participants"`
}

type poolPermissionsResponse struct {
	CanManagePool               bool `json:"can_manage_pool"`
	CanManagePayments           bool `json:"can_manage_payments"`
	CanManagePrizeRules         bool `json:"can_manage_prize_rules"`
	CanManageScoringRules       bool `json:"can_manage_scoring_rules"`
	CanManagePredictionSettings bool `json:"can_manage_prediction_settings"`
	CanManageTheme              bool `json:"can_manage_theme"`
	CanManageResults            bool `json:"can_manage_results"`
	CanManageUnderdogBonuses    bool `json:"can_manage_underdog_bonuses"`
	CanManageGlobalPredictions  bool `json:"can_manage_global_predictions"`
}

type poolThemeResponse struct {
	ID             string    `json:"id"`
	PoolID         string    `json:"pool_id"`
	DisplayName    string    `json:"display_name"`
	LogoURL        string    `json:"logo_url"`
	BannerURL      string    `json:"banner_url"`
	MascotURL      string    `json:"mascot_url"`
	PrimaryColor   string    `json:"primary_color"`
	SecondaryColor string    `json:"secondary_color"`
	AccentColor    string    `json:"accent_color"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type poolParticipantResponse struct {
	ID            string    `json:"id"`
	PoolID        string    `json:"pool_id"`
	UserID        string    `json:"user_id"`
	UserName      string    `json:"user_name"`
	Username      string    `json:"username"`
	Role          string    `json:"role"`
	PaymentStatus string    `json:"payment_status"`
	PrizeEligible bool      `json:"prize_eligible"`
	JoinedAt      time.Time `json:"joined_at"`
}

type joinPoolResponse struct {
	Status  string                  `json:"status"`
	Request poolJoinRequestResponse `json:"request"`
}

type poolJoinRequestResponse struct {
	ID           string     `json:"id"`
	PoolID       string     `json:"pool_id"`
	UserID       string     `json:"user_id"`
	UserName     string     `json:"user_name"`
	Username     string     `json:"username"`
	Status       string     `json:"status"`
	RequestedAt  time.Time  `json:"requested_at"`
	ReviewedAt   *time.Time `json:"reviewed_at"`
	ReviewedByID string     `json:"reviewed_by_id"`
}

type scoringRuleResponse struct {
	Code    string `json:"code"`
	Points  int    `json:"points"`
	Enabled bool   `json:"enabled"`
}

type rankingTiebreakerResponse struct {
	ID        string    `json:"id"`
	PoolID    string    `json:"pool_id"`
	Code      string    `json:"code"`
	Priority  int       `json:"priority"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type rankingManualTiebreakerResponse struct {
	ID        string    `json:"id"`
	PoolID    string    `json:"pool_id"`
	UserID    string    `json:"user_id"`
	Priority  int       `json:"priority"`
	Reason    string    `json:"reason"`
	UpdatedBy string    `json:"updated_by"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type rankingManualTiebreakerAuditLogResponse struct {
	ID        string                            `json:"id"`
	PoolID    string                            `json:"pool_id"`
	ActorID   string                            `json:"actor_id"`
	Reason    string                            `json:"reason"`
	Previous  []rankingManualTiebreakerResponse `json:"previous"`
	Current   []rankingManualTiebreakerResponse `json:"current"`
	CreatedAt time.Time                         `json:"created_at"`
}

type paymentCollectionResponse struct {
	PoolID              string            `json:"pool_id"`
	Currency            string            `json:"currency"`
	ConfirmedTotalCents int64             `json:"confirmed_total_cents"`
	Payments            []paymentResponse `json:"payments"`
}

type paymentResponse struct {
	ID            string     `json:"id"`
	PoolID        string     `json:"pool_id"`
	UserID        string     `json:"user_id"`
	AmountCents   int64      `json:"amount_cents"`
	Currency      string     `json:"currency"`
	PaymentMethod string     `json:"payment_method"`
	Status        string     `json:"status"`
	Reference     string     `json:"reference"`
	ConfirmedBy   string     `json:"confirmed_by"`
	ConfirmedAt   *time.Time `json:"confirmed_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

type prizeRuleResponse struct {
	ID               string    `json:"id"`
	PoolID           string    `json:"pool_id"`
	Type             string    `json:"type"`
	Position         int       `json:"position"`
	Percentage       float64   `json:"percentage"`
	FixedAmountCents int64     `json:"fixed_amount_cents"`
	Currency         string    `json:"currency"`
	Description      string    `json:"description"`
	CreatedAt        time.Time `json:"created_at"`
}

type prizePreviewResponse struct {
	PoolID              string                `json:"pool_id"`
	Currency            string                `json:"currency"`
	ConfirmedTotalCents int64                 `json:"confirmed_total_cents"`
	PrizePoolPercentage float64               `json:"prize_pool_percentage"`
	PrizePoolTotalCents int64                 `json:"prize_pool_total_cents"`
	AdminFeeCents       int64                 `json:"admin_fee_cents"`
	RankingTiePolicy    string                `json:"ranking_tie_policy"`
	Rules               []prizeRuleResponse   `json:"rules"`
	Payouts             []prizePayoutResponse `json:"payouts"`
}

type prizePayoutResponse struct {
	Position             int     `json:"position"`
	Percentage           float64 `json:"percentage"`
	EstimatedAmountCents int64   `json:"estimated_amount_cents"`
	Description          string  `json:"description"`
}

func mapPools(pools []domain.Pool) []poolResponse {
	responses := make([]poolResponse, 0, len(pools))
	for _, pool := range pools {
		responses = append(responses, mapPool(pool))
	}

	return responses
}

func mapJoinPoolResult(result ports.JoinPoolResult) joinPoolResponse {
	return joinPoolResponse{
		Status:  result.Status,
		Request: mapPoolJoinRequest(result.Request),
	}
}

func mapPoolJoinRequests(requests []domain.PoolJoinRequest) []poolJoinRequestResponse {
	responses := make([]poolJoinRequestResponse, 0, len(requests))
	for _, request := range requests {
		responses = append(responses, mapPoolJoinRequest(request))
	}
	return responses
}

func mapPoolJoinRequest(request domain.PoolJoinRequest) poolJoinRequestResponse {
	return poolJoinRequestResponse{
		ID:           request.ID,
		PoolID:       request.PoolID,
		UserID:       request.UserID,
		UserName:     request.UserName,
		Username:     request.Username,
		Status:       string(request.Status),
		RequestedAt:  request.RequestedAt,
		ReviewedAt:   request.ReviewedAt,
		ReviewedByID: request.ReviewedByID,
	}
}

func mapPool(pool domain.Pool) poolResponse {
	participants := make([]poolParticipantResponse, 0, len(pool.Participants))
	for _, participant := range pool.Participants {
		participants = append(participants, mapPoolParticipant(participant))
	}

	return poolResponse{
		ID:                          pool.ID,
		TournamentID:                pool.TournamentID,
		Name:                        pool.Name,
		Description:                 pool.Description,
		InviteCode:                  pool.InviteCode,
		EntryFeeCents:               pool.EntryFeeCents,
		Currency:                    pool.Currency,
		CollectionResponsibleUserID: pool.CollectionResponsibleUserID,
		PredictionCloseHoursBefore:  pool.PredictionCloseHoursBefore,
		PredictionMode:              string(pool.PredictionMode),
		MatchResultScoringMode:      string(pool.MatchResultScoringMode),
		RankingTiePolicy:            pool.RankingTiePolicy,
		PrizePoolPercentage:         pool.PrizePoolPercentage,
		CreatedBy:                   pool.CreatedBy,
		CreatedAt:                   pool.CreatedAt,
		UpdatedAt:                   pool.UpdatedAt,
		CurrentUserRole:             string(pool.CurrentUserRole),
		Permissions:                 mapPoolPermissions(pool),
		Theme:                       mapPoolTheme(pool.Theme),
		Participants:                participants,
	}
}

func mapPoolPermissions(pool domain.Pool) poolPermissionsResponse {
	return poolPermissionsResponse{
		CanManagePool:               pool.CanManagePool(),
		CanManagePayments:           pool.CanManagePayments(pool.CurrentUserID),
		CanManagePrizeRules:         pool.CanManagePrizeRules(),
		CanManageScoringRules:       pool.CanManageScoringRules(),
		CanManagePredictionSettings: pool.CanManagePredictionSettings(),
		CanManageTheme:              pool.CanManageTheme(),
		CanManageResults:            pool.CanManageResults(),
		CanManageUnderdogBonuses:    pool.CanManageUnderdogBonuses(),
		CanManageGlobalPredictions:  pool.CanManagePredictionSettings(),
	}
}

func mapPoolTheme(theme domain.PoolTheme) poolThemeResponse {
	return poolThemeResponse{
		ID:             theme.ID,
		PoolID:         theme.PoolID,
		DisplayName:    theme.DisplayName,
		LogoURL:        theme.LogoURL,
		BannerURL:      theme.BannerURL,
		MascotURL:      theme.MascotURL,
		PrimaryColor:   theme.PrimaryColor,
		SecondaryColor: theme.SecondaryColor,
		AccentColor:    theme.AccentColor,
		CreatedAt:      theme.CreatedAt,
		UpdatedAt:      theme.UpdatedAt,
	}
}

func mapPoolParticipant(participant domain.PoolParticipant) poolParticipantResponse {
	username := participant.Username
	if username == "" {
		username = participant.UserID
	}
	userName := participant.UserName
	if userName == "" {
		userName = username
	}

	return poolParticipantResponse{
		ID:            participant.ID,
		PoolID:        participant.PoolID,
		UserID:        participant.UserID,
		UserName:      userName,
		Username:      username,
		Role:          string(participant.Role),
		PaymentStatus: string(participant.PaymentStatus),
		PrizeEligible: participant.PrizeEligible,
		JoinedAt:      participant.JoinedAt,
	}
}

func mapRankingTiebreakers(tiebreakers []domain.RankingTiebreaker) []rankingTiebreakerResponse {
	responses := make([]rankingTiebreakerResponse, 0, len(tiebreakers))
	for _, tiebreaker := range tiebreakers {
		responses = append(responses, rankingTiebreakerResponse{
			ID:        tiebreaker.ID,
			PoolID:    tiebreaker.PoolID,
			Code:      tiebreaker.Code,
			Priority:  tiebreaker.Priority,
			Enabled:   tiebreaker.Enabled,
			CreatedAt: tiebreaker.CreatedAt,
			UpdatedAt: tiebreaker.UpdatedAt,
		})
	}
	return responses
}

func mapRankingManualTiebreakers(decisions []domain.RankingManualTiebreaker) []rankingManualTiebreakerResponse {
	responses := make([]rankingManualTiebreakerResponse, 0, len(decisions))
	for _, decision := range decisions {
		responses = append(responses, rankingManualTiebreakerResponse{
			ID:        decision.ID,
			PoolID:    decision.PoolID,
			UserID:    decision.UserID,
			Priority:  decision.Priority,
			Reason:    decision.Reason,
			UpdatedBy: decision.UpdatedBy,
			CreatedAt: decision.CreatedAt,
			UpdatedAt: decision.UpdatedAt,
		})
	}
	return responses
}

func mapRankingManualTiebreakerAuditLogs(logs []domain.RankingManualTiebreakerAuditLog) []rankingManualTiebreakerAuditLogResponse {
	responses := make([]rankingManualTiebreakerAuditLogResponse, 0, len(logs))
	for _, log := range logs {
		responses = append(responses, rankingManualTiebreakerAuditLogResponse{
			ID:        log.ID,
			PoolID:    log.PoolID,
			ActorID:   log.ActorID,
			Reason:    log.Reason,
			Previous:  mapRankingManualTiebreakers(log.Previous),
			Current:   mapRankingManualTiebreakers(log.Current),
			CreatedAt: log.CreatedAt,
		})
	}
	return responses
}

func mapScoringRules(rules []domain.ScoringRule) []scoringRuleResponse {
	responses := make([]scoringRuleResponse, 0, len(rules))
	for _, rule := range rules {
		responses = append(responses, mapScoringRule(rule))
	}

	return responses
}

func mapScoringRule(rule domain.ScoringRule) scoringRuleResponse {
	return scoringRuleResponse{
		Code:    rule.Code,
		Points:  rule.Points,
		Enabled: rule.Enabled,
	}
}

func mapPaymentCollection(collection domain.PaymentCollection) paymentCollectionResponse {
	payments := make([]paymentResponse, 0, len(collection.Payments))
	for _, payment := range collection.Payments {
		payments = append(payments, mapPayment(payment))
	}

	return paymentCollectionResponse{
		PoolID:              collection.PoolID,
		Currency:            collection.Currency,
		ConfirmedTotalCents: collection.ConfirmedTotalCents,
		Payments:            payments,
	}
}

func mapPayment(payment domain.Payment) paymentResponse {
	return paymentResponse{
		ID:            payment.ID,
		PoolID:        payment.PoolID,
		UserID:        payment.UserID,
		AmountCents:   payment.AmountCents,
		Currency:      payment.Currency,
		PaymentMethod: string(payment.Method),
		Status:        string(payment.Status),
		Reference:     payment.Reference,
		ConfirmedBy:   payment.ConfirmedBy,
		ConfirmedAt:   payment.ConfirmedAt,
		CreatedAt:     payment.CreatedAt,
		UpdatedAt:     payment.UpdatedAt,
	}
}

func mapPrizeRules(rules []domain.PrizeRule) []prizeRuleResponse {
	responses := make([]prizeRuleResponse, 0, len(rules))
	for _, rule := range rules {
		responses = append(responses, mapPrizeRule(rule))
	}

	return responses
}

func mapPrizeRule(rule domain.PrizeRule) prizeRuleResponse {
	return prizeRuleResponse{
		ID:               rule.ID,
		PoolID:           rule.PoolID,
		Type:             rule.Type,
		Position:         rule.Position,
		Percentage:       rule.Percentage,
		FixedAmountCents: rule.FixedAmountCents,
		Currency:         rule.Currency,
		Description:      rule.Description,
		CreatedAt:        rule.CreatedAt,
	}
}

func mapPrizePreview(preview domain.PrizePreview) prizePreviewResponse {
	payouts := make([]prizePayoutResponse, 0, len(preview.Payouts))
	for _, payout := range preview.Payouts {
		payouts = append(payouts, prizePayoutResponse{
			Position:             payout.Position,
			Percentage:           payout.Percentage,
			EstimatedAmountCents: payout.EstimatedAmountCents,
			Description:          payout.Description,
		})
	}

	return prizePreviewResponse{
		PoolID:              preview.PoolID,
		Currency:            preview.Currency,
		ConfirmedTotalCents: preview.ConfirmedTotalCents,
		PrizePoolPercentage: preview.PrizePoolPercentage,
		PrizePoolTotalCents: preview.PrizePoolTotalCents,
		AdminFeeCents:       preview.AdminFeeCents,
		RankingTiePolicy:    preview.RankingTiePolicy,
		Rules:               mapPrizeRules(preview.Rules),
		Payouts:             payouts,
	}
}
