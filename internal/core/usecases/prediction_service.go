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
	if !isValidPredictionCloseHours(pool.PredictionCloseHoursBefore) {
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
	if isMatchPredictionClosed(match, pool.PredictionCloseHoursBefore, now) {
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

func (s PredictionService) GetPredictionSummary(ctx context.Context, poolID string, userID string) (domain.PredictionSummary, error) {
	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedUserID := strings.TrimSpace(userID)
	if normalizedPoolID == "" || normalizedUserID == "" {
		return domain.PredictionSummary{}, domain.ErrUnauthorized
	}

	pool, err := s.pools.GetByIDForUser(ctx, normalizedPoolID, normalizedUserID)
	if err != nil {
		return domain.PredictionSummary{}, err
	}
	if !isValidPredictionCloseHours(pool.PredictionCloseHoursBefore) {
		return domain.PredictionSummary{}, domain.ErrInvalidInput
	}

	matches, err := s.predictions.ListMatches(ctx, pool.TournamentID)
	if err != nil {
		return domain.PredictionSummary{}, err
	}
	predictions, err := s.predictions.ListByPoolUser(ctx, pool.ID, normalizedUserID)
	if err != nil {
		return domain.PredictionSummary{}, err
	}

	matchIDs := make(map[string]struct{}, len(matches))
	closedMatches := 0
	now := s.now().UTC()
	for _, match := range matches {
		matchIDs[match.ID] = struct{}{}
		if isMatchPredictionClosed(match, pool.PredictionCloseHoursBefore, now) {
			closedMatches++
		}
	}

	predictedMatchIDs := make(map[string]struct{}, len(predictions))
	for _, prediction := range predictions {
		if _, exists := matchIDs[prediction.MatchID]; !exists {
			continue
		}
		predictedMatchIDs[prediction.MatchID] = struct{}{}
	}

	totalMatches := len(matches)
	predictedMatches := len(predictedMatchIDs)

	return domain.PredictionSummary{
		TotalMatches:     totalMatches,
		PredictedMatches: predictedMatches,
		MissingMatches:   totalMatches - predictedMatches,
		OpenMatches:      totalMatches - closedMatches,
		ClosedMatches:    closedMatches,
		ScoredMatches:    0,
	}, nil
}

func isValidPredictionCloseHours(hours int) bool {
	return hours >= 0 && hours <= domain.MaxPredictionCloseHoursBefore
}

func isMatchPredictionClosed(match domain.Match, closeHours int, now time.Time) bool {
	if match.StartsAt.IsZero() {
		return false
	}

	closesAt := match.StartsAt.Add(-time.Duration(closeHours) * time.Hour)
	return !now.Before(closesAt)
}
