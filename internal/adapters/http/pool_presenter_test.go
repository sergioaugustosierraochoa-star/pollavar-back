package httpadapter

import (
	"testing"

	"pollavar-back/internal/core/domain"
)

func TestMapPoolParticipantFallsBackToUserIDForDisplayNames(t *testing.T) {
	response := mapPoolParticipant(domain.PoolParticipant{
		ID:     "participant-id",
		PoolID: "pool-id",
		UserID: "user-id",
	})

	if response.Username != "user-id" || response.UserName != "user-id" {
		t.Fatalf("mapPoolParticipant fallback = %#v, want user-id for username and user_name", response)
	}
}

func TestMapPoolParticipantUsesStoredDisplayNames(t *testing.T) {
	response := mapPoolParticipant(domain.PoolParticipant{
		ID:       "participant-id",
		PoolID:   "pool-id",
		UserID:   "user-id",
		UserName: "Sergio Sierra",
		Username: "ssierraburit",
	})

	if response.Username != "ssierraburit" || response.UserName != "Sergio Sierra" {
		t.Fatalf("mapPoolParticipant display names = %#v", response)
	}
}
