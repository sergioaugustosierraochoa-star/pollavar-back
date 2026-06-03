package usecases

import (
	"context"
	"strings"
	"time"

	"pollavar-back/internal/core/domain"
	"pollavar-back/internal/core/ports"
)

type PredictionService struct {
	pools       ports.PoolRepository
	predictions ports.PredictionRepository
	now         func() time.Time
}

func NewPredictionService(pools ports.PoolRepository, predictions ports.PredictionRepository) PredictionService {
	return PredictionService{
		pools:       pools,
		predictions: predictions,
		now:         time.Now,
	}
}

func (s PredictionService) SaveMatchPrediction(ctx context.Context, input ports.SaveMatchPredictionInput) (domain.Prediction, error) {
	poolID := strings.TrimSpace(input.PoolID)
	userID := strings.TrimSpace(input.UserID)
	matchID := strings.TrimSpace(input.MatchID)
	if poolID == "" || userID == "" || matchID == "" || input.HomeScore < 0 || input.AwayScore < 0 {
		return domain.Prediction{}, domain.ErrInvalidInput
	}

	pool, err := s.pools.GetByIDForUser(ctx, poolID, userID)
	if err != nil {
		return domain.Prediction{}, err
	}
	if pool.PredictionCloseHoursBefore < 0 || pool.PredictionCloseHoursBefore > domain.MaxPredictionCloseHoursBefore {
		return domain.Prediction{}, domain.ErrInvalidInput
	}

	match, err := s.predictions.GetMatch(ctx, pool.TournamentID, matchID)
	if err != nil {
		return domain.Prediction{}, err
	}
	if match.StartsAt.IsZero() {
		return domain.Prediction{}, domain.ErrInvalidInput
	}

	now := s.now().UTC()
	closesAt := match.StartsAt.Add(-time.Duration(pool.PredictionCloseHoursBefore) * time.Hour)
	if !now.Before(closesAt) {
		return domain.Prediction{}, domain.ErrPredictionClosed
	}

	return s.predictions.Upsert(ctx, domain.Prediction{
		PoolID:    pool.ID,
		UserID:    userID,
		MatchID:   match.ID,
		HomeScore: input.HomeScore,
		AwayScore: input.AwayScore,
		CreatedAt: now,
		UpdatedAt: now,
	})
}

func (s PredictionService) ListUserPredictions(ctx context.Context, poolID string, userID string) ([]domain.Prediction, error) {
	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedUserID := strings.TrimSpace(userID)
	if normalizedPoolID == "" || normalizedUserID == "" {
		return nil, domain.ErrUnauthorized
	}

	pool, err := s.pools.GetByIDForUser(ctx, normalizedPoolID, normalizedUserID)
	if err != nil {
		return nil, err
	}

	return s.predictions.ListByPoolUser(ctx, pool.ID, normalizedUserID)
}
