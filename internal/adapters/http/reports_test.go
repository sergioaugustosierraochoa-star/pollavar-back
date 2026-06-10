package httpadapter

import (
	"testing"

	"pollavar-back/internal/core/domain"
)

func TestBuildRankingPaymentRowsSplitsTiedPrizeSlots(t *testing.T) {
	ranking := []domain.RankingEntry{
		{
			Position: 1,
			Participant: domain.PoolParticipant{
				PoolID:        "pool-id",
				UserID:        "user-1",
				UserName:      "Ana",
				Username:      "ana",
				PaymentStatus: domain.PaymentStatusConfirmed,
				PrizeEligible: true,
			},
		},
		{
			Position: 1,
			Participant: domain.PoolParticipant{
				PoolID:        "pool-id",
				UserID:        "user-2",
				UserName:      "Beto",
				Username:      "beto",
				PaymentStatus: domain.PaymentStatusConfirmed,
				PrizeEligible: true,
			},
		},
		{
			Position: 3,
			Participant: domain.PoolParticipant{
				PoolID:        "pool-id",
				UserID:        "user-3",
				UserName:      "Carla",
				Username:      "carla",
				PaymentStatus: domain.PaymentStatusConfirmed,
				PrizeEligible: true,
			},
		},
	}
	payments := domain.PaymentCollection{
		Payments: []domain.Payment{
			{UserID: "user-1", AmountCents: 10000, Status: domain.PaymentStatusConfirmed},
			{UserID: "user-2", AmountCents: 10000, Status: domain.PaymentStatusConfirmed},
			{UserID: "user-3", AmountCents: 10000, Status: domain.PaymentStatusConfirmed},
		},
	}
	prizes := domain.PrizePreview{
		Currency:         "COP",
		RankingTiePolicy: domain.RankingTiePolicySplitEqual,
		Payouts: []domain.PrizePayout{
			{Position: 1, EstimatedAmountCents: 7000},
			{Position: 2, EstimatedAmountCents: 2000},
			{Position: 3, EstimatedAmountCents: 1000},
		},
	}

	rows := buildRankingPaymentRows(ranking, payments, prizes)

	if len(rows) != 3 {
		t.Fatalf("rows len = %d, want 3", len(rows))
	}
	if rows[0].PrizeCents != 4500 || rows[1].PrizeCents != 4500 {
		t.Fatalf("tied prize cents = %d/%d, want 4500/4500", rows[0].PrizeCents, rows[1].PrizeCents)
	}
	if rows[2].PrizeCents != 1000 {
		t.Fatalf("third prize cents = %d, want 1000", rows[2].PrizeCents)
	}
}
