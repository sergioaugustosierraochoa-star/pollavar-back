package domain

import "time"

type Pool struct {
	ID                          string
	TournamentID                string
	Name                        string
	Description                 string
	InviteCode                  string
	EntryFeeCents               int64
	Currency                    string
	CollectionResponsibleUserID string
	PredictionCloseHoursBefore  int
	CreatedBy                   string
	CreatedAt                   time.Time
	UpdatedAt                   time.Time
	Participants                []PoolParticipant
	PrizeRules                  []PrizeRule
	ScoringRules                []ScoringRule
}

type PoolParticipantRole string

const (
	PoolParticipantRoleParticipant PoolParticipantRole = "participant"
	PoolParticipantRoleAdmin       PoolParticipantRole = "pool_admin"
)

type PaymentStatus string

const (
	PaymentStatusPending   PaymentStatus = "pending"
	PaymentStatusConfirmed PaymentStatus = "confirmed"
	PaymentStatusRejected  PaymentStatus = "rejected"
)

type PoolParticipant struct {
	ID            string
	PoolID        string
	UserID        string
	Role          PoolParticipantRole
	PaymentStatus PaymentStatus
	PrizeEligible bool
	JoinedAt      time.Time
}

type ScoringRule struct {
	Code    string
	Points  int
	Enabled bool
}

type PrizeRule struct {
	Type             string
	Position         int
	Percentage       float64
	FixedAmountCents int64
	Description      string
}

type Payment struct {
	ID          string
	PoolID      string
	UserID      string
	AmountCents int64
	Currency    string
	Status      PaymentStatus
	Reference   string
	ConfirmedBy string
	ConfirmedAt *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
