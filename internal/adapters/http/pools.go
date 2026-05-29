package httpadapter

import (
	"errors"
	"net/http"

	"pollavar-back/internal/core/domain"
	"pollavar-back/internal/core/ports"
)

type createPoolRequest struct {
	TournamentSlug              string `json:"tournament_slug"`
	Name                        string `json:"name"`
	Description                 string `json:"description"`
	EntryFeeCents               int64  `json:"entry_fee_cents"`
	Currency                    string `json:"currency"`
	CollectionResponsibleUserID string `json:"collection_responsible_user_id"`
	PredictionCloseHoursBefore  int    `json:"prediction_close_hours_before"`
}

type joinPoolRequest struct {
	InviteCode string `json:"invite_code"`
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
		CreatedByUserID:             user.ID,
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

	pool, err := a.pools.JoinPool(req.Context(), ports.JoinPoolInput{
		InviteCode: payload.InviteCode,
		UserID:     user.ID,
	})
	if err != nil {
		writePoolError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapPool(pool),
	})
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
	case errors.Is(err, domain.ErrTournamentNotFound):
		writeError(w, http.StatusNotFound, "tournament_not_found")
	case errors.Is(err, domain.ErrPoolNotFound):
		writeError(w, http.StatusNotFound, "pool_not_found")
	default:
		writeError(w, http.StatusInternalServerError, "internal_error")
	}
}
