package usecases

import (
	"context"
	"strings"

	"pollavar-back/internal/core/domain"
	"pollavar-back/internal/core/ports"
)

func requirePoolForUser(ctx context.Context, pools ports.PoolRepository, poolID string, userID string) (domain.Pool, string, error) {
	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedUserID := strings.TrimSpace(userID)
	if normalizedPoolID == "" || normalizedUserID == "" {
		return domain.Pool{}, "", domain.ErrUnauthorized
	}

	pool, err := pools.GetByIDForUser(ctx, normalizedPoolID, normalizedUserID)
	if err != nil {
		return domain.Pool{}, "", err
	}
	return pool, normalizedUserID, nil
}

func requirePoolAdmin(ctx context.Context, pools ports.PoolRepository, poolID string, userID string) (domain.Pool, string, error) {
	pool, normalizedUserID, err := requirePoolForUser(ctx, pools, poolID, userID)
	if err != nil {
		return domain.Pool{}, "", err
	}
	if !pool.CanManagePool() {
		return domain.Pool{}, "", domain.ErrForbidden
	}
	return pool, normalizedUserID, nil
}

func requirePoolPaymentManager(ctx context.Context, pools ports.PoolRepository, poolID string, userID string) (domain.Pool, string, error) {
	pool, normalizedUserID, err := requirePoolForUser(ctx, pools, poolID, userID)
	if err != nil {
		return domain.Pool{}, "", err
	}
	if !pool.CanManagePayments(normalizedUserID) {
		return domain.Pool{}, "", domain.ErrForbidden
	}
	return pool, normalizedUserID, nil
}
