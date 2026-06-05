package httpadapter

import (
	"errors"
	"net/http"
	"strings"

	"pollavar-back/internal/core/domain"
	"pollavar-back/internal/core/ports"
)

type savePredictionRequest struct {
	HomeScore *int   `json:"home_score"`
	AwayScore *int   `json:"away_score"`
	Outcome   string `json:"outcome"`
}

type saveMatchResultRequest struct {
	HomeScore    *int   `json:"home_score"`
	AwayScore    *int   `json:"away_score"`
	ResultStatus string `json:"result_status"`
}

type saveStandingPredictionRequest struct {
	TeamIDs []string `json:"team_ids"`
}

type saveMatchUnderdogBonusRequest struct {
	Enabled         bool     `json:"enabled"`
	Outcome         string   `json:"outcome"`
	HomeProbability *float64 `json:"home_probability"`
	DrawProbability *float64 `json:"draw_probability"`
	AwayProbability *float64 `json:"away_probability"`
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
	hasHomeScore := payload.HomeScore != nil
	hasAwayScore := payload.AwayScore != nil
	outcome := strings.TrimSpace(payload.Outcome)
	if hasHomeScore != hasAwayScore || (!hasHomeScore && outcome == "") {
		writeError(w, http.StatusBadRequest, "invalid_input")
		return
	}
	homeScore := 0
	awayScore := 0
	if hasHomeScore {
		homeScore = *payload.HomeScore
		awayScore = *payload.AwayScore
	}

	prediction, err := a.predictions.SaveMatchPrediction(req.Context(), ports.SaveMatchPredictionInput{
		PoolID:    req.PathValue("id"),
		UserID:    user.ID,
		MatchID:   req.PathValue("match_id"),
		HasScore:  hasHomeScore,
		HomeScore: homeScore,
		AwayScore: awayScore,
		Outcome:   outcome,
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

func (a *API) generatePredictionSnapshot(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	snapshot, err := a.predictions.GeneratePredictionSnapshot(req.Context(), req.PathValue("id"), user.ID, req.PathValue("match_id"))
	if err != nil {
		writePredictionError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapPredictionSnapshot(snapshot),
	})
}

func (a *API) getPredictionSnapshot(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	snapshot, err := a.predictions.GetPredictionSnapshot(req.Context(), req.PathValue("id"), user.ID, req.PathValue("match_id"))
	if err != nil {
		writePredictionError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapPredictionSnapshot(snapshot),
	})
}

func (a *API) downloadPredictionSnapshotCSV(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	snapshot, err := a.predictions.GetPredictionSnapshot(req.Context(), req.PathValue("id"), user.ID, req.PathValue("match_id"))
	if err != nil {
		writePredictionError(w, err)
		return
	}

	payload, err := encodePredictionSnapshotCSV(snapshot)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error")
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", predictionSnapshotCSVDisposition(snapshot))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(payload)
}

func (a *API) listMatchResultAuditLogs(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	logs, err := a.predictions.ListMatchResultAuditLogs(req.Context(), req.PathValue("id"), user.ID, req.PathValue("match_id"))
	if err != nil {
		writePredictionError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapMatchResultAuditLogs(logs),
	})
}

func (a *API) listMatchUnderdogBonuses(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	bonuses, err := a.predictions.ListMatchUnderdogBonuses(req.Context(), req.PathValue("id"), user.ID)
	if err != nil {
		writePredictionError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapMatchUnderdogBonuses(bonuses),
	})
}

func (a *API) saveMatchUnderdogBonus(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	var payload saveMatchUnderdogBonusRequest
	if err := decodeJSON(req, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}

	bonus, err := a.predictions.SaveMatchUnderdogBonus(req.Context(), ports.SaveMatchUnderdogBonusInput{
		PoolID:          req.PathValue("id"),
		UserID:          user.ID,
		MatchID:         req.PathValue("match_id"),
		Enabled:         payload.Enabled,
		Outcome:         payload.Outcome,
		HomeProbability: payload.HomeProbability,
		DrawProbability: payload.DrawProbability,
		AwayProbability: payload.AwayProbability,
	})
	if err != nil {
		writePredictionError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapMatchUnderdogBonus(bonus),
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

func (a *API) listRanking(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	ranking, err := a.predictions.ListPoolRanking(req.Context(), req.PathValue("id"), user.ID)
	if err != nil {
		writePredictionError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapRankingEntries(ranking),
	})
}

func (a *API) listPointDetails(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	details, err := a.predictions.ListUserPointDetails(req.Context(), req.PathValue("id"), user.ID, req.PathValue("user_id"))
	if err != nil {
		writePredictionError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapPointEventDetails(details),
	})
}

func writePredictionError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "invalid_input")
	case errors.Is(err, domain.ErrUnauthorized):
		writeError(w, http.StatusUnauthorized, "unauthorized")
	case errors.Is(err, domain.ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden")
	case errors.Is(err, domain.ErrPoolNotFound):
		writeError(w, http.StatusNotFound, "pool_not_found")
	case errors.Is(err, domain.ErrMatchNotFound):
		writeError(w, http.StatusNotFound, "match_not_found")
	case errors.Is(err, domain.ErrUserNotFound):
		writeError(w, http.StatusNotFound, "user_not_found")
	case errors.Is(err, domain.ErrPredictionClosed):
		writeError(w, http.StatusConflict, "prediction_closed")
	case errors.Is(err, domain.ErrPredictionStillOpen):
		writeError(w, http.StatusConflict, "prediction_open")
	default:
		writeError(w, http.StatusInternalServerError, "internal_error")
	}
}
