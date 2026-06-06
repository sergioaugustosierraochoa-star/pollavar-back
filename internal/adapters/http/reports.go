package httpadapter

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"pollavar-back/internal/core/domain"
	"pollavar-back/internal/core/ports"
)

func (a *API) downloadPredictionsReportCSV(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	rows, err := a.predictions.ListPredictionReportRows(req.Context(), req.PathValue("id"), user.ID)
	if err != nil {
		writePredictionError(w, err)
		return
	}
	payload, err := encodePredictionsReportCSV(rows)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error")
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", reportsCSVDisposition("predictions", req.PathValue("id")))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(payload)
}

func (a *API) downloadRankingPaymentsCSV(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	poolID := req.PathValue("id")
	ranking, err := a.predictions.ListPoolRanking(req.Context(), poolID, user.ID)
	if err != nil {
		writePredictionError(w, err)
		return
	}
	payments, err := a.pools.ListPoolPayments(req.Context(), poolID, user.ID)
	if err != nil {
		writePoolError(w, err)
		return
	}
	prizes, err := a.pools.GetPoolPrizePreview(req.Context(), poolID, user.ID)
	if err != nil {
		writePoolError(w, err)
		return
	}

	payload, err := encodeRankingPaymentsCSV(buildRankingPaymentRows(ranking, payments, prizes))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error")
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", reportsCSVDisposition("ranking-payments", poolID))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(payload)
}

func (a *API) listAuditLogs(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	input, ok := auditLogsInputFromRequest(req, user.ID)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_input")
		return
	}
	logs, err := a.predictions.ListAuditLogs(req.Context(), input)
	if err != nil {
		writePredictionError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapAuditLogs(logs),
	})
}

func (a *API) recalculatePool(w http.ResponseWriter, req *http.Request) {
	user, ok := a.authenticatedUser(w, req)
	if !ok {
		return
	}

	var payload struct {
		Reason string `json:"reason"`
	}
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json")
		return
	}
	log, err := a.predictions.RecalculatePool(req.Context(), ports.RecalculatePoolInput{
		PoolID: req.PathValue("id"),
		UserID: user.ID,
		Reason: payload.Reason,
	})
	if err != nil {
		writePredictionError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"data": mapAuditLog(log),
	})
}

func auditLogsInputFromRequest(req *http.Request, userID string) (ports.ListAuditLogsInput, bool) {
	query := req.URL.Query()
	limit := 100
	if rawLimit := query.Get("limit"); rawLimit != "" {
		parsedLimit, err := strconv.Atoi(rawLimit)
		if err != nil {
			return ports.ListAuditLogsInput{}, false
		}
		limit = parsedLimit
	}
	from, ok := parseOptionalAuditTime(query.Get("from"))
	if !ok {
		return ports.ListAuditLogsInput{}, false
	}
	to, ok := parseOptionalAuditTime(query.Get("to"))
	if !ok {
		return ports.ListAuditLogsInput{}, false
	}
	return ports.ListAuditLogsInput{
		PoolID:     req.PathValue("id"),
		UserID:     userID,
		EntityType: query.Get("entity_type"),
		Action:     query.Get("action"),
		ActorID:    query.Get("actor_id"),
		From:       from,
		To:         to,
		Limit:      limit,
	}, true
}

func parseOptionalAuditTime(value string) (*time.Time, bool) {
	if value == "" {
		return nil, true
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return nil, false
	}
	return &parsed, true
}

func buildRankingPaymentRows(ranking []domain.RankingEntry, payments domain.PaymentCollection, prizes domain.PrizePreview) []domain.RankingPaymentReportRow {
	paymentsByUserID := make(map[string]domain.Payment, len(payments.Payments))
	for _, payment := range payments.Payments {
		paymentsByUserID[payment.UserID] = payment
	}
	prizesByPosition := make(map[int]int64, len(prizes.Payouts))
	for _, payout := range prizes.Payouts {
		prizesByPosition[payout.Position] = payout.EstimatedAmountCents
	}

	rows := make([]domain.RankingPaymentReportRow, 0, len(ranking))
	for _, entry := range ranking {
		payment := paymentsByUserID[entry.Participant.UserID]
		paymentStatus := string(entry.Participant.PaymentStatus)
		if payment.Status != "" {
			paymentStatus = string(payment.Status)
		}
		rows = append(rows, domain.RankingPaymentReportRow{
			PoolID:        entry.Participant.PoolID,
			UserID:        entry.Participant.UserID,
			UserName:      entry.Participant.UserName,
			Username:      entry.Participant.Username,
			Position:      entry.Position,
			Points:        entry.Points,
			EventCount:    entry.EventCount,
			PrizeCents:    prizesByPosition[entry.Position],
			PaymentCents:  payment.AmountCents,
			Currency:      prizes.Currency,
			PaymentStatus: paymentStatus,
		})
	}
	return rows
}
