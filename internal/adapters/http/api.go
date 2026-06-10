package httpadapter

import (
	"errors"
	"net/http"
	"strings"

	"pollavar-back/internal/core/domain"
	"pollavar-back/internal/core/ports"
	"pollavar-back/internal/platform/config"
)

type API struct {
	mux         *http.ServeMux
	cfg         config.Config
	auth        ports.AuthUseCase
	tournaments ports.TournamentUseCase
	pools       ports.PoolUseCase
	predictions ports.PredictionUseCase
}

func NewAPI(cfg config.Config, auth ports.AuthUseCase, tournaments ports.TournamentUseCase, pools ports.PoolUseCase, predictions ports.PredictionUseCase) http.Handler {
	api := &API{
		mux:         http.NewServeMux(),
		cfg:         cfg,
		auth:        auth,
		tournaments: tournaments,
		pools:       pools,
		predictions: predictions,
	}

	api.routes()
	return recoverer(cors(api, cfg.CORSAllowedOrigins))
}

func (a *API) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	if a.blockPendingPasswordChange(w, req) {
		return
	}

	a.mux.ServeHTTP(w, req)
}

func (a *API) blockPendingPasswordChange(w http.ResponseWriter, req *http.Request) bool {
	if allowsPendingPasswordChange(req) {
		return false
	}

	token := bearerToken(req.Header.Get("Authorization"))
	if token == "" {
		return false
	}

	user, err := a.auth.Profile(req.Context(), token)
	if err != nil {
		return false
	}
	if !user.MustChangePassword {
		return false
	}

	writeError(w, http.StatusForbidden, "password_change_required")
	return true
}

func allowsPendingPasswordChange(req *http.Request) bool {
	path := req.URL.Path
	method := req.Method

	switch {
	case method == http.MethodOptions:
		return true
	case method == http.MethodGet && (path == "/ping" || path == "/api/v1/status"):
		return true
	case method == http.MethodPost && (path == "/api/v1/auth/register" || path == "/api/v1/auth/login" || path == "/api/v1/auth/password-reset"):
		return true
	case method == http.MethodPut && (path == "/api/v1/auth/password" || path == "/api/v1/auth/password-reset"):
		return true
	case method == http.MethodGet && path == "/api/v1/auth/me":
		return true
	case method == http.MethodGet && (path == "/api/v1/tournaments" || strings.HasPrefix(path, "/api/v1/tournaments/")):
		return true
	default:
		return false
	}
}

