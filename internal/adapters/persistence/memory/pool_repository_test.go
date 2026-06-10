package memory

import (
	"context"
	"errors"
	"testing"
	"time"

	"pollavar-back/internal/core/domain"
)

type failAfterReadsReader struct {
	remaining int
}

func (r *failAfterReadsReader) Read(p []byte) (int, error) {
	if r.remaining == 0 {
		return 0, errors.New("random failed")
	}
	r.remaining--
	for i := range p {
		p[i] = byte(i + 1)
	}
	return len(p), nil
}

func TestPoolRepositoryCreateAndRead(t *testing.T) {
	repository := NewPoolRepository()
	firstCreatedAt := time.Date(2026, time.May, 28, 10, 0, 0, 0, time.UTC)
	secondCreatedAt := firstCreatedAt.Add(time.Hour)

	firstPool, err := repository.Create(context.Background(), domain.Pool{
		TournamentID: "tournament-id",
		Name:         "First pool",
		InviteCode:   " abc123 ",
		Currency:     "COP",
		CreatedAt:    firstCreatedAt,
		Theme: domain.PoolTheme{
			DisplayName:    "Oficina FC",
			PrimaryColor:   "#0F766E",
			SecondaryColor: "#111827",
			AccentColor:    "#F59E0B",
			CreatedAt:      firstCreatedAt,
			UpdatedAt:      firstCreatedAt,
		},
		PrizeRules:   []domain.PrizeRule{{Type: "position", Position: 1}},
		ScoringRules: []domain.ScoringRule{{Code: "exact", Points: 3, Enabled: true}},
	}, domain.PoolParticipant{
		UserID:        "user-id",
		Role:          domain.PoolParticipantRoleAdmin,
		PaymentStatus: domain.PaymentStatusPending,
		PrizeEligible: true,
		JoinedAt:      firstCreatedAt,
	})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if firstPool.ID == "" || firstPool.InviteCode != "ABC123" {
		t.Fatalf("Create returned unexpected pool: %#v", firstPool)
	}
	if len(firstPool.Participants) != 1 || firstPool.Participants[0].PoolID != firstPool.ID {
		t.Fatalf("Create returned unexpected participants: %#v", firstPool.Participants)
	}
	if firstPool.CurrentUserRole != domain.PoolParticipantRoleAdmin || firstPool.Theme.PoolID != firstPool.ID || firstPool.Theme.ID == "" {
		t.Fatalf("Create returned unexpected detail metadata: %#v", firstPool)
	}

	secondPool, err := repository.Create(context.Background(), domain.Pool{
		TournamentID: "tournament-id",
		Name:         "Second pool",
		InviteCode:   "second",
		CreatedAt:    secondCreatedAt,
	}, domain.PoolParticipant{UserID: "user-id"})
	if err != nil {
		t.Fatalf("Create second returned error: %v", err)
	}

	pools, err := repository.ListByUser(context.Background(), "user-id")
	if err != nil {
		t.Fatalf("ListByUser returned error: %v", err)
	}
	if len(pools) != 2 || pools[0].ID != secondPool.ID || pools[1].ID != firstPool.ID {
		t.Fatalf("ListByUser returned unexpected pools: %#v", pools)
	}
	if len(pools[1].Participants) != 1 || pools[1].CurrentUserRole != domain.PoolParticipantRoleAdmin {
		t.Fatalf("ListByUser should include current membership only, got %#v", pools[1])
	}

	found, err := repository.GetByIDForUser(context.Background(), firstPool.ID, "user-id")
	if err != nil {
		t.Fatalf("GetByIDForUser returned error: %v", err)
	}
	if found.ID != firstPool.ID || found.PrizeRules[0].Position != 1 || found.ScoringRules[0].Code != "exact" {
		t.Fatalf("GetByIDForUser returned unexpected pool: %#v", found)
	}
	if found.Theme.DisplayName != "Oficina FC" || found.CurrentUserRole != domain.PoolParticipantRoleAdmin {
		t.Fatalf("GetByIDForUser returned unexpected theme or role: %#v", found)
	}

	found.Participants[0].UserID = "mutated"
	foundAgain, err := repository.GetByIDForUser(context.Background(), firstPool.ID, "user-id")
	if err != nil {
		t.Fatalf("GetByIDForUser after mutation returned error: %v", err)
	}
	if foundAgain.Participants[0].UserID != "user-id" {
		t.Fatalf("repository should return clones, got %#v", foundAgain.Participants)
	}
}

