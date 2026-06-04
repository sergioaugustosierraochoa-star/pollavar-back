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

type standingPredictionResponse struct {
	ID        string    `json:"id"`
	PoolID    string    `json:"pool_id"`
	UserID    string    `json:"user_id"`
	GroupID   string    `json:"group_id"`
	TeamIDs   []string  `json:"team_ids"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type predictionSummaryResponse struct {
	TotalMatches     int `json:"total_matches"`
	PredictedMatches int `json:"predicted_matches"`
	MissingMatches   int `json:"missing_matches"`
	OpenMatches      int `json:"open_matches"`
	ClosedMatches    int `json:"closed_matches"`
	ScoredMatches    int `json:"scored_matches"`
}

type matchResultResponse struct {
	PoolID       string    `json:"pool_id"`
	MatchID      string    `json:"match_id"`
	HomeScore    int       `json:"home_score"`
	AwayScore    int       `json:"away_score"`
	ResultStatus string    `json:"result_status"`
	RecordedAt   time.Time `json:"recorded_at"`
}

type predictionMatchStatusResponse struct {
	MatchID           string               `json:"match_id"`
	PredictionID      string               `json:"prediction_id"`
	Status            string               `json:"status"`
	HasPrediction     bool                 `json:"has_prediction"`
	Closed            bool                 `json:"closed"`
	HasOfficialResult bool                 `json:"has_official_result"`
	Scored            bool                 `json:"scored"`
	Points            int                  `json:"points"`
	OfficialResult    *matchResultResponse `json:"official_result,omitempty"`
}

func mapPredictions(predictions []domain.Prediction) []predictionResponse {
	responses := make([]predictionResponse, 0, len(predictions))
	for _, prediction := range predictions {
		responses = append(responses, mapPrediction(prediction))
	}

	return responses
}

func mapStandingPredictions(predictions []domain.StandingPrediction) []standingPredictionResponse {
	responses := make([]standingPredictionResponse, 0, len(predictions))
	for _, prediction := range predictions {
		responses = append(responses, mapStandingPrediction(prediction))
	}

	return responses
}

func mapPredictionMatchStatuses(statuses []domain.PredictionMatchStatus) []predictionMatchStatusResponse {
	responses := make([]predictionMatchStatusResponse, 0, len(statuses))
	for _, status := range statuses {
		responses = append(responses, mapPredictionMatchStatus(status))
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

func mapPredictionMatchStatus(status domain.PredictionMatchStatus) predictionMatchStatusResponse {
	return predictionMatchStatusResponse{
		MatchID:           status.MatchID,
		PredictionID:      status.PredictionID,
		Status:            string(status.Status),
		HasPrediction:     status.HasPrediction,
		Closed:            status.Closed,
		HasOfficialResult: status.HasOfficialResult,
		Scored:            status.Scored,
		Points:            status.Points,
		OfficialResult:    mapMatchResultPointer(status.OfficialResult),
	}
}

func mapMatchResultPointer(result *domain.MatchResult) *matchResultResponse {
	if result == nil {
		return nil
	}

	response := mapMatchResult(*result)
	return &response
}

func mapMatchResult(result domain.MatchResult) matchResultResponse {
	return matchResultResponse{
		PoolID:       result.PoolID,
		MatchID:      result.MatchID,
		HomeScore:    result.HomeScore,
		AwayScore:    result.AwayScore,
		ResultStatus: result.ResultStatus,
		RecordedAt:   result.RecordedAt,
	}
}

func mapStandingPrediction(prediction domain.StandingPrediction) standingPredictionResponse {
	return standingPredictionResponse{
		ID:        prediction.ID,
		PoolID:    prediction.PoolID,
		UserID:    prediction.UserID,
		GroupID:   prediction.GroupID,
		TeamIDs:   prediction.TeamIDs,
		CreatedAt: prediction.CreatedAt,
		UpdatedAt: prediction.UpdatedAt,
	}
}

func mapPredictionSummary(summary domain.PredictionSummary) predictionSummaryResponse {
	return predictionSummaryResponse{
		TotalMatches:     summary.TotalMatches,
		PredictedMatches: summary.PredictedMatches,
		MissingMatches:   summary.MissingMatches,
		OpenMatches:      summary.OpenMatches,
		ClosedMatches:    summary.ClosedMatches,
		ScoredMatches:    summary.ScoredMatches,
	}
}
