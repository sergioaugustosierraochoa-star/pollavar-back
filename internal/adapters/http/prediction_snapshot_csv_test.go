package httpadapter

import (
	"encoding/csv"
	"strings"
	"testing"
	"time"

	"pollavar-back/internal/core/domain"
)

func TestEncodePredictionSnapshotCSVSanitizesFormulaCells(t *testing.T) {
	score := 2
	now := time.Date(2026, time.June, 11, 22, 0, 0, 0, time.UTC)
	payload, err := encodePredictionSnapshotCSV(domain.PredictionSnapshot{
		ID:          "snapshot-id",
		PoolID:      "pool-id",
		MatchID:     "match-id",
		GeneratedAt: now,
		Checksum:    "checksum",
		Entries: []domain.PredictionSnapshotEntry{
			{
				UserID:          "user-id",
				ParticipantName: "=HYPERLINK(\"https://example.com\")",
				HasPrediction:   true,
				HomeScore:       &score,
				AwayScore:       &score,
				PredictedAt:     &now,
				UpdatedAt:       &now,
			},
		},
	})
	if err != nil {
		t.Fatalf("encodePredictionSnapshotCSV returned error: %v", err)
	}

	rows, err := csv.NewReader(strings.NewReader(string(payload))).ReadAll()
	if err != nil {
		t.Fatalf("csv output could not be parsed: %v", err)
	}
	if len(rows) != 2 || rows[1][6] != "'=HYPERLINK(\"https://example.com\")" {
		t.Fatalf("csv formula cell was not sanitized: %s", string(payload))
	}
}
