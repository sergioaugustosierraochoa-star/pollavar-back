package usecases

import (
	"context"
	"errors"
	"testing"

	"pollavar-back/internal/core/domain"
	"pollavar-back/internal/core/ports"
)

type tournamentRepositoryStub struct {
	list                 func(context.Context) ([]domain.Tournament, error)
	get                  func(context.Context, string) (domain.Tournament, error)
	saveGeneratedBracket func(context.Context, string, []domain.Match, []domain.AdvancementRule) ([]domain.Match, []domain.AdvancementRule, error)
	updateTiebreakers    func(context.Context, string, []domain.AdvancementTiebreaker) (domain.Tournament, error)
	updateSlots          func(context.Context, domain.MatchSlotOverride) (domain.Tournament, error)
}

func (s tournamentRepositoryStub) List(ctx context.Context) ([]domain.Tournament, error) {
	return s.list(ctx)
}

func (s tournamentRepositoryStub) GetByID(ctx context.Context, id string) (domain.Tournament, error) {
	return s.get(ctx, id)
}

func (s tournamentRepositoryStub) GetBySlug(ctx context.Context, slug string) (domain.Tournament, error) {
	return s.get(ctx, slug)
}

func (s tournamentRepositoryStub) SaveGeneratedBracket(ctx context.Context, tournamentID string, matches []domain.Match, rules []domain.AdvancementRule) ([]domain.Match, []domain.AdvancementRule, error) {
	return s.saveGeneratedBracket(ctx, tournamentID, matches, rules)
}

func (s tournamentRepositoryStub) UpdateTiebreakers(ctx context.Context, tournamentID string, tiebreakers []domain.AdvancementTiebreaker) (domain.Tournament, error) {
	return s.updateTiebreakers(ctx, tournamentID, tiebreakers)
}

func (s tournamentRepositoryStub) UpdateMatchSlotOverride(ctx context.Context, override domain.MatchSlotOverride) (domain.Tournament, error) {
	return s.updateSlots(ctx, override)
}

func TestTournamentServiceListTournaments(t *testing.T) {
	service := NewTournamentService(tournamentRepositoryStub{
		list: func(context.Context) ([]domain.Tournament, error) {
			return []domain.Tournament{{ID: "tournament-id"}}, nil
		},
	})

	tournaments, err := service.ListTournaments(context.Background())
	if err != nil {
		t.Fatalf("ListTournaments returned error: %v", err)
	}
	if len(tournaments) != 1 || tournaments[0].ID != "tournament-id" {
		t.Fatalf("ListTournaments returned unexpected tournaments: %#v", tournaments)
	}
}

func TestTournamentServiceListTournamentsReturnsRepositoryError(t *testing.T) {
	repositoryErr := errors.New("repository failed")
	service := NewTournamentService(tournamentRepositoryStub{
		list: func(context.Context) ([]domain.Tournament, error) {
			return nil, repositoryErr
		},
	})

	if _, err := service.ListTournaments(context.Background()); !errors.Is(err, repositoryErr) {
		t.Fatalf("ListTournaments error = %v, want %v", err, repositoryErr)
	}
}

func TestTournamentServiceGetTournament(t *testing.T) {
	service := NewTournamentService(tournamentRepositoryStub{
		get: func(_ context.Context, slug string) (domain.Tournament, error) {
			if slug != "fifa-world-cup-2026" {
				t.Fatalf("GetTournament did not normalize slug: %s", slug)
			}
			return domain.Tournament{Slug: slug}, nil
		},
	})

	tournament, err := service.GetTournament(context.Background(), " FIFA-WORLD-CUP-2026 ")
	if err != nil {
		t.Fatalf("GetTournament returned error: %v", err)
	}
	if tournament.Slug != "fifa-world-cup-2026" {
		t.Fatalf("GetTournament returned unexpected tournament: %#v", tournament)
	}
}

func TestTournamentServiceGetTournamentErrors(t *testing.T) {
	service := NewTournamentService(tournamentRepositoryStub{
		get: func(context.Context, string) (domain.Tournament, error) {
			return domain.Tournament{}, domain.ErrTournamentNotFound
		},
	})

	if _, err := service.GetTournament(context.Background(), " "); !errors.Is(err, domain.ErrTournamentNotFound) {
		t.Fatalf("GetTournament blank slug error = %v", err)
	}
	if _, err := service.GetTournament(context.Background(), "missing"); !errors.Is(err, domain.ErrTournamentNotFound) {
		t.Fatalf("GetTournament missing slug error = %v", err)
	}
}

