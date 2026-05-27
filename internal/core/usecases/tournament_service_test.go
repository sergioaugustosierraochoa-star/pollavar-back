package usecases

import (
	"context"
	"errors"
	"testing"

	"pollavar-back/internal/core/domain"
)

type tournamentRepositoryStub struct {
	list func(context.Context) ([]domain.Tournament, error)
	get  func(context.Context, string) (domain.Tournament, error)
}

func (s tournamentRepositoryStub) List(ctx context.Context) ([]domain.Tournament, error) {
	return s.list(ctx)
}

func (s tournamentRepositoryStub) GetBySlug(ctx context.Context, slug string) (domain.Tournament, error) {
	return s.get(ctx, slug)
}

func TestTournamentServiceListTournaments(t *testing.T) {
	service := NewTournamentService(tournamentRepositoryStub{
		list: func(context.Context) ([]domain.Tournament, error) {
			return []domain.Tournament{{ID: "tournament-id"}}, nil
		},
	})

	tournaments, err := service.ListTournaments(context.Background())
	if err != nil {
		t.Fatalf("ListTournaments returned error: %v", err)
	}
	if len(tournaments) != 1 || tournaments[0].ID != "tournament-id" {
		t.Fatalf("ListTournaments returned unexpected tournaments: %#v", tournaments)
	}
}

func TestTournamentServiceListTournamentsReturnsRepositoryError(t *testing.T) {
	repositoryErr := errors.New("repository failed")
	service := NewTournamentService(tournamentRepositoryStub{
		list: func(context.Context) ([]domain.Tournament, error) {
			return nil, repositoryErr
		},
	})

	if _, err := service.ListTournaments(context.Background()); !errors.Is(err, repositoryErr) {
		t.Fatalf("ListTournaments error = %v, want %v", err, repositoryErr)
	}
}

func TestTournamentServiceGetTournament(t *testing.T) {
	service := NewTournamentService(tournamentRepositoryStub{
		get: func(_ context.Context, slug string) (domain.Tournament, error) {
			if slug != "fifa-world-cup-2026" {
				t.Fatalf("GetTournament did not normalize slug: %s", slug)
			}
			return domain.Tournament{Slug: slug}, nil
		},
	})

	tournament, err := service.GetTournament(context.Background(), " FIFA-WORLD-CUP-2026 ")
	if err != nil {
		t.Fatalf("GetTournament returned error: %v", err)
	}
	if tournament.Slug != "fifa-world-cup-2026" {
		t.Fatalf("GetTournament returned unexpected tournament: %#v", tournament)
	}
}

func TestTournamentServiceGetTournamentErrors(t *testing.T) {
	service := NewTournamentService(tournamentRepositoryStub{
		get: func(context.Context, string) (domain.Tournament, error) {
			return domain.Tournament{}, domain.ErrTournamentNotFound
		},
	})

	if _, err := service.GetTournament(context.Background(), " "); !errors.Is(err, domain.ErrTournamentNotFound) {
		t.Fatalf("GetTournament blank slug error = %v", err)
	}
	if _, err := service.GetTournament(context.Background(), "missing"); !errors.Is(err, domain.ErrTournamentNotFound) {
		t.Fatalf("GetTournament missing slug error = %v", err)
	}
}
