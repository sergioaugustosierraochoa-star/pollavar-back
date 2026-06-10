package httpadapter

import (
	"errors"
	"log"
	"net/http"

	"pollavar-back/internal/core/domain"
	"pollavar-back/internal/core/ports"
)

type createPoolRequest struct {
	TournamentSlug              string           `json:"tournament_slug"`
	Name                        string           `json:"name"`
	Description                 string           `json:"description"`
	EntryFeeCents               int64            `json:"entry_fee_cents"`
	Currency                    string           `json:"currency"`
	CollectionResponsibleUserID string           `json:"collection_responsible_user_id"`
	PredictionCloseHoursBefore  int              `json:"prediction_close_hours_before"`
	Theme                       poolThemeRequest `json:"theme"`
}

type joinPoolRequest struct {
	InviteCode string `json:"invite_code"`
}

type scoringRuleRequest struct {
	Code    string `json:"code"`
	Points  *int   `json:"points"`
	Enabled *bool  `json:"enabled"`
}

type updateScoringRulesRequest struct {
	Rules []scoringRuleRequest `json:"rules"`
}

type updatePredictionSettingsRequest struct {
	PredictionMode         string `json:"prediction_mode"`
	MatchResultScoringMode string `json:"match_result_scoring_mode"`
}

type updateRankingTiePolicyRequest struct {
	Policy string `json:"policy"`
}

type rankingTiebreakerRequest struct {
	Code    string `json:"code"`
	Enabled bool   `json:"enabled"`
}

type updateRankingTiebreakersRequest struct {
	Tiebreakers []rankingTiebreakerRequest `json:"tiebreakers"`
}

type rankingManualTiebreakerRequest struct {
	UserID string `json:"user_id"`
}

type updateRankingManualTiebreakersRequest struct {
	Reason    string                           `json:"reason"`
	Decisions []rankingManualTiebreakerRequest `json:"decisions"`
}

type prizeRuleRequest struct {
	Position    *int     `json:"position"`
	Percentage  *float64 `json:"percentage"`
	Description string   `json:"description"`
}

type updatePrizeRulesRequest struct {
	PrizePoolPercentage *float64           `json:"prize_pool_percentage"`
	Rules               []prizeRuleRequest `json:"rules"`
}

type upsertPaymentRequest struct {
	AmountCents   *int64 `json:"amount_cents"`
	Currency      string `json:"currency"`
	PaymentMethod string `json:"payment_method"`
	Reference     string `json:"reference"`
	Status        string `json:"status"`
}

type poolThemeRequest struct {
	DisplayName    string `json:"display_name"`
	LogoURL        string `json:"logo_url"`
	BannerURL      string `json:"banner_url"`
	MascotURL      string `json:"mascot_url"`
	PrimaryColor   string `json:"primary_color"`
	SecondaryColor string `json:"secondary_color"`
	AccentColor    string `json:"accent_color"`
}

func (a *API) createPool(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	var payload createPoolRequest
	if err := decodeJSON(req, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}

	pool, err := a.pools.CreatePool(req.Context(), ports.CreatePoolInput{
		TournamentSlug:              payload.TournamentSlug,
		Name:                        payload.Name,
		Description:                 payload.Description,
		EntryFeeCents:               payload.EntryFeeCents,
		Currency:                    payload.Currency,
		CollectionResponsibleUserID: payload.CollectionResponsibleUserID,
		PredictionCloseHoursBefore:  payload.PredictionCloseHoursBefore,
		Theme: ports.PoolThemeInput{
			DisplayName:    payload.Theme.DisplayName,
			LogoURL:        payload.Theme.LogoURL,
			BannerURL:      payload.Theme.BannerURL,
			MascotURL:      payload.Theme.MascotURL,
			PrimaryColor:   payload.Theme.PrimaryColor,
			SecondaryColor: payload.Theme.SecondaryColor,
			AccentColor:    payload.Theme.AccentColor,
		},
		CreatedByUserID: user.ID,
	})
	if err != nil {
		writePoolError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"data": mapPool(pool),
	})
}

