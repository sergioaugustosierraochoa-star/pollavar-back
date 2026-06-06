package ports

import (
	"context"

	"pollavar-back/internal/core/domain"
)

type TournamentUseCase interface {
	ListTournaments(ctx context.Context) ([]domain.Tournament, error)
	GetTournament(ctx context.Context, slug string) (domain.Tournament, error)
	GenerateKnockoutBracket(ctx context.Context, input GenerateKnockoutBracketInput) (GeneratedBracket, error)
	UpdateTournamentTiebreakers(ctx context.Context, input UpdateTournamentTiebreakersInput) (domain.Tournament, error)
	UpdateMatchSlotOverride(ctx context.Context, input UpdateMatchSlotOverrideInput) (domain.Tournament, error)
}

type UpdateTournamentTiebreakersInput struct {
	TournamentID string
	Tiebreakers  []domain.AdvancementTiebreaker
}

type UpdateMatchSlotOverrideInput struct {
	TournamentID string
	MatchID      string
	HomeTeamID   string
	AwayTeamID   string
	ActorUserID  string
	Reason       string
}

type GenerateKnockoutBracketInput struct {
	TournamentID      string
	StageID           string
	StageName         string
	StageType         string
	MatchIDPrefix     string
	MatchNumberStart  int
	Slots             []domain.MatchSlot
	FromStageID       string
	FromStageName     string
	RuleIDPrefix      string
	RulePriorityStart int
	SourceMatches     []domain.Match
}

type GeneratedBracket struct {
	Matches          []domain.Match
	AdvancementRules []domain.AdvancementRule
}