func TestPoolRepositoryUpdateTheme(t *testing.T) {
	repository := NewPoolRepository()
	createdAt := time.Date(2026, time.May, 28, 10, 0, 0, 0, time.UTC)
	updatedAt := createdAt.Add(time.Hour)
	pool, err := repository.Create(context.Background(), domain.Pool{
		TournamentID: "tournament-id",
		Name:         "Pool",
		InviteCode:   "theme",
		Currency:     "COP",
		CreatedAt:    createdAt,
		UpdatedAt:    createdAt,
		Theme: domain.PoolTheme{
			DisplayName:    "Viejo",
			PrimaryColor:   "#0F766E",
			SecondaryColor: "#111827",
			AccentColor:    "#F59E0B",
			CreatedAt:      createdAt,
			UpdatedAt:      createdAt,
		},
	}, domain.PoolParticipant{UserID: "user-id", Role: domain.PoolParticipantRoleAdmin})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}

	err = repository.UpdateTheme(context.Background(), pool.ID, domain.PoolTheme{
		DisplayName:    "Nuevo",
		LogoURL:        "https://cdn.example.com/logo.png",
		BannerURL:      "/assets/banner.png",
		PrimaryColor:   "#007A3D",
		SecondaryColor: "#101828",
		AccentColor:    "#C8A45D",
		CreatedAt:      pool.Theme.CreatedAt,
		UpdatedAt:      updatedAt,
	})
	if err != nil {
		t.Fatalf("UpdateTheme returned error: %v", err)
	}

	found, err := repository.GetByIDForUser(context.Background(), pool.ID, "user-id")
	if err != nil {
		t.Fatalf("GetByIDForUser returned error: %v", err)
	}
	if found.Theme.ID != pool.Theme.ID || found.Theme.PoolID != pool.ID || found.Theme.DisplayName != "Nuevo" || found.Theme.LogoURL != "https://cdn.example.com/logo.png" {
		t.Fatalf("UpdateTheme saved unexpected theme: %#v", found.Theme)
	}
	if !found.Theme.UpdatedAt.Equal(updatedAt) {
		t.Fatalf("UpdateTheme updatedAt = %v, want %v", found.Theme.UpdatedAt, updatedAt)
	}
}

