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

type saveMatchResultRequest struct {
	HomeScore    *int   `json:"home_score"`
	AwayScore    *int   `json:"away_score"`
	ResultStatus string `json:"result_status"`
}

type saveStandingPredictionRequest struct {
	TeamIDs []string `json:"team_ids"`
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

func (a *API) saveMatchResult(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	var payload saveMatchResultRequest
	if err := decodeJSON(req, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}
	if payload.HomeScore == nil || payload.AwayScore == nil {
		writeError(w, http.StatusBadRequest, "invalid_input")
		return
	}

	result, err := a.predictions.SaveMatchResult(req.Context(), ports.SaveMatchResultInput{
		PoolID:       req.PathValue("id"),
		UserID:       user.ID,
		MatchID:      req.PathValue("match_id"),
		HomeScore:    *payload.HomeScore,
		AwayScore:    *payload.AwayScore,
		ResultStatus: payload.ResultStatus,
	})
	if err != nil {
		writePredictionError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapMatchResult(result),
	})
}

func (a *API) saveStandingPrediction(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	var payload saveStandingPredictionRequest
	if err := decodeJSON(req, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}

	prediction, err := a.predictions.SaveStandingPrediction(req.Context(), ports.SaveStandingPredictionInput{
		PoolID:  req.PathValue("id"),
		UserID:  user.ID,
		GroupID: req.PathValue("group_id"),
		TeamIDs: payload.TeamIDs,
	})
	if err != nil {
		writePredictionError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapStandingPrediction(prediction),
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

func (a *API) listStandingPredictions(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	predictions, err := a.predictions.ListUserStandingPredictions(req.Context(), req.PathValue("id"), user.ID)
	if err != nil {
		writePredictionError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapStandingPredictions(predictions),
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

func (a *API) listPredictionStatuses(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	statuses, err := a.predictions.ListUserPredictionStatuses(req.Context(), req.PathValue("id"), user.ID)
	if err != nil {
		writePredictionError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapPredictionMatchStatuses(statuses),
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
	case errors.Is(err, domain.ErrPredictionStillOpen):
		writeError(w, http.StatusConflict, "prediction_open")
	default:
		writeError(w, http.StatusInternalServerError, "internal_error")
	}
}