func (a *API) listPools(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	pools, err := a.pools.ListUserPools(req.Context(), user.ID)
	if err != nil {
		writePoolError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapPools(pools),
	})
}

func (a *API) getPool(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	pool, err := a.pools.GetUserPool(req.Context(), req.PathValue("id"), user.ID)
	if err != nil {
		writePoolError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapPool(pool),
	})
}

func (a *API) joinPool(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	var payload joinPoolRequest
	if err := decodeJSON(req, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}

	result, err := a.pools.JoinPool(req.Context(), ports.JoinPoolInput{
		InviteCode: payload.InviteCode,
		UserID:     user.ID,
	})
	if err != nil {
		log.Printf("join pool failed user_id=%s invite_code=%s error=%v", user.ID, payload.InviteCode, err)
		writePoolError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapJoinPoolResult(result),
	})
}

func (a *API) listPoolJoinRequests(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	requests, err := a.pools.ListPoolJoinRequests(req.Context(), req.PathValue("id"), user.ID)
	if err != nil {
		writePoolError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapPoolJoinRequests(requests),
	})
}

func (a *API) approvePoolJoinRequest(w http.ResponseWriter, req *http.Request) {
	a.reviewPoolJoinRequest(w, req, true)
}

func (a *API) rejectPoolJoinRequest(w http.ResponseWriter, req *http.Request) {
	a.reviewPoolJoinRequest(w, req, false)
}

func (a *API) reviewPoolJoinRequest(w http.ResponseWriter, req *http.Request, approve bool) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	input := ports.ReviewPoolJoinRequestInput{
		PoolID:    req.PathValue("id"),
		RequestID: req.PathValue("request_id"),
		ActorID:   user.ID,
	}
	var (
		request domain.PoolJoinRequest
		err     error
	)
	if approve {
		request, err = a.pools.ApprovePoolJoinRequest(req.Context(), input)
	} else {
		request, err = a.pools.RejectPoolJoinRequest(req.Context(), input)
	}
	if err != nil {
		writePoolError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapPoolJoinRequest(request),
	})
}

func (a *API) listPayments(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	collection, err := a.pools.ListPoolPayments(req.Context(), req.PathValue("id"), user.ID)
	if err != nil {
		writePoolError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapPaymentCollection(collection),
	})
}

func (a *API) downloadPaymentsCSV(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	collection, err := a.pools.ListPoolPayments(req.Context(), req.PathValue("id"), user.ID)
	if err != nil {
		writePoolError(w, err)
		return
	}

	payload, err := encodePaymentsCSV(collection)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error")
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", paymentsCSVDisposition(collection))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(payload)
}

func (a *API) upsertPayment(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	var payload upsertPaymentRequest
	if err := decodeJSON(req, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}
	amountCents := int64(0)
	if payload.AmountCents != nil {
		amountCents = *payload.AmountCents
	}

	payment, err := a.pools.UpsertPoolPayment(req.Context(), ports.UpsertPoolPaymentInput{
		PoolID:       req.PathValue("id"),
		ActorUserID:  user.ID,
		TargetUserID: req.PathValue("user_id"),
		AmountCents:  amountCents,
		Currency:     payload.Currency,
		Method:       payload.PaymentMethod,
		Reference:    payload.Reference,
		Status:       payload.Status,
	})
	if err != nil {
		writePoolError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapPayment(payment),
	})
}

func (a *API) listScoringRules(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	rules, err := a.pools.ListPoolScoringRules(req.Context(), req.PathValue("id"), user.ID)
	if err != nil {
		writePoolError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapScoringRules(rules),
	})
}

func (a *API) updateScoringRules(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	var payload updateScoringRulesRequest
	if err := decodeJSON(req, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}

	inputRules, ok := mapScoringRuleInputs(payload.Rules)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_input")
		return
	}

	rules, err := a.pools.UpdatePoolScoringRules(req.Context(), ports.UpdateScoringRulesInput{
		PoolID: req.PathValue("id"),
		UserID: user.ID,
		Rules:  inputRules,
	})
	if err != nil {
		writePoolError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapScoringRules(rules),
	})
}

