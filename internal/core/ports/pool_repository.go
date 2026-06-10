package ports

import (
	"context"
	"time"

	"pollavar-back/internal/core/domain"
)

type PoolRepository interface {
	Create(ctx context.Context, pool domain.Pool, owner domain.PoolParticipant) (domain.Pool, error)
	ListByUser(ctx context.Context, userID string) ([]domain.Pool, error)
	GetByIDForUser(ctx context.Context, id string, userID string) (domain.Pool, error)
	CreateJoinRequestByInviteCode(ctx context.Context, inviteCode string, userID string, requestedAt time.Time) (domain.PoolJoinRequest, error)
	ListJoinRequests(ctx context.Context, poolID string) ([]domain.PoolJoinRequest, error)
	ApproveJoinRequest(ctx context.Context, poolID string, requestID string, actorID string, reviewedAt time.Time) (domain.PoolJoinRequest, error)
	RejectJoinRequest(ctx context.Context, poolID string, requestID string, actorID string, reviewedAt time.Time) (domain.PoolJoinRequest, error)
	ListScoringRules(ctx context.Context, poolID string) ([]domain.ScoringRule, error)
	ReplaceScoringRules(ctx context.Context, poolID string, rules []domain.ScoringRule) ([]domain.ScoringRule, error)
	UpdatePredictionSettings(ctx context.Context, poolID string, predictionMode domain.PredictionMode, matchResultScoringMode domain.MatchResultScoringMode, updatedAt time.Time) error
	UpdateRankingTiePolicy(ctx context.Context, poolID string, policy string, updatedAt time.Time) error
	UpdatePrizePoolPercentage(ctx context.Context, poolID string, percentage float64, updatedAt time.Time) error
	ListRankingTiebreakers(ctx context.Context, poolID string) ([]domain.RankingTiebreaker, error)
	ReplaceRankingTiebreakers(ctx context.Context, poolID string, tiebreakers []domain.RankingTiebreaker) ([]domain.RankingTiebreaker, error)
	ListRankingManualTiebreakers(ctx context.Context, poolID string) ([]domain.RankingManualTiebreaker, error)
	ReplaceRankingManualTiebreakers(ctx context.Context, poolID string, decisions []domain.RankingManualTiebreaker, audit domain.RankingManualTiebreakerAuditLog) ([]domain.RankingManualTiebreaker, error)
	ListRankingManualTiebreakerAuditLogs(ctx context.Context, poolID string) ([]domain.RankingManualTiebreakerAuditLog, error)
	ListPredictionSettingsOverrides(ctx context.Context, poolID string) ([]domain.PredictionSettingsOverride, error)
	ReplacePredictionSettingsOverrides(ctx context.Context, poolID string, overrides []domain.PredictionSettingsOverride) ([]domain.PredictionSettingsOverride, error)
	UpdateTheme(ctx context.Context, poolID string, theme domain.PoolTheme) error
	ListPrizeRules(ctx context.Context, poolID string) ([]domain.PrizeRule, error)
	ReplacePrizeRules(ctx context.Context, poolID string, rules []domain.PrizeRule) ([]domain.PrizeRule, error)
	ReplacePrizeConfiguration(ctx context.Context, poolID string, percentage float64, rules []domain.PrizeRule, updatedAt time.Time) ([]domain.PrizeRule, error)
	ListPayments(ctx context.Context, poolID string) ([]domain.Payment, error)
	UpsertPayment(ctx context.Context, payment domain.Payment) (domain.Payment, error)
}