func TestTournamentServiceUpdateTournamentTiebreakers(t *testing.T) {
	service := NewTournamentService(tournamentRepositoryStub{
		updateTiebreakers: func(_ context.Context, tournamentID string, tiebreakers []domain.AdvancementTiebreaker) (domain.Tournament, error) {
			if tournamentID != "tournament-1" {
				t.Fatalf("tournamentID = %q, want tournament-1", tournamentID)
			}
			if len(tiebreakers) != 2 || tiebreakers[1] != domain.AdvancementTiebreakerGoalsFor {
				t.Fatalf("unexpected tiebreakers: %#v", tiebreakers)
			}
			return domain.Tournament{ID: tournamentID, Tiebreakers: tiebreakers}, nil
		},
	})

	tournament, err := service.UpdateTournamentTiebreakers(context.Background(), ports.UpdateTournamentTiebreakersInput{
		TournamentID: " tournament-1 ",
		Tiebreakers: []domain.AdvancementTiebreaker{
			domain.AdvancementTiebreakerPoints,
			domain.AdvancementTiebreakerGoalsFor,
		},
	})
	if err != nil {
		t.Fatalf("UpdateTournamentTiebreakers returned error: %v", err)
	}
	if tournament.ID != "tournament-1" || len(tournament.Tiebreakers) != 2 {
		t.Fatalf("unexpected tournament: %#v", tournament)
	}
}

func TestTournamentServiceUpdateTournamentTiebreakersErrors(t *testing.T) {
	service := NewTournamentService(tournamentRepositoryStub{
		updateTiebreakers: func(context.Context, string, []domain.AdvancementTiebreaker) (domain.Tournament, error) {
			t.Fatal("repository should not be called for invalid input")
			return domain.Tournament{}, nil
		},
	})

	cases := []ports.UpdateTournamentTiebreakersInput{
		{TournamentID: " "},
		{TournamentID: "tournament-1", Tiebreakers: []domain.AdvancementTiebreaker{"cards"}},
		{
			TournamentID: "tournament-1",
			Tiebreakers: []domain.AdvancementTiebreaker{
				domain.AdvancementTiebreakerPoints,
				domain.AdvancementTiebreakerPoints,
			},
		},
	}
	for _, input := range cases {
		if _, err := service.UpdateTournamentTiebreakers(context.Background(), input); !errors.Is(err, domain.ErrInvalidInput) {
			t.Fatalf("UpdateTournamentTiebreakers(%#v) error = %v, want ErrInvalidInput", input, err)
		}
	}
}

func TestTournamentServiceUpdateMatchSlotOverride(t *testing.T) {
	service := NewTournamentService(tournamentRepositoryStub{
		updateSlots: func(_ context.Context, override domain.MatchSlotOverride) (domain.Tournament, error) {
			if override.TournamentID != "tournament-1" || override.MatchID != "semi-2" {
				t.Fatalf("unexpected override target: %#v", override)
			}
			if override.HomeTeamID != "team-a" || override.AwayTeamID != "team-z" || override.ActorUserID != "admin-1" || override.Reason != "manual bracket correction" {
				t.Fatalf("unexpected override payload: %#v", override)
			}
			return domain.Tournament{ID: override.TournamentID}, nil
		},
	})

	tournament, err := service.UpdateMatchSlotOverride(context.Background(), ports.UpdateMatchSlotOverrideInput{
		TournamentID: " tournament-1 ",
		MatchID:      " semi-2 ",
		HomeTeamID:   " team-a ",
		AwayTeamID:   " team-z ",
		ActorUserID:  " admin-1 ",
		Reason:       " manual bracket correction ",
	})
	if err != nil {
		t.Fatalf("UpdateMatchSlotOverride returned error: %v", err)
	}
	if tournament.ID != "tournament-1" {
		t.Fatalf("unexpected tournament: %#v", tournament)
	}
}

