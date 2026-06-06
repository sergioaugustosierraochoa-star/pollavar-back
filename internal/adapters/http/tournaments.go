package httpadapter

import (
	"errors"
	"net/http"

	"pollavar-back/internal/core/domain"
	"pollavar-back/internal/core/ports"
)

type generateKnockoutBracketRequest struct {
	StageID           string               `json:"stage_id"`
	StageName         string               `json:"stage_name"`
	StageType         string               `json:"stage_type"`
	MatchIDPrefix     string               `json:"match_id_prefix"`
	MatchNumberStart  int                  `json:"match_number_start"`
	Slots             []matchSlotRequest   `json:"slots"`
	FromStageID       string               `json:"from_stage_id"`
	FromStageName     string               `json:"from_stage_name"`
	RuleIDPrefix      string               `json:"rule_id_prefix"`
	RulePriorityStart int                  `json:"rule_priority_start"`
	SourceMatches     []sourceMatchRequest `json:"source_matches"`
}

type updateTournamentTiebreakersRequest struct {
	Tiebreakers []string `json:"tiebreakers"`
}

type updateMatchSlotOverrideRequest struct {
	HomeTeamID string `json:"home_team_id"`
	AwayTeamID string `json:"away_team_id"`
	Reason     string `json:"reason"`
}

type matchSlotRequest struct {
	Type     string `json:"type"`
	SourceID string `json:"source_id"`
	Rank     int    `json:"rank"`
	Label    string `json:"label"`
}

type sourceMatchRequest struct {
	ID             string           `json:"id"`
	MatchNumber    int              `json:"match_number"`
	HomeSlotConfig matchSlotRequest `json:"home_slot_config"`
	AwaySlotConfig matchSlotRequest `json:"away_slot_config"`
}

type generatedBracketResponse struct {
	Matches          []matchResponse           `json:"matches"`
	AdvancementRules []advancementRuleResponse `json:"advancement_rules"`
}

func (a *API) generateKnockoutBracket(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}
	if !canManageTournaments(user) {
		writeError(w, http.StatusForbidden, "forbidden")
		return
	}

	var payload generateKnockoutBracketRequest
	if err := decodeJSON(req, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}

	bracket, err := a.tournaments.GenerateKnockoutBracket(req.Context(), ports.GenerateKnockoutBracketInput{
		TournamentID:      req.PathValue("id"),
		StageID:           payload.StageID,
		StageName:         payload.StageName,
		StageType:         payload.StageType,
		MatchIDPrefix:     payload.MatchIDPrefix,
		MatchNumberStart:  payload.MatchNumberStart,
		Slots:             mapMatchSlotRequests(payload.Slots),
		FromStageID:       payload.FromStageID,
		FromStageName:     payload.FromStageName,
		RuleIDPrefix:      payload.RuleIDPrefix,
		RulePriorityStart: payload.RulePriorityStart,
		SourceMatches:     mapSourceMatchRequests(payload.SourceMatches),
	})
	if err != nil {
		writeTournamentError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"data": mapGeneratedBracket(bracket),
	})
}

func (a *API) updateTournamentTiebreakers(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}
	if !canManageTournaments(user) {
		writeError(w, http.StatusForbidden, "forbidden")
		return
	}

	var payload updateTournamentTiebreakersRequest
	if err := decodeJSON(req, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}

	tournament, err := a.tournaments.UpdateTournamentTiebreakers(req.Context(), ports.UpdateTournamentTiebreakersInput{
		TournamentID: req.PathValue("id"),
		Tiebreakers:  mapTiebreakerRequests(payload.Tiebreakers),
	})
	if err != nil {
		writeTournamentError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapTournament(tournament),
	})
}

func (a *API) updateMatchSlotOverride(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}
	if !canManageTournaments(user) {
		writeError(w, http.StatusForbidden, "forbidden")
		return
	}

	var payload updateMatchSlotOverrideRequest
	if err := decodeJSON(req, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}

	tournament, err := a.tournaments.UpdateMatchSlotOverride(req.Context(), ports.UpdateMatchSlotOverrideInput{
		TournamentID: req.PathValue("id"),
		MatchID:      req.PathValue("match_id"),
		HomeTeamID:   payload.HomeTeamID,
		AwayTeamID:   payload.AwayTeamID,
		ActorUserID:  user.ID,
		Reason:       payload.Reason,
	})
	if err != nil {
		writeTournamentError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapTournament(tournament),
	})
}

func canManageTournaments(user domain.User) bool {
	return user.Role == domain.UserRolePoolAdmin || user.Role == domain.UserRoleSuperAdmin
}

func mapMatchSlotRequests(slots []matchSlotRequest) []domain.MatchSlot {
	mapped := make([]domain.MatchSlot, 0, len(slots))
	for _, slot := range slots {
		mapped = append(mapped, mapMatchSlotRequest(slot))
	}

	return mapped
}

func mapTiebreakerRequests(values []string) []domain.AdvancementTiebreaker {
	tiebreakers := make([]domain.AdvancementTiebreaker, 0, len(values))
	for _, value := range values {
		tiebreakers = append(tiebreakers, domain.AdvancementTiebreaker(value))
	}
	return tiebreakers
}

func mapSourceMatchRequests(matches []sourceMatchRequest) []domain.Match {
	mapped := make([]domain.Match, 0, len(matches))
	for _, match := range matches {
		mapped = append(mapped, domain.Match{
			ID:             match.ID,
			MatchNumber:    match.MatchNumber,
			HomeSlotConfig: mapMatchSlotRequest(match.HomeSlotConfig),
			AwaySlotConfig: mapMatchSlotRequest(match.AwaySlotConfig),
		})
	}

	return mapped
}

func mapMatchSlotRequest(slot matchSlotRequest) domain.MatchSlot {
	return domain.MatchSlot{
		Type:     slot.Type,
		SourceID: slot.SourceID,
		Rank:     slot.Rank,
		Label:    slot.Label,
	}
}

func mapGeneratedBracket(bracket ports.GeneratedBracket) generatedBracketResponse {
	matches := make([]matchResponse, 0, len(bracket.Matches))
	for _, match := range bracket.Matches {
		matches = append(matches, mapMatch(match))
	}
	rules := make([]advancementRuleResponse, 0, len(bracket.AdvancementRules))
	for _, rule := range bracket.AdvancementRules {
		rules = append(rules, mapAdvancementRule(rule))
	}

	return generatedBracketResponse{Matches: matches, AdvancementRules: rules}
}

func writeTournamentError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "invalid_input")
	case errors.Is(err, domain.ErrUnauthorized):
		writeError(w, http.StatusUnauthorized, "unauthorized")
	case errors.Is(err, domain.ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden")
	case errors.Is(err, domain.ErrTournamentNotFound):
		writeError(w, http.StatusNotFound, "tournament_not_found")
	default:
		writeError(w, http.StatusInternalServerError, "internal_error")
	}
}