func (a *API) updatePredictionSettings(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	var payload updatePredictionSettingsRequest
	if err := decodeJSON(req, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}

	pool, err := a.pools.UpdatePoolPredictionSettings(req.Context(), ports.UpdatePredictionSettingsInput{
		PoolID:                 req.PathValue("id"),
		UserID:                 user.ID,
		PredictionMode:         payload.PredictionMode,
		MatchResultScoringMode: payload.MatchResultScoringMode,
	})
	if err != nil {
		writePoolError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapPool(pool),
	})
}

func (a *API) updatePoolTheme(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	var payload poolThemeRequest
	if err := decodeJSON(req, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}

	pool, err := a.pools.UpdatePoolTheme(req.Context(), ports.UpdatePoolThemeInput{
		PoolID: req.PathValue("id"),
		UserID: user.ID,
		Theme: ports.PoolThemeInput{
			DisplayName:    payload.DisplayName,
			LogoURL:        payload.LogoURL,
			BannerURL:      payload.BannerURL,
			MascotURL:      payload.MascotURL,
			PrimaryColor:   payload.PrimaryColor,
			SecondaryColor: payload.SecondaryColor,
			AccentColor:    payload.AccentColor,
		},
	})
	if err != nil {
		writePoolError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapPool(pool),
	})
}

func (a *API) listPrizeRules(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	rules, err := a.pools.ListPoolPrizeRules(req.Context(), req.PathValue("id"), user.ID)
	if err != nil {
		writePoolError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapPrizeRules(rules),
	})
}

func (a *API) updatePrizeRules(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	var payload updatePrizeRulesRequest
	if err := decodeJSON(req, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}

	inputRules, ok := mapPrizeRuleInputs(payload.Rules)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_input")
		return
	}

	rules, err := a.pools.UpdatePoolPrizeRules(req.Context(), ports.UpdatePrizeRulesInput{
		PoolID:              req.PathValue("id"),
		UserID:              user.ID,
		PrizePoolPercentage: payload.PrizePoolPercentage,
		Rules:               inputRules,
	})
	if err != nil {
		log.Printf("update prize rules failed pool_id=%s user_id=%s error=%v", req.PathValue("id"), user.ID, err)
		writePoolError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapPrizeRules(rules),
	})
}

func (a *API) getPrizePreview(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	preview, err := a.pools.GetPoolPrizePreview(req.Context(), req.PathValue("id"), user.ID)
	if err != nil {
		writePoolError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapPrizePreview(preview),
	})
}

func (a *API) updateRankingTiePolicy(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	var payload updateRankingTiePolicyRequest
	if err := decodeJSON(req, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}

	pool, err := a.pools.UpdatePoolRankingTiePolicy(req.Context(), ports.UpdateRankingTiePolicyInput{
		PoolID: req.PathValue("id"),
		UserID: user.ID,
		Policy: payload.Policy,
	})
	if err != nil {
		writePoolError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapPool(pool),
	})
}

func (a *API) listRankingTiebreakers(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	tiebreakers, err := a.pools.ListPoolRankingTiebreakers(req.Context(), req.PathValue("id"), user.ID)
	if err != nil {
		writePoolError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapRankingTiebreakers(tiebreakers),
	})
}

func (a *API) updateRankingTiebreakers(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	var payload updateRankingTiebreakersRequest
	if err := decodeJSON(req, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}

	tiebreakers, err := a.pools.UpdatePoolRankingTiebreakers(req.Context(), ports.UpdateRankingTiebreakersInput{
		PoolID:      req.PathValue("id"),
		UserID:      user.ID,
		Tiebreakers: mapRankingTiebreakerInputs(payload.Tiebreakers),
	})
	if err != nil {
		log.Printf("update ranking tiebreakers failed pool_id=%s user_id=%s error=%v", req.PathValue("id"), user.ID, err)
		writePoolError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapRankingTiebreakers(tiebreakers),
	})
}

func (a *API) listRankingManualTiebreakers(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	decisions, err := a.pools.ListPoolRankingManualTiebreakers(req.Context(), req.PathValue("id"), user.ID)
	if err != nil {
		writePoolError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapRankingManualTiebreakers(decisions),
	})
}