func TestPoolRepositoryScoringRules(t *testing.T) {
	repository := NewPoolRepository()
	pool, err := repository.Create(context.Background(), domain.Pool{
		InviteCode:                 "invite",
		ScoringRules:               domain.DefaultScoringRules(),
		TournamentID:               "tournament-id",
		Name:                       "Pool",
		CreatedAt:                  time.Date(2026, time.May, 28, 10, 0, 0, 0, time.UTC),
		PredictionCloseHoursBefore: 6,
	}, domain.PoolParticipant{UserID: "owner-id", Role: domain.PoolParticipantRoleAdmin})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}

	rules, err := repository.ListScoringRules(context.Background(), pool.ID)
	if err != nil {
		t.Fatalf("ListScoringRules returned error: %v", err)
	}
	if len(rules) != 5 ||
		rules[0].Code != domain.ScoringRuleExactScore ||
		rules[1].Code != domain.ScoringRuleScoreDifference ||
		rules[2].Code != domain.ScoringRuleMatchResult ||
		rules[3].Code != domain.ScoringRuleGroupPositionExact ||
		rules[4].Code != domain.ScoringRuleUnderdogBonus ||
		rules[4].Enabled {
		t.Fatalf("ListScoringRules returned unexpected rules: %#v", rules)
	}

	updatedRules, err := repository.ReplaceScoringRules(context.Background(), pool.ID, []domain.ScoringRule{
		{Code: domain.ScoringRuleExactScore, Points: 7, Enabled: true},
		{Code: domain.ScoringRuleScoreDifference, Points: 3, Enabled: true},
		{Code: domain.ScoringRuleMatchResult, Points: 2, Enabled: false},
		{Code: domain.ScoringRuleGroupPositionExact, Points: 4, Enabled: true},
	})
	if err != nil {
		t.Fatalf("ReplaceScoringRules returned error: %v", err)
	}
	if len(updatedRules) != 4 || updatedRules[0].Points != 7 || updatedRules[1].Points != 3 || updatedRules[2].Enabled || updatedRules[3].Points != 4 {
		t.Fatalf("ReplaceScoringRules returned unexpected rules: %#v", updatedRules)
	}

	updatedRules[0].Points = 99
	rulesAgain, err := repository.ListScoringRules(context.Background(), pool.ID)
	if err != nil {
		t.Fatalf("ListScoringRules after mutation returned error: %v", err)
	}
	if rulesAgain[0].Points != 7 {
		t.Fatalf("repository should return scoring rule clones, got %#v", rulesAgain)
	}
}

func TestPoolRepositoryPrizeRules(t *testing.T) {
	repository := NewPoolRepository()
	pool, err := repository.Create(context.Background(), domain.Pool{
		InviteCode:   "invite",
		TournamentID: "tournament-id",
		Name:         "Pool",
		CreatedAt:    time.Date(2026, time.May, 28, 10, 0, 0, 0, time.UTC),
		PrizeRules: []domain.PrizeRule{
			{Type: domain.PrizeRuleRanking, Position: 1, Percentage: 100, Currency: "COP", Description: "Ganador"},
		},
	}, domain.PoolParticipant{UserID: "owner-id", Role: domain.PoolParticipantRoleAdmin})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}

	rules, err := repository.ListPrizeRules(context.Background(), pool.ID)
	if err != nil {
		t.Fatalf("ListPrizeRules returned error: %v", err)
	}
	if len(rules) != 1 || rules[0].Position != 1 || rules[0].Percentage != 100 {
		t.Fatalf("ListPrizeRules returned unexpected rules: %#v", rules)
	}

	updatedRules, err := repository.ReplacePrizeRules(context.Background(), pool.ID, []domain.PrizeRule{
		{Type: domain.PrizeRuleRanking, Position: 2, Percentage: 30, Currency: "COP", Description: "Segundo"},
		{Type: domain.PrizeRuleRanking, Position: 1, Percentage: 70, Currency: "COP", Description: "Primero"},
	})
	if err != nil {
		t.Fatalf("ReplacePrizeRules returned error: %v", err)
	}
	if len(updatedRules) != 2 || updatedRules[0].ID == "" || updatedRules[0].Position != 1 || updatedRules[1].Position != 2 {
		t.Fatalf("ReplacePrizeRules returned unexpected rules: %#v", updatedRules)
	}

	updatedRules[0].Description = "mutated"
	rulesAgain, err := repository.ListPrizeRules(context.Background(), pool.ID)
	if err != nil {
		t.Fatalf("ListPrizeRules after mutation returned error: %v", err)
	}
	if rulesAgain[0].Description != "Primero" {
		t.Fatalf("repository should return prize rule clones, got %#v", rulesAgain)
	}
}

