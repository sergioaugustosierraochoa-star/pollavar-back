package httpadapter

import (
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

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

type officialStandingRequest struct {
	TeamID   string `json:"team_id"`
	Position int    `json:"position"`
}

type replaceOfficialStandingsRequest struct {
	StageID   string                    `json:"stage_id"`
	GroupID   string                    `json:"group_id"`
	Reason    string                    `json:"reason"`
	Standings []officialStandingRequest `json:"standings"`
}

type saveMatchUnderdogBonusRequest struct {
	Enabled         bool     `json:"enabled"`
	Outcome         string   `json:"outcome"`
	HomeProbability *float64 `json:"home_probability"`
	DrawProbability *float64 `json:"draw_probability"`
	AwayProbability *float64 `json:"away_probability"`
}

type predictionSettingsOverrideRequest struct {
	ScopeType              string  `json:"scope_type"`
	StageID                string  `json:"stage_id"`
	MatchID                string  `json:"match_id"`
	PredictionMode         *string `json:"prediction_mode"`
	MatchResultScoringMode *string `json:"match_result_scoring_mode"`
	UnderdogBonusEnabled   *bool   `json:"underdog_bonus_enabled"`
	UnderdogBonusPoints    *int    `json:"underdog_bonus_points"`
}

type updatePredictionSettingsOverridesRequest struct {
	Overrides []predictionSettingsOverrideRequest `json:"overrides"`
}

type globalPredictionDefinitionRequest struct {
	Code                  string     `json:"code"`
	Label                 string     `json:"label"`
	ValueType             string     `json:"value_type"`
	Enabled               bool       `json:"enabled"`
	PointsEnabled         bool       `json:"points_enabled"`
	PrizeEnabled          bool       `json:"prize_enabled"`
	PrizeType             string     `json:"prize_type"`
	PrizeFixedAmountCents int64      `json:"prize_fixed_amount_cents"`
	PrizePercentage       float64    `json:"prize_percentage"`
	PrizeSharePolicy      string     `json:"prize_share_policy"`
	Points                int        `json:"points"`
	SortOrder             int        `json:"sort_order"`
	ClosesAt              *time.Time `json:"closes_at"`
}

type globalPredictionTemplateRequest struct {
	Label          string `json:"label"`
	ValueType      string `json:"value_type"`
	Sport          string `json:"sport"`
	Category       string `json:"category"`
	ResolutionMode string `json:"resolution_mode"`
	Enabled        *bool  `json:"enabled"`
	PointsEnabled  *bool  `json:"points_enabled"`
	PrizeEnabled   *bool  `json:"prize_enabled"`
	Points         *int   `json:"points"`
	SortOrder      *int   `json:"sort_order"`
	DefaultEnabled *bool  `json:"default_enabled"`
}

type updateGlobalPredictionDefinitionsRequest struct {
	Definitions []globalPredictionDefinitionRequest `json:"definitions"`
}

type saveGlobalPredictionRequest struct {
	ValueText   string `json:"value_text"`
	ValueNumber *int   `json:"value_number"`
	RangeMin    *int   `json:"range_min"`
	RangeMax    *int   `json:"range_max"`
}

type updateGlobalPredictionAliasesRequest struct {
	AliasValues []string `json:"alias_values"`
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

func (a *API) listOfficialStandings(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	standings, err := a.predictions.ListOfficialStandings(req.Context(), req.PathValue("id"), user.ID, req.URL.Query().Get("stage_id"), req.URL.Query().Get("group_id"))
	if err != nil {
		writePredictionError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapOfficialStandings(standings),
	})
}

func (a *API) replaceOfficialStandings(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	var payload replaceOfficialStandingsRequest
	if err := decodeJSON(req, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}
	standings := make([]ports.OfficialStandingInput, 0, len(payload.Standings))
	for _, standing := range payload.Standings {
		standings = append(standings, ports.OfficialStandingInput{
			TeamID:   standing.TeamID,
			Position: standing.Position,
		})
	}
	saved, err := a.predictions.ReplaceOfficialStandings(req.Context(), ports.ReplaceOfficialStandingsInput{
		PoolID:    req.PathValue("id"),
		UserID:    user.ID,
		StageID:   payload.StageID,
		GroupID:   payload.GroupID,
		Reason:    payload.Reason,
		Standings: standings,
	})
	if err != nil {
		log.Printf(
			"replace official standings failed pool_id=%s user_id=%s stage_id=%s group_id=%s standings=%d error=%v",
			req.PathValue("id"),
			user.ID,
			payload.StageID,
			payload.GroupID,
			len(payload.Standings),
			err,
		)
		writePredictionError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapOfficialStandings(saved),
	})
}

