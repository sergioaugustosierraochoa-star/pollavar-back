package httpadapter

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strings"
	"time"
	"unicode"

	"pollavar-back/internal/core/domain"
)

func encodePredictionSnapshotCSV(snapshot domain.PredictionSnapshot) ([]byte, error) {
	var buffer bytes.Buffer
	writer := csv.NewWriter(&buffer)
	if err := writer.Write([]string{
		"snapshot_id",
		"pool_id",
		"match_id",
		"generated_at",
		"checksum",
		"user_id",
		"participant_name",
		"has_prediction",
		"home_score",
		"away_score",
		"outcome",
		"predicted_at",
		"updated_at",
	}); err != nil {
		return nil, err
	}

	for _, entry := range snapshot.Entries {
		if err := writer.Write([]string{
			csvSafeCell(snapshot.ID),
			csvSafeCell(snapshot.PoolID),
			csvSafeCell(snapshot.MatchID),
			formatCSVTime(snapshot.GeneratedAt),
			csvSafeCell(snapshot.Checksum),
			csvSafeCell(entry.UserID),
			csvSafeCell(entry.ParticipantName),
			fmt.Sprintf("%t", entry.HasPrediction),
			formatCSVIntPointer(entry.HomeScore),
			formatCSVIntPointer(entry.AwayScore),
			csvSafeCell(string(entry.Outcome)),
			formatCSVTimePointer(entry.PredictedAt),
			formatCSVTimePointer(entry.UpdatedAt),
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

func predictionSnapshotCSVDisposition(snapshot domain.PredictionSnapshot) string {
	filename := fmt.Sprintf(
		"prediction-snapshot-%s-%s.csv",
		csvFilenamePart(snapshot.PoolID),
		csvFilenamePart(snapshot.MatchID),
	)
	return fmt.Sprintf("attachment; filename=%q", filename)
}

func csvFilenamePart(value string) string {
	var builder strings.Builder
	for _, current := range strings.ToLower(strings.TrimSpace(value)) {
		if (current >= 'a' && current <= 'z') || (current >= '0' && current <= '9') || current == '-' || current == '_' {
			builder.WriteRune(current)
			continue
		}
		if unicode.IsSpace(current) {
			builder.WriteByte('-')
		}
	}
	if builder.Len() == 0 {
		return "snapshot"
	}
	return builder.String()
}

func csvSafeCell(value string) string {
	trimmed := strings.TrimLeft(value, " \t\r\n")
	if trimmed == "" {
		return value
	}
	switch trimmed[0] {
	case '=', '+', '-', '@':
		return "'" + value
	default:
		return value
	}
}

func formatCSVIntPointer(value *int) string {
	if value == nil {
		return ""
	}
	return fmt.Sprintf("%d", *value)
}

func formatCSVTimePointer(value *time.Time) string {
	if value == nil {
		return ""
	}
	return formatCSVTime(*value)
}

func formatCSVTime(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.UTC().Format(time.RFC3339)
}
