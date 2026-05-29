package ports

import (
	"context"

	"pollavar-back/internal/core/domain"
)

type CreatePoolInput struct {
	TournamentSlug              string
	Name                        string
	Description                 string
	EntryFeeCents               int64
	Currency                    string
	CollectionResponsibleUserID string
	PredictionCloseHoursBefore  int
	CreatedByUserID             string
}

type JoinPoolInput struct {
	InviteCode string
	UserID     string
}

type PoolUseCase interface {
	CreatePool(ctx context.Context, input CreatePoolInput) (domain.Pool, error)
	ListUserPools(ctx context.Context, userID string) ([]domain.Pool, error)
	GetUserPool(ctx context.Context, id string, userID string) (domain.Pool, error)
	JoinPool(ctx context.Context, input JoinPoolInput) (domain.Pool, error)
}
