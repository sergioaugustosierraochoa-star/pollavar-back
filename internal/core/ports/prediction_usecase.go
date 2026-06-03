package ports

import (
	"context"

	"pollavar-back/internal/core/domain"
)

type SaveMatchPredictionInput struct {
	PoolID    string
	UserID    string
	MatchID   string
	HomeScore int
	AwayScore int
}

type PredictionUseCase interface {
	SaveMatchPrediction(ctx context.Context, input SaveMatchPredictionInput) (domain.Prediction, error)
	ListUserPredictions(ctx context.Context, poolID string, userID string) ([]domain.Prediction, error)
	GetPredictionSummary(ctx context.Context, poolID string, userID string) (domain.PredictionSummary, error)
}
