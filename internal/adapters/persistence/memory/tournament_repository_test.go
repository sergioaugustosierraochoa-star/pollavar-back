package memory

import (
	"context"
	"errors"
	"testing"

	"pollavar-back/internal/core/domain"
)

func TestTournamentRepositoryListReturnsClone(t *testing.T) {
	repository := NewTournamentRepository()

	tournaments, err := repository.List(context.Background())
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if len(tournaments) != 1 {
		t.Fatalf("List returned %d tournaments", len(tournaments))
	}

	tournaments[0].Name = "mutated"
	again, err := repository.List(context.Background())
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if again[0].Name == "mutated" {
		t.Fatal("List should return a clone")
	}
}

func TestTournamentRepositoryListReturnsContextError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := NewTournamentRepository().List(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("List should return context error, got %v", err)
	}
}

func TestTournamentRepositoryGetBySlug(t *testing.T) {
	tournament, err := NewTournamentRepository().GetBySlug(context.Background(), "fifa-world-cup-2026")
	if err != nil {
		t.Fatalf("GetBySlug returned error: %v", err)
	}
	if tournament.ID != "fifa-world-cup-2026" || len(tournament.Groups) != 12 {
		t.Fatalf("GetBySlug returned unexpected tournament: %#v", tournament)
	}
}

func TestTournamentRepositoryGetBySlugErrors(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	repository := NewTournamentRepository()
	if _, err := repository.GetBySlug(ctx, "fifa-world-cup-2026"); !errors.Is(err, context.Canceled) {
		t.Fatalf("GetBySlug should return context error, got %v", err)
	}
	if _, err := repository.GetBySlug(context.Background(), "missing"); !errors.Is(err, domain.ErrTournamentNotFound) {
		t.Fatalf("GetBySlug should return not found, got %v", err)
	}
}
