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
	Participants                []poolParticipantResponse `json:"participants"`
}

type poolParticipantResponse struct {
	ID            string    `json:"id"`
	PoolID        string    `json:"pool_id"`
	UserID        string    `json:"user_id"`
	Role          string    `json:"role"`
	PaymentStatus string    `json:"payment_status"`
	PrizeEligible bool      `json:"prize_eligible"`
	JoinedAt      time.Time `json:"joined_at"`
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
		Participants:                participants,
	}
}

func mapPoolParticipant(participant domain.PoolParticipant) poolParticipantResponse {
	return poolParticipantResponse{
		ID:            participant.ID,
		PoolID:        participant.PoolID,
		UserID:        participant.UserID,
		Role:          string(participant.Role),
		PaymentStatus: string(participant.PaymentStatus),
		PrizeEligible: participant.PrizeEligible,
		JoinedAt:      participant.JoinedAt,
	}
}