func (a *API) updateRankingManualTiebreakers(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	var payload updateRankingManualTiebreakersRequest
	if err := decodeJSON(req, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}

	decisions, err := a.pools.UpdatePoolRankingManualTiebreakers(req.Context(), ports.UpdateRankingManualTiebreakersInput{
		PoolID:    req.PathValue("id"),
		UserID:    user.ID,
		Reason:    payload.Reason,
		Decisions: mapRankingManualTiebreakerInputs(payload.Decisions),
	})
	if err != nil {
		writePoolError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapRankingManualTiebreakers(decisions),
	})
}

func (a *API) listRankingManualTiebreakerAuditLogs(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	logs, err := a.pools.ListPoolRankingManualTiebreakerAuditLogs(req.Context(), req.PathValue("id"), user.ID)
	if err != nil {
		writePoolError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapRankingManualTiebreakerAuditLogs(logs),
	})
}

func mapRankingTiebreakerInputs(payload []rankingTiebreakerRequest) []ports.RankingTiebreakerInput {
	tiebreakers := make([]ports.RankingTiebreakerInput, 0, len(payload))
	for _, tiebreaker := range payload {
		tiebreakers = append(tiebreakers, ports.RankingTiebreakerInput{
			Code:    tiebreaker.Code,
			Enabled: tiebreaker.Enabled,
		})
	}
	return tiebreakers
}

func mapRankingManualTiebreakerInputs(payload []rankingManualTiebreakerRequest) []ports.RankingManualTiebreakerInput {
	decisions := make([]ports.RankingManualTiebreakerInput, 0, len(payload))
	for _, decision := range payload {
		decisions = append(decisions, ports.RankingManualTiebreakerInput{
			UserID: decision.UserID,
		})
	}
	return decisions
}

func mapScoringRuleInputs(payload []scoringRuleRequest) ([]ports.ScoringRuleInput, bool) {
	if len(payload) == 0 {
		return nil, false
	}

	rules := make([]ports.ScoringRuleInput, 0, len(payload))
	for _, rule := range payload {
		if rule.Points == nil {
			return nil, false
		}

		enabled := true
		if rule.Enabled != nil {
			enabled = *rule.Enabled
		}
		rules = append(rules, ports.ScoringRuleInput{
			Code:    rule.Code,
			Points:  *rule.Points,
			Enabled: enabled,
		})
	}

	return rules, true
}

func mapPrizeRuleInputs(payload []prizeRuleRequest) ([]ports.PrizeRuleInput, bool) {
	if len(payload) == 0 {
		return nil, false
	}

	rules := make([]ports.PrizeRuleInput, 0, len(payload))
	for _, rule := range payload {
		if rule.Position == nil || rule.Percentage == nil {
			return nil, false
		}
		rules = append(rules, ports.PrizeRuleInput{
			Position:    *rule.Position,
			Percentage:  *rule.Percentage,
			Description: rule.Description,
		})
	}

	return rules, true
}

func (a *API) authenticatedUser(w http.ResponseWriter, req *http.Request) (domain.User, bool) {
	user, err := a.auth.Profile(req.Context(), bearerToken(req.Header.Get("Authorization")))
	if err != nil {
		writeAuthError(w, err)
		return domain.User{}, false
	}

	return user, true
}

func writePoolError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "invalid_input")
	case errors.Is(err, domain.ErrUnauthorized):
		writeError(w, http.StatusUnauthorized, "unauthorized")
	case errors.Is(err, domain.ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden")
	case errors.Is(err, domain.ErrTournamentNotFound):
		writeError(w, http.StatusNotFound, "tournament_not_found")
	case errors.Is(err, domain.ErrPoolNotFound):
		writeError(w, http.StatusNotFound, "pool_not_found")
	case errors.Is(err, domain.ErrUserNotFound):
		writeError(w, http.StatusNotFound, "user_not_found")
	case errors.Is(err, domain.ErrPaymentRequired):
		writeError(w, http.StatusConflict, "payment_required")
	case errors.Is(err, domain.ErrPredictionSettingsLocked):
		writeError(w, http.StatusConflict, "prediction_settings_locked")
	default:
		log.Printf("pool request failed with internal error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error")
	}
}
