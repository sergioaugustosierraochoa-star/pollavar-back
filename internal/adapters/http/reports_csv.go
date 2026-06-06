package httpadapter

import (
	"bytes"
	"encoding/csv"
	"fmt"

	"pollavar-back/internal/core/domain"
)

func encodePredictionsReportCSV(rows []domain.PredictionReportRow) ([]byte, error) {
	var buffer bytes.Buffer
	writer := csv.NewWriter(&buffer)
	if err := writer.Write([]string{
		"type",
		"pool_id",
		"user_id",
		"user_name",
		"username",
		"prediction_id",
		"match_id",
		"match_number",
		"definition_code",
		"definition_label",
		"value_type",
		"home_score",
		"away_score",
		"outcome",
		"value_text",
		"value_number",
		"range_min",
		"range_max",
		"created_at",
		"updated_at",
	}); err != nil {
		return nil, err
	}

	for _, row := range rows {
		if err := writer.Write([]string{
			csvSafeCell(row.Type),
			csvSafeCell(row.PoolID),
			csvSafeCell(row.UserID),
			csvSafeCell(row.UserName),
			csvSafeCell(row.Username),
			csvSafeCell(row.PredictionID),
			csvSafeCell(row.MatchID),
			formatCSVPositiveInt(row.MatchNumber),
			csvSafeCell(row.DefinitionCode),
			csvSafeCell(row.DefinitionLabel),
			csvSafeCell(row.ValueType),
			formatCSVIntPointer(row.HomeScore),
			formatCSVIntPointer(row.AwayScore),
			csvSafeCell(string(row.Outcome)),
			csvSafeCell(row.ValueText),
			formatCSVIntPointer(row.ValueNumber),
			formatCSVIntPointer(row.RangeMin),
			formatCSVIntPointer(row.RangeMax),
			formatCSVTime(row.CreatedAt),
			formatCSVTime(row.UpdatedAt),
		}); err != nil {
			return nil, err
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

func encodeRankingPaymentsCSV(rows []domain.RankingPaymentReportRow) ([]byte, error) {
	var buffer bytes.Buffer
	writer := csv.NewWriter(&buffer)
	if err := writer.Write([]string{
		"pool_id",
		"user_id",
		"user_name",
		"username",
		"position",
		"points",
		"event_count",
		"prize_cents",
		"payment_cents",
		"currency",
		"payment_status",
	}); err != nil {
		return nil, err
	}

	for _, row := range rows {
		if err := writer.Write([]string{
			csvSafeCell(row.PoolID),
			csvSafeCell(row.UserID),
			csvSafeCell(row.UserName),
			csvSafeCell(row.Username),
			fmt.Sprintf("%d", row.Position),
			fmt.Sprintf("%d", row.Points),
			fmt.Sprintf("%d", row.EventCount),
			fmt.Sprintf("%d", row.PrizeCents),
			fmt.Sprintf("%d", row.PaymentCents),
			csvSafeCell(row.Currency),
			csvSafeCell(row.PaymentStatus),
		}); err != nil {
			return nil, err
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

func reportsCSVDisposition(prefix string, poolID string) string {
	filename := fmt.Sprintf("%s-%s.csv", prefix, csvFilenamePart(poolID))
	return fmt.Sprintf("attachment; filename=%q", filename)
}

func formatCSVPositiveInt(value int) string {
	if value <= 0 {
		return ""
	}
	return fmt.Sprintf("%d", value)
}