func TestPoolRepositoryPrizeRuleErrors(t *testing.T) {
	repository := NewPoolRepository()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := repository.ListPrizeRules(ctx, "pool-id"); !errors.Is(err, context.Canceled) {
		t.Fatalf("ListPrizeRules context error = %v", err)
	}
	if _, err := repository.ReplacePrizeRules(ctx, "pool-id", nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("ReplacePrizeRules context error = %v", err)
	}
	if _, err := repository.ListPrizeRules(context.Background(), "missing"); !errors.Is(err, domain.ErrPoolNotFound) {
		t.Fatalf("ListPrizeRules missing pool error = %v", err)
	}
	if _, err := repository.ReplacePrizeRules(context.Background(), "missing", nil); !errors.Is(err, domain.ErrPoolNotFound) {
		t.Fatalf("ReplacePrizeRules missing pool error = %v", err)
	}
}

func TestPoolRepositoryPayments(t *testing.T) {
	repository := NewPoolRepository()
	now := time.Date(2026, time.May, 28, 10, 0, 0, 0, time.UTC)
	pool, err := repository.Create(context.Background(), domain.Pool{InviteCode: "invite", Currency: "COP"}, domain.PoolParticipant{UserID: "owner-id", Role: domain.PoolParticipantRoleAdmin})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	request, err := repository.CreateJoinRequestByInviteCode(context.Background(), "invite", "participant-id", now)
	if err != nil {
		t.Fatalf("CreateJoinRequestByInviteCode returned error: %v", err)
	}
	if _, err := repository.ApproveJoinRequest(context.Background(), pool.ID, request.ID, "owner-id", now); err != nil {
		t.Fatalf("ApproveJoinRequest returned error: %v", err)
	}

	confirmedAt := now.Add(time.Minute)
	payment, err := repository.UpsertPayment(context.Background(), domain.Payment{
		PoolID:      pool.ID,
		UserID:      "participant-id",
		AmountCents: 5000000,
		Currency:    "COP",
		Method:      domain.PaymentMethodBankTransfer,
		Status:      domain.PaymentStatusConfirmed,
		Reference:   "TRX-123",
		ConfirmedBy: "owner-id",
		ConfirmedAt: &confirmedAt,
		CreatedAt:   now,
		UpdatedAt:   now.Add(time.Minute),
	})
	if err != nil {
		t.Fatalf("UpsertPayment returned error: %v", err)
	}
	if payment.ID == "" || payment.CreatedAt != now {
		t.Fatalf("UpsertPayment returned unexpected payment: %#v", payment)
	}

	foundPool, err := repository.GetByIDForUser(context.Background(), pool.ID, "owner-id")
	if err != nil {
		t.Fatalf("GetByIDForUser returned error: %v", err)
	}
	if foundPool.Participants[1].PaymentStatus != domain.PaymentStatusConfirmed {
		t.Fatalf("UpsertPayment should sync participant payment status, got %#v", foundPool.Participants)
	}

	payment.ConfirmedAt = nil
	payments, err := repository.ListPayments(context.Background(), pool.ID)
	if err != nil {
		t.Fatalf("ListPayments returned error: %v", err)
	}
	if len(payments) != 1 || payments[0].ConfirmedAt == nil || !payments[0].ConfirmedAt.Equal(confirmedAt) {
		t.Fatalf("ListPayments returned unexpected payments: %#v", payments)
	}

	*payments[0].ConfirmedAt = now.Add(24 * time.Hour)
	paymentsAgain, err := repository.ListPayments(context.Background(), pool.ID)
	if err != nil {
		t.Fatalf("ListPayments after mutation returned error: %v", err)
	}
	if paymentsAgain[0].ConfirmedAt == nil || !paymentsAgain[0].ConfirmedAt.Equal(confirmedAt) {
		t.Fatalf("repository should return payment clones, got %#v", paymentsAgain)
	}

	updated, err := repository.UpsertPayment(context.Background(), domain.Payment{
		PoolID:      pool.ID,
		UserID:      "participant-id",
		AmountCents: 5000000,
		Currency:    "COP",
		Method:      domain.PaymentMethodCash,
		Status:      domain.PaymentStatusRejected,
		CreatedAt:   now.Add(2 * time.Hour),
		UpdatedAt:   now.Add(2 * time.Hour),
	})
	if err != nil {
		t.Fatalf("UpsertPayment update returned error: %v", err)
	}
	if updated.ID != paymentsAgain[0].ID || !updated.CreatedAt.Equal(now) || updated.Status != domain.PaymentStatusRejected {
		t.Fatalf("UpsertPayment update should preserve identity and created_at, got %#v", updated)
	}

	foundPool, err = repository.GetByIDForUser(context.Background(), pool.ID, "owner-id")
	if err != nil {
		t.Fatalf("GetByIDForUser after payment removal returned error: %v", err)
	}
	for _, participant := range foundPool.Participants {
		if participant.UserID == "participant-id" {
			t.Fatalf("UpsertPayment should remove inactive participant when payment is not confirmed, got %#v", foundPool.Participants)
		}
	}

	joinRequests, err := repository.ListJoinRequests(context.Background(), pool.ID)
	if err != nil {
		t.Fatalf("ListJoinRequests after payment removal returned error: %v", err)
	}
	foundPendingRequest := false
	for _, request := range joinRequests {
		if request.UserID == "participant-id" && request.Status == domain.PoolJoinRequestStatusPending {
			foundPendingRequest = true
			break
		}
	}
	if !foundPendingRequest {
		t.Fatalf("UpsertPayment should reopen a pending join request, got %#v", joinRequests)
	}
}

