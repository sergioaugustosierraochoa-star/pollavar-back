package ports

import (
	"context"

	"pollavar-back/internal/core/domain"
)

type CreatePoolInput struct {
	TournamentSlug              string
	Name                        string
	Description                 string
	EntryFeeCents               int64
	Currency                    string
	CollectionResponsibleUserID string
	PredictionCloseHoursBefore  int
	Theme                       PoolThemeInput
	CreatedByUserID             string
}

type PoolThemeInput struct {
	DisplayName    string
	LogoURL        string
	BannerURL      string
	MascotURL      string
	PrimaryColor   string
	SecondaryColor string
	AccentColor    string
}

type JoinPoolInput struct {
	InviteCode string
	UserID     string
}

type ScoringRuleInput struct {
	Code    string
	Points  int
	Enabled bool
}

type UpdateScoringRulesInput struct {
	PoolID string
	UserID string
	Rules  []ScoringRuleInput
}

type UpsertPoolPaymentInput struct {
	PoolID       string
	ActorUserID  string
	TargetUserID string
	AmountCents  int64
	Currency     string
	Method       string
	Reference    string
	Status       string
}

type PoolUseCase interface {
	CreatePool(ctx context.Context, input CreatePoolInput) (domain.Pool, error)
	ListUserPools(ctx context.Context, userID string) ([]domain.Pool, error)
	GetUserPool(ctx context.Context, id string, userID string) (domain.Pool, error)
	JoinPool(ctx context.Context, input JoinPoolInput) (domain.Pool, error)
	ListPoolScoringRules(ctx context.Context, poolID string, userID string) ([]domain.ScoringRule, error)
	UpdatePoolScoringRules(ctx context.Context, input UpdateScoringRulesInput) ([]domain.ScoringRule, error)
	ListPoolPayments(ctx context.Context, poolID string, userID string) (domain.PaymentCollection, error)
	UpsertPoolPayment(ctx context.Context, input UpsertPoolPaymentInput) (domain.Payment, error)
}
