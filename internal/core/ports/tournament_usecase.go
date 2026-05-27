package ports

import (
	"context"

	"pollavar-back/internal/core/domain"
)

type TournamentUseCase interface {
	ListTournaments(ctx context.Context) ([]domain.Tournament, error)
	GetTournament(ctx context.Context, slug string) (domain.Tournament, error)
}