func (a *API) listOfficialStandingAuditLogs(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	logs, err := a.predictions.ListOfficialStandingAuditLogs(req.Context(), req.PathValue("id"), user.ID, req.URL.Query().Get("stage_id"), req.URL.Query().Get("group_id"))
	if err != nil {
		writePredictionError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapOfficialStandingAuditLogs(logs),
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

func (a *API) listPredictionSettingsOverrides(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	overrides, err := a.predictions.ListPredictionSettingsOverrides(req.Context(), req.PathValue("id"), user.ID)
	if err != nil {
		writePredictionError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapPredictionSettingsOverrides(overrides),
	})
}

func (a *API) updatePredictionSettingsOverrides(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	var payload updatePredictionSettingsOverridesRequest
	if err := decodeJSON(req, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}

	overrides, err := a.predictions.UpdatePredictionSettingsOverrides(req.Context(), ports.UpdatePredictionSettingsOverridesInput{
		PoolID:    req.PathValue("id"),
		UserID:    user.ID,
		Overrides: mapPredictionSettingsOverrideInputs(payload.Overrides),
	})
	if err != nil {
		writePredictionError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapPredictionSettingsOverrides(overrides),
	})
}

func (a *API) listEffectiveMatchPredictionSettings(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	settings, err := a.predictions.ListEffectiveMatchPredictionSettings(req.Context(), req.PathValue("id"), user.ID)
	if err != nil {
		writePredictionError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapEffectiveMatchPredictionSettingsList(settings),
	})
}

func (a *API) listGlobalPredictionDefinitions(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	definitions, err := a.predictions.ListGlobalPredictionDefinitions(req.Context(), req.PathValue("id"), user.ID)
	if err != nil {
		writePredictionError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapGlobalPredictionDefinitions(definitions),
	})
}

func (a *API) listGlobalPredictionTemplates(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	templates, err := a.predictions.ListGlobalPredictionTemplates(req.Context(), req.PathValue("id"), user.ID)
	if err != nil {
		writePredictionError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapGlobalPredictionTemplates(templates),
	})
}

func (a *API) saveGlobalPredictionTemplate(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	var payload globalPredictionTemplateRequest
	if err := decodeJSON(req, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}
	if payload.Enabled == nil ||
		payload.PointsEnabled == nil ||
		payload.PrizeEnabled == nil ||
		payload.Points == nil ||
		payload.SortOrder == nil ||
		payload.DefaultEnabled == nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}

	template, err := a.predictions.SaveGlobalPredictionTemplate(req.Context(), ports.GlobalPredictionTemplateInput{
		PoolID:         req.PathValue("id"),
		UserID:         user.ID,
		Code:           req.PathValue("template_code"),
		Label:          payload.Label,
		ValueType:      payload.ValueType,
		Sport:          payload.Sport,
		Category:       payload.Category,
		ResolutionMode: payload.ResolutionMode,
		Enabled:        *payload.Enabled,
		PointsEnabled:  *payload.PointsEnabled,
		PrizeEnabled:   *payload.PrizeEnabled,
		Points:         *payload.Points,
		SortOrder:      *payload.SortOrder,
		DefaultEnabled: *payload.DefaultEnabled,
	})
	if err != nil {
		writePredictionError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapGlobalPredictionTemplate(template),
	})
}

func (a *API) updateGlobalPredictionDefinitions(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	var payload updateGlobalPredictionDefinitionsRequest
	if err := decodeJSON(req, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}

	definitions, err := a.predictions.UpdateGlobalPredictionDefinitions(req.Context(), ports.UpdateGlobalPredictionDefinitionsInput{
		PoolID:      req.PathValue("id"),
		UserID:      user.ID,
		Definitions: mapGlobalPredictionDefinitionInputs(payload.Definitions),
	})
	if err != nil {
		writePredictionError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapGlobalPredictionDefinitions(definitions),
	})
}

func (a *API) listGlobalPredictions(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	predictions, err := a.predictions.ListUserGlobalPredictions(req.Context(), req.PathValue("id"), user.ID)
	if err != nil {
		writePredictionError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapGlobalPredictions(predictions),
	})
}

func (a *API) saveGlobalPrediction(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	var payload saveGlobalPredictionRequest
	if err := decodeJSON(req, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}

	prediction, err := a.predictions.SaveGlobalPrediction(req.Context(), ports.SaveGlobalPredictionInput{
		PoolID:         req.PathValue("id"),
		UserID:         user.ID,
		DefinitionCode: req.PathValue("definition_code"),
		ValueText:      payload.ValueText,
		ValueNumber:    payload.ValueNumber,
		RangeMin:       payload.RangeMin,
		RangeMax:       payload.RangeMax,
	})
	if err != nil {
		writePredictionError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapGlobalPrediction(prediction),
	})
}

func (a *API) listGlobalPredictionResults(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	results, err := a.predictions.ListGlobalPredictionResults(req.Context(), req.PathValue("id"), user.ID)
	if err != nil {
		writePredictionError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapGlobalPredictionResults(results),
	})
}