func (a *API) routes() {
	a.mux.HandleFunc("GET /ping", a.ping)
	a.mux.HandleFunc("GET /api/v1/status", a.status)
	a.mux.HandleFunc("POST /api/v1/auth/register", a.register)
	a.mux.HandleFunc("POST /api/v1/auth/login", a.login)
	a.mux.HandleFunc("GET /api/v1/auth/me", a.profile)
	a.mux.HandleFunc("PUT /api/v1/auth/me", a.updateProfile)
	a.mux.HandleFunc("PUT /api/v1/auth/password", a.changePassword)
	a.mux.HandleFunc("POST /api/v1/auth/password-reset", a.requestPasswordReset)
	a.mux.HandleFunc("PUT /api/v1/auth/password-reset", a.resetPassword)
	a.mux.HandleFunc("GET /api/v1/tournaments", a.listTournaments)
	a.mux.HandleFunc("GET /api/v1/tournaments/{slug}", a.getTournament)
	a.mux.HandleFunc("PUT /api/v1/tournaments/{id}/tiebreakers", a.updateTournamentTiebreakers)
	a.mux.HandleFunc("PUT /api/v1/tournaments/{id}/matches/{match_id}/slots", a.updateMatchSlotOverride)
	a.mux.HandleFunc("POST /api/v1/tournaments/{id}/brackets/generate", a.generateKnockoutBracket)
	a.mux.HandleFunc("POST /api/v1/pools", a.createPool)
	a.mux.HandleFunc("GET /api/v1/pools", a.listPools)
	a.mux.HandleFunc("POST /api/v1/pools/join", a.joinPool)
	a.mux.HandleFunc("GET /api/v1/pools/{id}/payments", a.listPayments)
	a.mux.HandleFunc("GET /api/v1/pools/{id}/join-requests", a.listPoolJoinRequests)
	a.mux.HandleFunc("POST /api/v1/pools/{id}/join-requests/{request_id}/approve", a.approvePoolJoinRequest)
	a.mux.HandleFunc("POST /api/v1/pools/{id}/join-requests/{request_id}/reject", a.rejectPoolJoinRequest)
	a.mux.HandleFunc("GET /api/v1/pools/{id}/payments.csv", a.downloadPaymentsCSV)
	a.mux.HandleFunc("GET /api/v1/pools/{id}/reports/predictions.csv", a.downloadPredictionsReportCSV)
	a.mux.HandleFunc("GET /api/v1/pools/{id}/reports/ranking-payments.csv", a.downloadRankingPaymentsCSV)
	a.mux.HandleFunc("GET /api/v1/pools/{id}/audit-logs", a.listAuditLogs)
	a.mux.HandleFunc("POST /api/v1/pools/{id}/recalculations", a.recalculatePool)
	a.mux.HandleFunc("PUT /api/v1/pools/{id}/payments/{user_id}", a.upsertPayment)
	a.mux.HandleFunc("GET /api/v1/pools/{id}/prize-rules", a.listPrizeRules)
	a.mux.HandleFunc("PUT /api/v1/pools/{id}/prize-rules", a.updatePrizeRules)
	a.mux.HandleFunc("GET /api/v1/pools/{id}/prizes/preview", a.getPrizePreview)
	a.mux.HandleFunc("PUT /api/v1/pools/{id}/ranking-tie-policy", a.updateRankingTiePolicy)
	a.mux.HandleFunc("GET /api/v1/pools/{id}/ranking-tiebreakers", a.listRankingTiebreakers)
	a.mux.HandleFunc("PUT /api/v1/pools/{id}/ranking-tiebreakers", a.updateRankingTiebreakers)
	a.mux.HandleFunc("GET /api/v1/pools/{id}/ranking-manual-tiebreakers", a.listRankingManualTiebreakers)
	a.mux.HandleFunc("PUT /api/v1/pools/{id}/ranking-manual-tiebreakers", a.updateRankingManualTiebreakers)
	a.mux.HandleFunc("GET /api/v1/pools/{id}/ranking-manual-tiebreakers/audit-logs", a.listRankingManualTiebreakerAuditLogs)
	a.mux.HandleFunc("GET /api/v1/pools/{id}/scoring-rules", a.listScoringRules)
	a.mux.HandleFunc("PUT /api/v1/pools/{id}/scoring-rules", a.updateScoringRules)
	a.mux.HandleFunc("PUT /api/v1/pools/{id}/prediction-settings", a.updatePredictionSettings)
	a.mux.HandleFunc("PUT /api/v1/pools/{id}/theme", a.updatePoolTheme)
	a.mux.HandleFunc("GET /api/v1/pools/{id}/matches/{match_id}/prediction-snapshot", a.getPredictionSnapshot)
	a.mux.HandleFunc("GET /api/v1/pools/{id}/matches/{match_id}/prediction-snapshot.csv", a.downloadPredictionSnapshotCSV)
	a.mux.HandleFunc("POST /api/v1/pools/{id}/matches/{match_id}/prediction-snapshot", a.generatePredictionSnapshot)
	a.mux.HandleFunc("GET /api/v1/pools/{id}/underdog-bonuses", a.listMatchUnderdogBonuses)
	a.mux.HandleFunc("PUT /api/v1/pools/{id}/underdog-bonuses/{match_id}", a.saveMatchUnderdogBonus)
	a.mux.HandleFunc("GET /api/v1/pools/{id}/prediction-settings-overrides", a.listPredictionSettingsOverrides)
	a.mux.HandleFunc("PUT /api/v1/pools/{id}/prediction-settings-overrides", a.updatePredictionSettingsOverrides)
	a.mux.HandleFunc("GET /api/v1/pools/{id}/match-prediction-settings", a.listEffectiveMatchPredictionSettings)
	a.mux.HandleFunc("GET /api/v1/pools/{id}/global-prediction-templates", a.listGlobalPredictionTemplates)
	a.mux.HandleFunc("PUT /api/v1/pools/{id}/global-prediction-templates/{template_code}", a.saveGlobalPredictionTemplate)
	a.mux.HandleFunc("GET /api/v1/pools/{id}/global-prediction-definitions", a.listGlobalPredictionDefinitions)
	a.mux.HandleFunc("PUT /api/v1/pools/{id}/global-prediction-definitions", a.updateGlobalPredictionDefinitions)
	a.mux.HandleFunc("GET /api/v1/pools/{id}/global-predictions", a.listGlobalPredictions)
	a.mux.HandleFunc("PUT /api/v1/pools/{id}/global-predictions/{definition_code}", a.saveGlobalPrediction)
	a.mux.HandleFunc("GET /api/v1/pools/{id}/global-results", a.listGlobalPredictionResults)
	a.mux.HandleFunc("PUT /api/v1/pools/{id}/global-results/{definition_code}", a.saveGlobalPredictionResult)
	a.mux.HandleFunc("GET /api/v1/pools/{id}/global-results/{definition_code}/answers", a.getGlobalPredictionAnswerSummary)
	a.mux.HandleFunc("PUT /api/v1/pools/{id}/global-results/{definition_code}/aliases", a.updateGlobalPredictionAliases)
	a.mux.HandleFunc("GET /api/v1/pools/{id}/global-prizes/preview", a.getGlobalPredictionPrizePreview)
	a.mux.HandleFunc("PUT /api/v1/pools/{id}/match-results/{match_id}", a.saveMatchResult)
	a.mux.HandleFunc("GET /api/v1/pools/{id}/match-results/{match_id}/audit-logs", a.listMatchResultAuditLogs)
	a.mux.HandleFunc("GET /api/v1/pools/{id}/official-standings", a.listOfficialStandings)
	a.mux.HandleFunc("PUT /api/v1/pools/{id}/official-standings", a.replaceOfficialStandings)
	a.mux.HandleFunc("GET /api/v1/pools/{id}/official-standings/audit-logs", a.listOfficialStandingAuditLogs)
	a.mux.HandleFunc("GET /api/v1/pools/{id}/ranking", a.listRanking)
	a.mux.HandleFunc("GET /api/v1/pools/{id}/ranking/{user_id}/points", a.listPointDetails)
	a.mux.HandleFunc("GET /api/v1/pools/{id}/ranking/{user_id}/closed-predictions", a.listClosedPredictions)
	a.mux.HandleFunc("GET /api/v1/pools/{id}/predictions", a.listPredictions)
	a.mux.HandleFunc("GET /api/v1/pools/{id}/predictions/summary", a.getPredictionSummary)
	a.mux.HandleFunc("GET /api/v1/pools/{id}/predictions/statuses", a.listPredictionStatuses)
	a.mux.HandleFunc("PUT /api/v1/pools/{id}/predictions/{match_id}", a.savePrediction)
	a.mux.HandleFunc("GET /api/v1/pools/{id}/standing-predictions", a.listStandingPredictions)
	a.mux.HandleFunc("PUT /api/v1/pools/{id}/standing-predictions/{group_id}", a.saveStandingPrediction)
	a.mux.HandleFunc("GET /api/v1/pools/{id}", a.getPool)
}

func (a *API) ping(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("pong"))
}

func (a *API) status(w http.ResponseWriter, req *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"app": "PollaVAR",
		"env": a.cfg.AppEnv,
	})
}

func (a *API) listTournaments(w http.ResponseWriter, req *http.Request) {
	tournaments, err := a.tournaments.ListTournaments(req.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapTournamentSummaries(tournaments),
	})
}

func (a *API) getTournament(w http.ResponseWriter, req *http.Request) {
	tournament, err := a.tournaments.GetTournament(req.Context(), req.PathValue("slug"))
	if err != nil {
		if errors.Is(err, domain.ErrTournamentNotFound) {
			writeError(w, http.StatusNotFound, "tournament_not_found")
			return
		}

		writeError(w, http.StatusInternalServerError, "internal_error")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapTournament(tournament),
	})
}
