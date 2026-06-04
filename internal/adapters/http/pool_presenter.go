package httpadapter

import (
	"time"

	"pollavar-back/internal/core/domain"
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
	CreatedBy                   string                    `json:"created_by"`
	CreatedAt                   time.Time                 `json:"created_at"`
	UpdatedAt                   time.Time                 `json:"updated_at"`
	CurrentUserRole             string                    `json:"current_user_role"`
	Theme                       poolThemeResponse         `json:"theme"`
	Participants                []poolParticipantResponse `json:"participants"`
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

type scoringRuleResponse struct {
	Code    string `json:"code"`
	Points  int    `json:"points"`
	Enabled bool   `json:"enabled"`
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

func mapPools(pools []domain.Pool) []poolResponse {
	responses := make([]poolResponse, 0, len(pools))
	for _, pool := range pools {
		responses = append(responses, mapPool(pool))
	}

	return responses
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
		CreatedBy:                   pool.CreatedBy,
		CreatedAt:                   pool.CreatedAt,
		UpdatedAt:                   pool.UpdatedAt,
		CurrentUserRole:             string(pool.CurrentUserRole),
		Theme:                       mapPoolTheme(pool.Theme),
		Participants:                participants,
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
