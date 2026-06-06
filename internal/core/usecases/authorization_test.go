package usecases

import (
	"context"
	"errors"
	"testing"

	"pollavar-back/internal/core/domain"
)

func TestRequirePoolAdmin(t *testing.T) {
	tests := []struct {
		name                 string
		poolID               string
		userID               string
		wantRepositoryUserID string
		pool                 domain.Pool
		getErr               error
		wantErr              error
	}{
		{name: "blank", poolID: " ", userID: "user-id", wantErr: domain.ErrUnauthorized},
		{name: "participant", poolID: "pool-id", userID: "user-id", pool: domain.Pool{CurrentUserRole: domain.PoolParticipantRoleParticipant}, wantErr: domain.ErrForbidden},
		{name: "admin from another pool", poolID: "pool-id", userID: "admin-id", wantRepositoryUserID: "admin-id", getErr: domain.ErrPoolNotFound, wantErr: domain.ErrPoolNotFound},
		{name: "admin", poolID: " pool-id ", userID: " user-id ", pool: domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleAdmin}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repository := poolRepositoryStub{
				get: func(_ context.Context, poolID string, userID string) (domain.Pool, error) {
					if tt.wantErr == domain.ErrUnauthorized {
						t.Fatal("GetByIDForUser should not be called for blank input")
					}
					wantUserID := tt.wantRepositoryUserID
					if wantUserID == "" {
						wantUserID = "user-id"
					}
					if poolID != "pool-id" || userID != wantUserID {
						t.Fatalf("GetByIDForUser = %q/%q, want pool-id/%s", poolID, userID, wantUserID)
					}
					if tt.getErr != nil {
						return domain.Pool{}, tt.getErr
					}
					return tt.pool, nil
				},
			}

			pool, userID, err := requirePoolAdmin(context.Background(), repository, tt.poolID, tt.userID)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr == nil && (pool.ID != "pool-id" || userID != "user-id") {
				t.Fatalf("pool/user = %#v/%q, want pool-id/user-id", pool, userID)
			}
		})
	}
}

func TestRequirePoolPaymentManager(t *testing.T) {
	tests := []struct {
		name    string
		userID  string
		pool    domain.Pool
		wantErr error
	}{
		{name: "participant", userID: "user-id", pool: domain.Pool{CurrentUserRole: domain.PoolParticipantRoleParticipant, CollectionResponsibleUserID: "collector-id"}, wantErr: domain.ErrForbidden},
		{name: "collection responsible", userID: "collector-id", pool: domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleParticipant, CollectionResponsibleUserID: "collector-id"}},
		{name: "admin", userID: "admin-id", pool: domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleAdmin, CollectionResponsibleUserID: "collector-id"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repository := poolRepositoryStub{
				get: func(_ context.Context, poolID string, userID string) (domain.Pool, error) {
					if poolID != "pool-id" || userID != tt.userID {
						t.Fatalf("GetByIDForUser = %q/%q, want pool-id/%s", poolID, userID, tt.userID)
					}
					return tt.pool, nil
				},
			}

			pool, userID, err := requirePoolPaymentManager(context.Background(), repository, "pool-id", tt.userID)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr == nil && (pool.ID != "pool-id" || userID != tt.userID) {
				t.Fatalf("pool/user = %#v/%q, want pool-id/%s", pool, userID, tt.userID)
			}
		})
	}
}
