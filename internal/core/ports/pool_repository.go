package ports

import (
	"context"
	"time"

	"pollavar-back/internal/core/domain"
)

type PoolRepository interface {
	Create(ctx context.Context, pool domain.Pool, owner domain.PoolParticipant) (domain.Pool, error)
	ListByUser(ctx context.Context, userID string) ([]domain.Pool, error)
	GetByIDForUser(ctx context.Context, id string, userID string) (domain.Pool, error)
	JoinByInviteCode(ctx context.Context, inviteCode string, userID string, joinedAt time.Time) (domain.Pool, error)
}