func TestPoolRepositoryUpsertPaymentDoesNotRemoveAdminAccess(t *testing.T) {
	repository := NewPoolRepository()
	now := time.Date(2026, time.May, 28, 10, 0, 0, 0, time.UTC)
	pool, err := repository.Create(context.Background(), domain.Pool{InviteCode: "invite", Currency: "COP"}, domain.PoolParticipant{UserID: "owner-id", Role: domain.PoolParticipantRoleAdmin})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}

	if _, err := repository.UpsertPayment(context.Background(), domain.Payment{
		PoolID:      pool.ID,
		UserID:      "owner-id",
		AmountCents: 0,
		Currency:    "COP",
		Method:      domain.PaymentMethodCash,
		Status:      domain.PaymentStatusPending,
		CreatedAt:   now,
		UpdatedAt:   now,
	}); err != nil {
		t.Fatalf("UpsertPayment returned error: %v", err)
	}

	foundPool, err := repository.GetByIDForUser(context.Background(), pool.ID, "owner-id")
	if err != nil {
		t.Fatalf("GetByIDForUser after admin payment update returned error: %v", err)
	}
	if foundPool.CurrentUserRole != domain.PoolParticipantRoleAdmin || len(foundPool.Participants) != 1 {
		t.Fatalf("admin should keep access after payment is marked pending, got %#v", foundPool)
	}

	joinRequests, err := repository.ListJoinRequests(context.Background(), pool.ID)
	if err != nil {
		t.Fatalf("ListJoinRequests returned error: %v", err)
	}
	if len(joinRequests) != 0 {
		t.Fatalf("admin payment changes should not create join requests, got %#v", joinRequests)
	}
}

