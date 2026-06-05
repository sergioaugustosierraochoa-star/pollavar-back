package ports

import (
	"context"

	"pollavar-back/internal/core/domain"
)

type SaveMatchPredictionInput struct {
	PoolID    string
	UserID    string
	MatchID   string
	HasScore  bool
	HomeScore int
	AwayScore int
	Outcome   string
}

type SaveMatchResultInput struct {
	PoolID       string
	UserID       string
	MatchID      string
	HomeScore    int
	AwayScore    int
	ResultStatus string
}

type SaveStandingPredictionInput struct {
	PoolID  string
	UserID  string
	GroupID string
	TeamIDs []string
}

type SaveMatchUnderdogBonusInput struct {
	PoolID          string
	UserID          string
	MatchID         string
	Enabled         bool
	Outcome         string
	HomeProbability *float64
	DrawProbability *float64
	AwayProbability *float64
}

type PredictionUseCase interface {
	SaveMatchPrediction(ctx context.Context, input SaveMatchPredictionInput) (domain.Prediction, error)
	SaveMatchResult(ctx context.Context, input SaveMatchResultInput) (domain.MatchResult, error)
	ListMatchUnderdogBonuses(ctx context.Context, poolID string, userID string) ([]domain.MatchUnderdogBonus, error)
	SaveMatchUnderdogBonus(ctx context.Context, input SaveMatchUnderdogBonusInput) (domain.MatchUnderdogBonus, error)
	GeneratePredictionSnapshot(ctx context.Context, poolID string, userID string, matchID string) (domain.PredictionSnapshot, error)
	GetPredictionSnapshot(ctx context.Context, poolID string, userID string, matchID string) (domain.PredictionSnapshot, error)
	ListMatchResultAuditLogs(ctx context.Context, poolID string, userID string, matchID string) ([]domain.MatchResultAuditLog, error)
	ListUserPredictions(ctx context.Context, poolID string, userID string) ([]domain.Prediction, error)
	GetPredictionSummary(ctx context.Context, poolID string, userID string) (domain.PredictionSummary, error)
	ListUserPredictionStatuses(ctx context.Context, poolID string, userID string) ([]domain.PredictionMatchStatus, error)
	ListPoolRanking(ctx context.Context, poolID string, userID string) ([]domain.RankingEntry, error)
	ListUserPointDetails(ctx context.Context, poolID string, userID string, targetUserID string) ([]domain.PointEventDetail, error)
	SaveStandingPrediction(ctx context.Context, input SaveStandingPredictionInput) (domain.StandingPrediction, error)
	ListUserStandingPredictions(ctx context.Context, poolID string, userID string) ([]domain.StandingPrediction, error)
}