func (a *API) saveGlobalPredictionResult(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	var payload saveGlobalPredictionRequest
	if err := decodeJSON(req, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}

	result, err := a.predictions.SaveGlobalPredictionResult(req.Context(), ports.SaveGlobalPredictionResultInput{
		PoolID:         req.PathValue("id"),
		UserID:         user.ID,
		DefinitionCode: req.PathValue("definition_code"),
		ValueText:      payload.ValueText,
		ValueNumber:    payload.ValueNumber,
		RangeMin:       payload.RangeMin,
		RangeMax:       payload.RangeMax,
	})
	if err != nil {
		writePredictionError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapGlobalPredictionResult(result),
	})
}

func (a *API) getGlobalPredictionAnswerSummary(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	summary, err := a.predictions.GetGlobalPredictionAnswerSummary(req.Context(), req.PathValue("id"), user.ID, req.PathValue("definition_code"))
	if err != nil {
		writePredictionError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapGlobalPredictionAnswerSummary(summary),
	})
}

func (a *API) updateGlobalPredictionAliases(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	var payload updateGlobalPredictionAliasesRequest
	if err := decodeJSON(req, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}

	summary, err := a.predictions.UpdateGlobalPredictionAliases(req.Context(), ports.UpdateGlobalPredictionAliasesInput{
		PoolID:         req.PathValue("id"),
		UserID:         user.ID,
		DefinitionCode: req.PathValue("definition_code"),
		AliasValues:    payload.AliasValues,
	})
	if err != nil {
		writePredictionError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapGlobalPredictionAnswerSummary(summary),
	})
}

func (a *API) getGlobalPredictionPrizePreview(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	preview, err := a.predictions.GetGlobalPredictionPrizePreview(req.Context(), req.PathValue("id"), user.ID)
	if err != nil {
		writePredictionError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapGlobalPredictionPrizePreview(preview),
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

func mapPredictionSettingsOverrideInputs(payload []predictionSettingsOverrideRequest) []ports.PredictionSettingsOverrideInput {
	inputs := make([]ports.PredictionSettingsOverrideInput, 0, len(payload))
	for _, override := range payload {
		inputs = append(inputs, ports.PredictionSettingsOverrideInput{
			ScopeType:              override.ScopeType,
			StageID:                override.StageID,
			MatchID:                override.MatchID,
			PredictionMode:         cloneStringPointer(override.PredictionMode),
			MatchResultScoringMode: cloneStringPointer(override.MatchResultScoringMode),
			UnderdogBonusEnabled:   cloneBoolPointerHTTP(override.UnderdogBonusEnabled),
			UnderdogBonusPoints:    cloneIntPointer(override.UnderdogBonusPoints),
		})
	}

	return inputs
}

func cloneStringPointer(value *string) *string {
	if value == nil {
		return nil
	}
	clone := *value
	return &clone
}

func cloneBoolPointerHTTP(value *bool) *bool {
	if value == nil {
		return nil
	}
	clone := *value
	return &clone
}

func cloneIntPointer(value *int) *int {
	if value == nil {
		return nil
	}
	clone := *value
	return &clone
}

func mapGlobalPredictionDefinitionInputs(definitions []globalPredictionDefinitionRequest) []ports.GlobalPredictionDefinitionInput {
	inputs := make([]ports.GlobalPredictionDefinitionInput, 0, len(definitions))
	for _, definition := range definitions {
		inputs = append(inputs, ports.GlobalPredictionDefinitionInput{
			Code:                  definition.Code,
			Label:                 definition.Label,
			ValueType:             definition.ValueType,
			Enabled:               definition.Enabled,
			PointsEnabled:         definition.PointsEnabled,
			PrizeEnabled:          definition.PrizeEnabled,
			PrizeType:             definition.PrizeType,
			PrizeFixedAmountCents: definition.PrizeFixedAmountCents,
			PrizePercentage:       definition.PrizePercentage,
			PrizeSharePolicy:      definition.PrizeSharePolicy,
			Points:                definition.Points,
			SortOrder:             definition.SortOrder,
			ClosesAt:              definition.ClosesAt,
		})
	}

	return inputs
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

func (a *API) listClosedPredictions(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	predictions, err := a.predictions.ListUserClosedPredictions(req.Context(), req.PathValue("id"), user.ID, req.PathValue("user_id"))
	if err != nil {
		writePredictionError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapClosedPredictions(predictions),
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
	case errors.Is(err, domain.ErrPredictionSettingsLocked):
		writeError(w, http.StatusConflict, "prediction_settings_locked")
	case errors.Is(err, domain.ErrPredictionClosed):
		writeError(w, http.StatusConflict, "prediction_closed")
	case errors.Is(err, domain.ErrPredictionStillOpen):
		writeError(w, http.StatusConflict, "prediction_open")
	default:
		writeError(w, http.StatusInternalServerError, "internal_error")
	}
}