func TestTournamentServiceUpdateMatchSlotOverrideErrors(t *testing.T) {
	service := NewTournamentService(tournamentRepositoryStub{
		updateSlots: func(context.Context, domain.MatchSlotOverride) (domain.Tournament, error) {
			t.Fatal("repository should not be called for invalid input")
			return domain.Tournament{}, nil
		},
	})

	cases := []ports.UpdateMatchSlotOverrideInput{
		{MatchID: "match-1", HomeTeamID: "team-a", ActorUserID: "admin-1", Reason: "manual"},
		{TournamentID: "tournament-1", HomeTeamID: "team-a", ActorUserID: "admin-1", Reason: "manual"},
		{TournamentID: "tournament-1", MatchID: "match-1", HomeTeamID: "team-a", Reason: "manual"},
		{TournamentID: "tournament-1", MatchID: "match-1", HomeTeamID: "team-a", ActorUserID: "admin-1"},
		{TournamentID: "tournament-1", MatchID: "match-1", HomeTeamID: "team-a", AwayTeamID: "team-a", ActorUserID: "admin-1", Reason: "manual"},
	}
	for _, input := range cases {
		if _, err := service.UpdateMatchSlotOverride(context.Background(), input); !errors.Is(err, domain.ErrInvalidInput) {
			t.Fatalf("UpdateMatchSlotOverride(%#v) error = %v, want ErrInvalidInput", input, err)
		}
	}
}

func TestTournamentServiceGenerateKnockoutBracket(t *testing.T) {
	var savedTournamentID string
	var savedMatches []domain.Match
	service := NewTournamentService(tournamentRepositoryStub{
		saveGeneratedBracket: func(_ context.Context, tournamentID string, matches []domain.Match, rules []domain.AdvancementRule) ([]domain.Match, []domain.AdvancementRule, error) {
			savedTournamentID = tournamentID
			savedMatches = matches
			if len(rules) != 0 {
				t.Fatalf("SaveGeneratedBracket rules = %#v, want none", rules)
			}
			return matches, rules, nil
		},
	})

	bracket, err := service.GenerateKnockoutBracket(context.Background(), ports.GenerateKnockoutBracketInput{
		TournamentID:     " tournament-1 ",
		StageID:          "round-1",
		StageName:        "Round 1",
		MatchIDPrefix:    "round-1-match",
		MatchNumberStart: 10,
		Slots: []domain.MatchSlot{
			{Type: domain.MatchSlotRankingTopN, Rank: 1, Label: "Seed #1"},
			{Type: domain.MatchSlotRankingTopN, Rank: 2, Label: "Seed #2"},
		},
	})

	if err != nil {
		t.Fatalf("GenerateKnockoutBracket returned error: %v", err)
	}
	if savedTournamentID != "tournament-1" {
		t.Fatalf("SaveGeneratedBracket tournamentID = %q, want tournament-1", savedTournamentID)
	}
	if len(savedMatches) != 1 || savedMatches[0].ID != "round-1-match-1" {
		t.Fatalf("SaveGeneratedBracket matches = %#v", savedMatches)
	}
	if len(bracket.Matches) != 1 || bracket.Matches[0].MatchNumber != 10 {
		t.Fatalf("GenerateKnockoutBracket returned unexpected bracket: %#v", bracket)
	}
}

func TestTournamentServiceGenerateKnockoutBracketWithWinnerRules(t *testing.T) {
	service := NewTournamentService(tournamentRepositoryStub{
		saveGeneratedBracket: func(_ context.Context, _ string, matches []domain.Match, rules []domain.AdvancementRule) ([]domain.Match, []domain.AdvancementRule, error) {
			if len(matches) != 1 {
				t.Fatalf("SaveGeneratedBracket matches = %#v, want one target match", matches)
			}
			if len(rules) != 2 {
				t.Fatalf("SaveGeneratedBracket rules = %#v, want two winner rules", rules)
			}
			if rules[0].SourceMatchID != "source-1" || rules[0].TargetMatchID != matches[0].ID || rules[0].TargetSlot != "home" {
				t.Fatalf("unexpected first rule: %#v", rules[0])
			}
			if rules[1].SourceMatchID != "source-2" || rules[1].TargetSlot != "away" {
				t.Fatalf("unexpected second rule: %#v", rules[1])
			}
			return matches, rules, nil
		},
	})

	bracket, err := service.GenerateKnockoutBracket(context.Background(), ports.GenerateKnockoutBracketInput{
		TournamentID:      "tournament-1",
		StageID:           "round-2",
		StageName:         "Round 2",
		MatchIDPrefix:     "round-2-match",
		MatchNumberStart:  3,
		RuleIDPrefix:      "round-1-winner",
		RulePriorityStart: 7,
		FromStageID:       "round-1",
		FromStageName:     "Round 1",
		SourceMatches:     []domain.Match{{ID: "source-1", MatchNumber: 1}, {ID: "source-2", MatchNumber: 2}},
		Slots:             []domain.MatchSlot{{Label: "Winner 1"}, {Label: "Winner 2"}},
	})

	if err != nil {
		t.Fatalf("GenerateKnockoutBracket returned error: %v", err)
	}
	if len(bracket.AdvancementRules) != 2 || bracket.AdvancementRules[0].Priority != 7 {
		t.Fatalf("GenerateKnockoutBracket returned unexpected rules: %#v", bracket.AdvancementRules)
	}
}

