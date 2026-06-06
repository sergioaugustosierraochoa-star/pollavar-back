package ports

import (
	"context"

	"pollavar-back/internal/core/domain"
)

type TournamentRepository interface {
	List(ctx context.Context) ([]domain.Tournament, error)
	GetByID(ctx context.Context, id string) (domain.Tournament, error)
	GetBySlug(ctx context.Context, slug string) (domain.Tournament, error)
	SaveGeneratedBracket(ctx context.Context, tournamentID string, matches []domain.Match, rules []domain.AdvancementRule) ([]domain.Match, []domain.AdvancementRule, error)
	UpdateTiebreakers(ctx context.Context, tournamentID string, tiebreakers []domain.AdvancementTiebreaker) (domain.Tournament, error)
	UpdateMatchSlotOverride(ctx context.Context, override domain.MatchSlotOverride) (domain.Tournament, error)
}
