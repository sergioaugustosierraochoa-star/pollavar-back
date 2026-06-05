package ports

import (
	"context"
	"time"

	"pollavar-back/internal/core/domain"
)

type PredictionRepository interface {
	PredictionActivityReader
	GetMatch(ctx context.Context, tournamentID string, matchID string) (domain.Match, error)
	ListMatches(ctx context.Context, tournamentID string) ([]domain.Match, error)
	ListMatchResults(ctx context.Context, poolID string) ([]domain.MatchResult, error)
	ListMatchResultAuditLogs(ctx context.Context, poolID string, matchID string) ([]domain.MatchResultAuditLog, error)
	ListMatchUnderdogBonuses(ctx context.Context, poolID string) ([]domain.MatchUnderdogBonus, error)
	UpsertMatchUnderdogBonus(ctx context.Context, bonus domain.MatchUnderdogBonus) (domain.MatchUnderdogBonus, error)
	EnsurePredictionSnapshot(ctx context.Context, poolID string, matchID string, closesAt time.Time, generatedAt time.Time, checksum string, entries []domain.PredictionSnapshotEntry) (domain.PredictionSnapshot, error)
	Upsert(ctx context.Context, prediction domain.Prediction) (domain.Prediction, error)
	ListByPoolUser(ctx context.Context, poolID string, userID string) ([]domain.Prediction, error)
	ListByPoolMatch(ctx context.Context, poolID string, matchID string) ([]domain.Prediction, error)
	ListPointTotalsByPoolUser(ctx context.Context, poolID string, userID string) ([]domain.PredictionPointTotal, error)
	ListPointTotalsByPool(ctx context.Context, poolID string) ([]domain.UserPointTotal, error)
	ListPointEventDetailsByPoolUser(ctx context.Context, poolID string, userID string) ([]domain.PointEventDetail, error)
	SaveMatchResultWithPointEvents(ctx context.Context, poolID string, result domain.MatchResult, recordedBy string, events []domain.PointEvent, standingGroupID string, underdogBonus *domain.MatchUnderdogBonus) (domain.MatchResult, error)
	UpsertStanding(ctx context.Context, prediction domain.StandingPrediction) (domain.StandingPrediction, error)
	ListStandingsByPoolUser(ctx context.Context, poolID string, userID string) ([]domain.StandingPrediction, error)
	ListStandingsByPoolGroup(ctx context.Context, poolID string, groupID string) ([]domain.StandingPrediction, error)
}