func TestPoolRepositoryPaymentErrors(t *testing.T) {
	repository := NewPoolRepository()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := repository.ListPayments(ctx, "pool-id"); !errors.Is(err, context.Canceled) {
		t.Fatalf("ListPayments context error = %v", err)
	}
	if _, err := repository.UpsertPayment(ctx, domain.Payment{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("UpsertPayment context error = %v", err)
	}
	if _, err := repository.ListPayments(context.Background(), "missing"); !errors.Is(err, domain.ErrPoolNotFound) {
		t.Fatalf("ListPayments missing pool error = %v", err)
	}
	if _, err := repository.UpsertPayment(context.Background(), domain.Payment{PoolID: "missing", UserID: "user-id"}); !errors.Is(err, domain.ErrPoolNotFound) {
		t.Fatalf("UpsertPayment missing pool error = %v", err)
	}

	pool, err := repository.Create(context.Background(), domain.Pool{InviteCode: "invite"}, domain.PoolParticipant{UserID: "owner-id"})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if _, err := repository.UpsertPayment(context.Background(), domain.Payment{PoolID: pool.ID, UserID: "missing-user"}); !errors.Is(err, domain.ErrUserNotFound) {
		t.Fatalf("UpsertPayment missing user error = %v", err)
	}
}

func TestPoolRepositoryCreateErrors(t *testing.T) {
	repository := NewPoolRepository()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := repository.Create(ctx, domain.Pool{}, domain.PoolParticipant{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("Create context error = %v", err)
	}
	if _, err := repository.Create(context.Background(), domain.Pool{InviteCode: "invite"}, domain.PoolParticipant{}); err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if _, err := repository.Create(context.Background(), domain.Pool{InviteCode: "INVITE"}, domain.PoolParticipant{}); !errors.Is(err, domain.ErrPoolInviteCodeAlreadyExists) {
		t.Fatalf("Create duplicate error = %v", err)
	}
}

func TestPoolRepositoryCreateReturnsRandomErrors(t *testing.T) {
	tests := []struct {
		name      string
		remaining int
	}{
		{name: "pool id", remaining: 0},
		{name: "participant id", remaining: 1},
		{name: "theme id", remaining: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			previousReader := randomReader
			randomReader = &failAfterReadsReader{remaining: tt.remaining}
			t.Cleanup(func() {
				randomReader = previousReader
			})

			_, err := NewPoolRepository().Create(context.Background(), domain.Pool{InviteCode: "invite"}, domain.PoolParticipant{})
			if err == nil || err.Error() != "random failed" {
				t.Fatalf("Create error = %v, want random failed", err)
			}
		})
	}
}

func TestPoolRepositoryListAndGetErrors(t *testing.T) {
	repository := NewPoolRepository()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := repository.ListByUser(ctx, "user-id"); !errors.Is(err, context.Canceled) {
		t.Fatalf("ListByUser context error = %v", err)
	}
	if _, err := repository.GetByIDForUser(ctx, "pool-id", "user-id"); !errors.Is(err, context.Canceled) {
		t.Fatalf("GetByIDForUser context error = %v", err)
	}
	if _, err := repository.GetByIDForUser(context.Background(), "missing", "user-id"); !errors.Is(err, domain.ErrPoolNotFound) {
		t.Fatalf("GetByIDForUser missing error = %v", err)
	}

	pool, err := repository.Create(context.Background(), domain.Pool{InviteCode: "invite"}, domain.PoolParticipant{UserID: "other-user"})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if _, err := repository.GetByIDForUser(context.Background(), pool.ID, "user-id"); !errors.Is(err, domain.ErrPoolNotFound) {
		t.Fatalf("GetByIDForUser unauthorized user error = %v", err)
	}
}

func TestPoolRepositoryCreateJoinRequestByInviteCode(t *testing.T) {
	repository := NewPoolRepository()
	requestedAt := time.Date(2026, time.May, 28, 10, 0, 0, 0, time.UTC)
	pool, err := repository.Create(context.Background(), domain.Pool{InviteCode: "invite"}, domain.PoolParticipant{UserID: "owner-id"})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}

	request, err := repository.CreateJoinRequestByInviteCode(context.Background(), " INVITE ", "user-id", requestedAt)
	if err != nil {
		t.Fatalf("CreateJoinRequestByInviteCode returned error: %v", err)
	}
	if request.ID == "" || request.PoolID != pool.ID || request.UserID != "user-id" || request.Status != domain.PoolJoinRequestStatusPending || !request.RequestedAt.Equal(requestedAt) {
		t.Fatalf("CreateJoinRequestByInviteCode returned unexpected request: %#v", request)
	}
	if _, err := repository.GetByIDForUser(context.Background(), pool.ID, "user-id"); !errors.Is(err, domain.ErrPoolNotFound) {
		t.Fatalf("pending request should not grant pool access, got %v", err)
	}

	requests, err := repository.ListJoinRequests(context.Background(), pool.ID)
	if err != nil {
		t.Fatalf("ListJoinRequests returned error: %v", err)
	}
	if len(requests) != 1 || requests[0].Status != domain.PoolJoinRequestStatusPending {
		t.Fatalf("ListJoinRequests returned unexpected requests: %#v", requests)
	}

	approved, err := repository.ApproveJoinRequest(context.Background(), pool.ID, request.ID, "owner-id", requestedAt.Add(time.Hour))
	if err != nil {
		t.Fatalf("ApproveJoinRequest returned error: %v", err)
	}
	if approved.Status != domain.PoolJoinRequestStatusApproved || approved.ReviewedAt == nil || approved.ReviewedByID != "owner-id" {
		t.Fatalf("ApproveJoinRequest returned unexpected request: %#v", approved)
	}
	joinedPool, err := repository.GetByIDForUser(context.Background(), pool.ID, "user-id")
	if err != nil {
		t.Fatalf("GetByIDForUser after approve returned error: %v", err)
	}
	if joinedPool.CurrentUserRole != domain.PoolParticipantRoleParticipant || len(joinedPool.Participants) != 2 {
		t.Fatalf("approved request should grant participant access: %#v", joinedPool)
	}
	participant := joinedPool.Participants[1]
	if participant.ID == "" || participant.PoolID != pool.ID || participant.UserID != "user-id" || !participant.JoinedAt.Equal(requestedAt.Add(time.Hour)) {
		t.Fatalf("ApproveJoinRequest created unexpected participant: %#v", participant)
	}
	if participant.Role != domain.PoolParticipantRoleParticipant || participant.PaymentStatus != domain.PaymentStatusConfirmed || !participant.PrizeEligible {
		t.Fatalf("ApproveJoinRequest assigned unexpected defaults: %#v", participant)
	}

	joinedAgain, err := repository.CreateJoinRequestByInviteCode(context.Background(), "invite", "user-id", requestedAt.Add(2*time.Hour))
	if err != nil {
		t.Fatalf("CreateJoinRequestByInviteCode existing returned error: %v", err)
	}
	if joinedAgain.Status != domain.PoolJoinRequestStatusApproved {
		t.Fatalf("existing participant request status = %s, want approved", joinedAgain.Status)
	}
}

