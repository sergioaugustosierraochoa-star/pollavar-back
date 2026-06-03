package memory

import (
	"context"
	"errors"
	"testing"
	"time"

	"pollavar-back/internal/core/domain"
)

func TestPredictionRepositoryGetMatch(t *testing.T) {
	repository := NewPredictionRepository()

	match, err := repository.GetMatch(context.Background(), " fifa-world-cup-2026 ", " fifa-world-cup-2026-match-001 ")
	if err != nil {
		t.Fatalf("GetMatch returned error: %v", err)
	}
	if match.ID != "fifa-world-cup-2026-match-001" || match.MatchNumber != 1 || match.HomeSlot == "" || match.AwaySlot == "" {
		t.Fatalf("GetMatch returned unexpected match: %#v", match)
	}
}

func TestPredictionRepositoryGetMatchErrors(t *testing.T) {
	repository := NewPredictionRepository()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := repository.GetMatch(ctx, "fifa-world-cup-2026", "fifa-world-cup-2026-match-001"); !errors.Is(err, context.Canceled) {
		t.Fatalf("GetMatch context error = %v", err)
	}
	if _, err := repository.GetMatch(context.Background(), "fifa-world-cup-2026", "missing"); !errors.Is(err, domain.ErrMatchNotFound) {
		t.Fatalf("GetMatch missing error = %v", err)
	}
}

func TestPredictionRepositoryListMatches(t *testing.T) {
	repository := NewPredictionRepository()

	matches, err := repository.ListMatches(context.Background(), " fifa-world-cup-2026 ")
	if err != nil {
		t.Fatalf("ListMatches returned error: %v", err)
	}
	if len(matches) != 72 {
		t.Fatalf("len(matches) = %d, want 72", len(matches))
	}
	if matches[0].ID != "fifa-world-cup-2026-match-001" || matches[71].ID != "fifa-world-cup-2026-match-072" {
		t.Fatalf("ListMatches returned unexpected ordering: first=%#v last=%#v", matches[0], matches[71])
	}

	matches[0].ID = "mutated"
	matchesAgain, err := repository.ListMatches(context.Background(), "fifa-world-cup-2026")
	if err != nil {
		t.Fatalf("ListMatches after mutation returned error: %v", err)
	}
	if matchesAgain[0].ID != "fifa-world-cup-2026-match-001" {
		t.Fatalf("ListMatches should return clones, got first=%#v", matchesAgain[0])
	}
}

func TestPredictionRepositoryListMatchesErrors(t *testing.T) {
	repository := NewPredictionRepository()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := repository.ListMatches(ctx, "fifa-world-cup-2026"); !errors.Is(err, context.Canceled) {
		t.Fatalf("ListMatches context error = %v", err)
	}
}

func TestPredictionRepositoryUpsertAndListByPoolUser(t *testing.T) {
	repository := NewPredictionRepository()
	createdAt := time.Date(2026, time.June, 11, 12, 0, 0, 0, time.UTC)
	updatedAt := createdAt.Add(time.Hour)

	created, err := repository.Upsert(context.Background(), domain.Prediction{
		PoolID:    " pool-id ",
		UserID:    " user-id ",
		MatchID:   " fifa-world-cup-2026-match-002 ",
		HomeScore: 1,
		AwayScore: 0,
		CreatedAt: createdAt,
		UpdatedAt: createdAt,
	})
	if err != nil {
		t.Fatalf("Upsert create returned error: %v", err)
	}
	if created.ID == "" || !created.CreatedAt.Equal(createdAt) {
		t.Fatalf("Upsert create returned unexpected prediction: %#v", created)
	}

	updated, err := repository.Upsert(context.Background(), domain.Prediction{
		PoolID:    " pool-id ",
		UserID:    " user-id ",
		MatchID:   " fifa-world-cup-2026-match-002 ",
		HomeScore: 2,
		AwayScore: 1,
		CreatedAt: updatedAt,
		UpdatedAt: updatedAt,
	})
	if err != nil {
		t.Fatalf("Upsert update returned error: %v", err)
	}
	if updated.ID != created.ID || !updated.CreatedAt.Equal(createdAt) || !updated.UpdatedAt.Equal(updatedAt) {
		t.Fatalf("Upsert update should preserve identity and creation date, got %#v", updated)
	}
	if updated.HomeScore != 2 || updated.AwayScore != 1 {
		t.Fatalf("Upsert update scores = %d-%d, want 2-1", updated.HomeScore, updated.AwayScore)
	}

	_, err = repository.Upsert(context.Background(), domain.Prediction{
		PoolID:    "other-pool",
		UserID:    "user-id",
		MatchID:   "fifa-world-cup-2026-match-001",
		HomeScore: 0,
		AwayScore: 0,
		CreatedAt: createdAt,
		UpdatedAt: createdAt,
	})
	if err != nil {
		t.Fatalf("Upsert other pool returned error: %v", err)
	}

	predictions, err := repository.ListByPoolUser(context.Background(), " pool-id ", " user-id ")
	if err != nil {
		t.Fatalf("ListByPoolUser returned error: %v", err)
	}
	if len(predictions) != 1 || predictions[0].ID != created.ID || predictions[0].HomeScore != 2 {
		t.Fatalf("ListByPoolUser returned unexpected predictions: %#v", predictions)
	}
}

func TestPredictionRepositoryUpsertAndListErrors(t *testing.T) {
	repository := NewPredictionRepository()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := repository.Upsert(ctx, domain.Prediction{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("Upsert context error = %v", err)
	}
	if _, err := repository.ListByPoolUser(ctx, "pool-id", "user-id"); !errors.Is(err, context.Canceled) {
		t.Fatalf("ListByPoolUser context error = %v", err)
	}

	previousReader := randomReader
	randomReader = failingRandomReader{}
	t.Cleanup(func() {
		randomReader = previousReader
	})

	if _, err := repository.Upsert(context.Background(), domain.Prediction{PoolID: "pool-id", UserID: "user-id", MatchID: "match-id"}); err == nil || err.Error() != "random failed" {
		t.Fatalf("Upsert random error = %v, want random failed", err)
	}
}