func TestTournamentServiceGenerateKnockoutBracketWithRankingTopNRule(t *testing.T) {
	service := NewTournamentService(tournamentRepositoryStub{
		saveGeneratedBracket: func(_ context.Context, _ string, matches []domain.Match, rules []domain.AdvancementRule) ([]domain.Match, []domain.AdvancementRule, error) {
			if len(matches) != 1 {
				t.Fatalf("SaveGeneratedBracket matches = %#v, want one target match", matches)
			}
			if len(rules) != 1 {
				t.Fatalf("SaveGeneratedBracket rules = %#v, want one ranking rule", rules)
			}
			if rules[0].ID != "league-top" || rules[0].RuleType != domain.AdvancementRuleRankingTopN || rules[0].Qualifiers != 2 {
				t.Fatalf("unexpected ranking rule: %#v", rules[0])
			}
			if rules[0].FromStageID != "league" || rules[0].ToStageID != matches[0].StageID {
				t.Fatalf("unexpected ranking rule stages: %#v", rules[0])
			}
			return matches, rules, nil
		},
	})

	bracket, err := service.GenerateKnockoutBracket(context.Background(), ports.GenerateKnockoutBracketInput{
		TournamentID:      "tournament-1",
		StageID:           "playoff",
		StageName:         "Playoff",
		MatchIDPrefix:     "playoff-match",
		MatchNumberStart:  10,
		RuleIDPrefix:      "league-top",
		RulePriorityStart: 5,
		FromStageID:       "league",
		FromStageName:     "Liga",
		Slots: []domain.MatchSlot{
			{Type: domain.MatchSlotRankingTopN, SourceID: "league-top", Rank: 1, Label: "Seed #1"},
			{Type: domain.MatchSlotRankingTopN, SourceID: "league-top", Rank: 2, Label: "Seed #2"},
		},
	})

	if err != nil {
		t.Fatalf("GenerateKnockoutBracket returned error: %v", err)
	}
	if len(bracket.AdvancementRules) != 1 || bracket.AdvancementRules[0].Priority != 5 {
		t.Fatalf("GenerateKnockoutBracket returned unexpected rules: %#v", bracket.AdvancementRules)
	}
}

func TestTournamentServiceGenerateKnockoutBracketErrors(t *testing.T) {
	service := NewTournamentService(tournamentRepositoryStub{
		saveGeneratedBracket: func(context.Context, string, []domain.Match, []domain.AdvancementRule) ([]domain.Match, []domain.AdvancementRule, error) {
			t.Fatal("SaveGeneratedBracket should not be called for invalid input")
			return nil, nil, nil
		},
	})

	if _, err := service.GenerateKnockoutBracket(context.Background(), ports.GenerateKnockoutBracketInput{}); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("GenerateKnockoutBracket blank input error = %v, want ErrInvalidInput", err)
	}

	repositoryErr := errors.New("save failed")
	service = NewTournamentService(tournamentRepositoryStub{
		saveGeneratedBracket: func(context.Context, string, []domain.Match, []domain.AdvancementRule) ([]domain.Match, []domain.AdvancementRule, error) {
			return nil, nil, repositoryErr
		},
	})
	_, err := service.GenerateKnockoutBracket(context.Background(), ports.GenerateKnockoutBracketInput{
		TournamentID:     "tournament-1",
		StageID:          "round-1",
		StageName:        "Round 1",
		MatchIDPrefix:    "round-1",
		MatchNumberStart: 1,
		Slots:            []domain.MatchSlot{{Label: "Seed #1"}, {Label: "Seed #2"}},
	})
	if !errors.Is(err, repositoryErr) {
		t.Fatalf("GenerateKnockoutBracket repository error = %v, want %v", err, repositoryErr)
	}
}