func TestPoolRepositoryCreateJoinRequestByInviteCodeErrors(t *testing.T) {
	repository := NewPoolRepository()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := repository.CreateJoinRequestByInviteCode(ctx, "invite", "user-id", time.Now()); !errors.Is(err, context.Canceled) {
		t.Fatalf("CreateJoinRequestByInviteCode context error = %v", err)
	}
	if _, err := repository.CreateJoinRequestByInviteCode(context.Background(), "missing", "user-id", time.Now()); !errors.Is(err, domain.ErrPoolNotFound) {
		t.Fatalf("CreateJoinRequestByInviteCode missing error = %v", err)
	}

	pool, err := repository.Create(context.Background(), domain.Pool{InviteCode: "invite"}, domain.PoolParticipant{UserID: "owner-id"})
	if err != nil || pool.ID == "" {
		t.Fatalf("Create returned pool=%#v error=%v", pool, err)
	}

	previousReader := randomReader
	randomReader = failingRandomReader{}
	t.Cleanup(func() {
		randomReader = previousReader
	})

	if _, err := repository.CreateJoinRequestByInviteCode(context.Background(), "invite", "user-id", time.Now()); err == nil || err.Error() != "random failed" {
		t.Fatalf("CreateJoinRequestByInviteCode random error = %v, want random failed", err)
	}
}
