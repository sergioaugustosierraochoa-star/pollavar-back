package usecases

import (
	"context"
	"strings"

	"pollavar-back/internal/core/domain"
	"pollavar-back/internal/core/ports"
)

type TournamentService struct {
	repository ports.TournamentRepository
}

func NewTournamentService(repository ports.TournamentRepository) TournamentService {
	return TournamentService{repository: repository}
}

func (s TournamentService) ListTournaments(ctx context.Context) ([]domain.Tournament, error) {
	return s.repository.List(ctx)
}

func (s TournamentService) GetTournament(ctx context.Context, slug string) (domain.Tournament, error) {
	normalizedSlug := strings.TrimSpace(strings.ToLower(slug))
	if normalizedSlug == "" {
		return domain.Tournament{}, domain.ErrTournamentNotFound
	}

	return s.repository.GetBySlug(ctx, normalizedSlug)
}
