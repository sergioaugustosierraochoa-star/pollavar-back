package ports

import (
	"context"

	"pollavar-back/internal/core/domain"
)

type TournamentRepository interface {
	List(ctx context.Context) ([]domain.Tournament, error)
	GetBySlug(ctx context.Context, slug string) (domain.Tournament, error)
}
