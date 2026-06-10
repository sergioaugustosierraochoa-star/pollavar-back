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

type JoinPoolResult struct {
	Status  string
	Request domain.PoolJoinRequest
}

type ReviewPoolJoinRequestInput struct {
	PoolID    string
	RequestID string
	ActorID   string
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

type UpdatePredictionSettingsInput struct {
	PoolID                 string
	UserID                 string
	PredictionMode         string
	MatchResultScoringMode string
}

type UpdateRankingTiePolicyInput struct {
	PoolID string
	UserID string
	Policy string
}

type RankingTiebreakerInput struct {
	Code    string
	Enabled bool
}

type UpdateRankingTiebreakersInput struct {
	PoolID      string
	UserID      string
	Tiebreakers []RankingTiebreakerInput
}

type RankingManualTiebreakerInput struct {
	UserID string
}

type UpdateRankingManualTiebreakersInput struct {
	PoolID    string
	UserID    string
	Reason    string
	Decisions []RankingManualTiebreakerInput
}

type UpdatePoolThemeInput struct {
	PoolID string
	UserID string
	Theme  PoolThemeInput
}

type PrizeRuleInput struct {
	Position    int
	Percentage  float64
	Description string
}

type UpdatePrizeRulesInput struct {
	PoolID              string
	UserID              string
	PrizePoolPercentage *float64
	Rules               []PrizeRuleInput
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
	JoinPool(ctx context.Context, input JoinPoolInput) (JoinPoolResult, error)
	ListPoolJoinRequests(ctx context.Context, poolID string, userID string) ([]domain.PoolJoinRequest, error)
	ApprovePoolJoinRequest(ctx context.Context, input ReviewPoolJoinRequestInput) (domain.PoolJoinRequest, error)
	RejectPoolJoinRequest(ctx context.Context, input ReviewPoolJoinRequestInput) (domain.PoolJoinRequest, error)
	ListPoolScoringRules(ctx context.Context, poolID string, userID string) ([]domain.ScoringRule, error)
	UpdatePoolScoringRules(ctx context.Context, input UpdateScoringRulesInput) ([]domain.ScoringRule, error)
	UpdatePoolPredictionSettings(ctx context.Context, input UpdatePredictionSettingsInput) (domain.Pool, error)
	UpdatePoolRankingTiePolicy(ctx context.Context, input UpdateRankingTiePolicyInput) (domain.Pool, error)
	ListPoolRankingTiebreakers(ctx context.Context, poolID string, userID string) ([]domain.RankingTiebreaker, error)
	UpdatePoolRankingTiebreakers(ctx context.Context, input UpdateRankingTiebreakersInput) ([]domain.RankingTiebreaker, error)
	ListPoolRankingManualTiebreakers(ctx context.Context, poolID string, userID string) ([]domain.RankingManualTiebreaker, error)
	UpdatePoolRankingManualTiebreakers(ctx context.Context, input UpdateRankingManualTiebreakersInput) ([]domain.RankingManualTiebreaker, error)
	ListPoolRankingManualTiebreakerAuditLogs(ctx context.Context, poolID string, userID string) ([]domain.RankingManualTiebreakerAuditLog, error)
	UpdatePoolTheme(ctx context.Context, input UpdatePoolThemeInput) (domain.Pool, error)
	ListPoolPrizeRules(ctx context.Context, poolID string, userID string) ([]domain.PrizeRule, error)
	UpdatePoolPrizeRules(ctx context.Context, input UpdatePrizeRulesInput) ([]domain.PrizeRule, error)
	GetPoolPrizePreview(ctx context.Context, poolID string, userID string) (domain.PrizePreview, error)
	ListPoolPayments(ctx context.Context, poolID string, userID string) (domain.PaymentCollection, error)
	UpsertPoolPayment(ctx context.Context, input UpsertPoolPaymentInput) (domain.Payment, error)
}
