package httpadapter

import (
	"errors"
	"net/http"

	"pollavar-back/internal/core/domain"
	"pollavar-back/internal/core/ports"
)

type savePredictionRequest struct {
	HomeScore *int `json:"home_score"`
	AwayScore *int `json:"away_score"`
}

func (a *API) savePrediction(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	var payload savePredictionRequest
	if err := decodeJSON(req, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}
	if payload.HomeScore == nil || payload.AwayScore == nil {
		writeError(w, http.StatusBadRequest, "invalid_input")
		return
	}

	prediction, err := a.predictions.SaveMatchPrediction(req.Context(), ports.SaveMatchPredictionInput{
		PoolID:    req.PathValue("id"),
		UserID:    user.ID,
		MatchID:   req.PathValue("match_id"),
		HomeScore: *payload.HomeScore,
		AwayScore: *payload.AwayScore,
	})
	if err != nil {
		writePredictionError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapPrediction(prediction),
	})
}

func (a *API) listPredictions(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	predictions, err := a.predictions.ListUserPredictions(req.Context(), req.PathValue("id"), user.ID)
	if err != nil {
		writePredictionError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapPredictions(predictions),
	})
}

func (a *API) getPredictionSummary(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	summary, err := a.predictions.GetPredictionSummary(req.Context(), req.PathValue("id"), user.ID)
	if err != nil {
		writePredictionError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapPredictionSummary(summary),
	})
}

func writePredictionError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "invalid_input")
	case errors.Is(err, domain.ErrUnauthorized):
		writeError(w, http.StatusUnauthorized, "unauthorized")
	case errors.Is(err, domain.ErrPoolNotFound):
		writeError(w, http.StatusNotFound, "pool_not_found")
	case errors.Is(err, domain.ErrMatchNotFound):
		writeError(w, http.StatusNotFound, "match_not_found")
	case errors.Is(err, domain.ErrPredictionClosed):
		writeError(w, http.StatusConflict, "prediction_closed")
	default:
		writeError(w, http.StatusInternalServerError, "internal_error")
	}
}
