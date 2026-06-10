package domain

import "testing"

func TestRankingPrizeAwardsSplitsOccupiedPrizeSlotsForTiedWinners(t *testing.T) {
	preview := PrizePreview{
		RankingTiePolicy: RankingTiePolicySplitEqual,
		Payouts: []PrizePayout{
			{Position: 1, EstimatedAmountCents: 7000},
			{Position: 2, EstimatedAmountCents: 2000},
			{Position: 3, EstimatedAmountCents: 1000},
		},
	}
	ranking := []RankingEntry{
		{Position: 1, Participant: PoolParticipant{UserID: "user-1", PrizeEligible: true}},
		{Position: 1, Participant: PoolParticipant{UserID: "user-2", PrizeEligible: true}},
		{Position: 3, Participant: PoolParticipant{UserID: "user-3", PrizeEligible: true}},
	}

	awards := RankingPrizeAwards(preview, ranking)

	if awards["user-1"].PrizeCents != 4500 || awards["user-2"].PrizeCents != 4500 {
		t.Fatalf("tied award cents = %d/%d, want 4500/4500", awards["user-1"].PrizeCents, awards["user-2"].PrizeCents)
	}
	if awards["user-3"].PrizeCents != 1000 {
		t.Fatalf("third award cents = %d, want 1000", awards["user-3"].PrizeCents)
	}
	if got := awards["user-1"].Positions; len(got) != 2 || got[0] != 1 || got[1] != 2 {
		t.Fatalf("occupied positions = %#v, want [1 2]", got)
	}
}

func TestRankingPrizeAwardsDoesNotReusePrizeSlotsWhenRankingPositionsAreDense(t *testing.T) {
	preview := PrizePreview{
		RankingTiePolicy: RankingTiePolicySplitEqual,
		Payouts: []PrizePayout{
			{Position: 1, EstimatedAmountCents: 7000},
			{Position: 2, EstimatedAmountCents: 2000},
			{Position: 3, EstimatedAmountCents: 1000},
		},
	}
	ranking := []RankingEntry{
		{Position: 1, Participant: PoolParticipant{UserID: "user-1", PrizeEligible: true}},
		{Position: 1, Participant: PoolParticipant{UserID: "user-2", PrizeEligible: true}},
		{Position: 2, Participant: PoolParticipant{UserID: "user-3", PrizeEligible: true}},
	}

	awards := RankingPrizeAwards(preview, ranking)

	if awards["user-1"].PrizeCents != 4500 || awards["user-2"].PrizeCents != 4500 {
		t.Fatalf("tied award cents = %d/%d, want 4500/4500", awards["user-1"].PrizeCents, awards["user-2"].PrizeCents)
	}
	if awards["user-3"].PrizeCents != 1000 {
		t.Fatalf("third award cents = %d, want 1000", awards["user-3"].PrizeCents)
	}
	if got := awards["user-3"].Positions; len(got) != 1 || got[0] != 3 {
		t.Fatalf("third occupied positions = %#v, want [3]", got)
	}
}
