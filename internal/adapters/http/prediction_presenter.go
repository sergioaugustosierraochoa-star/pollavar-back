package httpadapter

import (
	"time"

	"pollavar-back/internal/core/domain"
)

type predictionResponse struct {
	ID        string    `json:"id"`
	PoolID    string    `json:"pool_id"`
	UserID    string    `json:"user_id"`
	MatchID   string    `json:"match_id"`
	HomeScore int       `json:"home_score"`
	AwayScore int       `json:"away_score"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func mapPredictions(predictions []domain.Prediction) []predictionResponse {
	responses := make([]predictionResponse, 0, len(predictions))
	for _, prediction := range predictions {
		responses = append(responses, mapPrediction(prediction))
	}

	return responses
}

func mapPrediction(prediction domain.Prediction) predictionResponse {
	return predictionResponse{
		ID:        prediction.ID,
		PoolID:    prediction.PoolID,
		UserID:    prediction.UserID,
		MatchID:   prediction.MatchID,
		HomeScore: prediction.HomeScore,
		AwayScore: prediction.AwayScore,
		CreatedAt: prediction.CreatedAt,
		UpdatedAt: prediction.UpdatedAt,
	}
}
