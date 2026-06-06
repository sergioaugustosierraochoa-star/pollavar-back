package usecases

import (
	"context"
	"strings"

	"pollavar-back/internal/core/domain"
	"pollavar-back/internal/core/ports"
)

type TournamentService struct {
	repository ports.TournamentRepository
}

func NewTournamentService(repository ports.TournamentRepository) TournamentService {
	return TournamentService{repository: repository}
}

func (s TournamentService) ListTournaments(ctx context.Context) ([]domain.Tournament, error) {
	return s.repository.List(ctx)
}

func (s TournamentService) GetTournament(ctx context.Context, slug string) (domain.Tournament, error) {
	normalizedSlug := strings.TrimSpace(strings.ToLower(slug))
	if normalizedSlug == "" {
		return domain.Tournament{}, domain.ErrTournamentNotFound
	}

	return s.repository.GetBySlug(ctx, normalizedSlug)
}

func (s TournamentService) GenerateKnockoutBracket(ctx context.Context, input ports.GenerateKnockoutBracketInput) (ports.GeneratedBracket, error) {
	tournamentID := strings.TrimSpace(input.TournamentID)
	if tournamentID == "" {
		return ports.GeneratedBracket{}, domain.ErrInvalidInput
	}

	matches, err := domain.GenerateKnockoutStage(domain.KnockoutStageConfig{
		TournamentID:     tournamentID,
		StageID:          input.StageID,
		StageName:        input.StageName,
		StageType:        input.StageType,
		MatchIDPrefix:    input.MatchIDPrefix,
		MatchNumberStart: input.MatchNumberStart,
		Slots:            input.Slots,
	})
	if err != nil {
		return ports.GeneratedBracket{}, err
	}

	rules := []domain.AdvancementRule(nil)
	if len(input.SourceMatches) > 0 {
		rules, err = domain.GenerateWinnerAdvancementRules(domain.WinnerAdvancementConfig{
			TournamentID:  tournamentID,
			FromStageID:   input.FromStageID,
			FromStageName: input.FromStageName,
			ToStageID:     matches[0].StageID,
			ToStageName:   matches[0].StageName,
			RuleIDPrefix:  input.RuleIDPrefix,
			SourceMatches: input.SourceMatches,
			TargetMatches: matches,
			PriorityStart: input.RulePriorityStart,
		})
		if err != nil {
			return ports.GeneratedBracket{}, err
		}
	} else if strings.TrimSpace(input.FromStageID) != "" || strings.TrimSpace(input.RuleIDPrefix) != "" {
		rules, err = domain.GenerateRankingTopNAdvancementRules(domain.RankingTopNAdvancementConfig{
			TournamentID:  tournamentID,
			FromStageID:   input.FromStageID,
			FromStageName: input.FromStageName,
			ToStageID:     matches[0].StageID,
			ToStageName:   matches[0].StageName,
			RuleIDPrefix:  input.RuleIDPrefix,
			Slots:         input.Slots,
			PriorityStart: input.RulePriorityStart,
		})
		if err != nil {
			return ports.GeneratedBracket{}, err
		}
	}

	savedMatches, savedRules, err := s.repository.SaveGeneratedBracket(ctx, tournamentID, matches, rules)
	if err != nil {
		return ports.GeneratedBracket{}, err
	}

	return ports.GeneratedBracket{Matches: savedMatches, AdvancementRules: savedRules}, nil
}

func (s TournamentService) UpdateTournamentTiebreakers(ctx context.Context, input ports.UpdateTournamentTiebreakersInput) (domain.Tournament, error) {
	tournamentID := strings.TrimSpace(input.TournamentID)
	if tournamentID == "" {
		return domain.Tournament{}, domain.ErrInvalidInput
	}

	tiebreakers, valid := domain.NormalizeAdvancementTiebreakers(input.Tiebreakers)
	if !valid {
		return domain.Tournament{}, domain.ErrInvalidInput
	}

	return s.repository.UpdateTiebreakers(ctx, tournamentID, tiebreakers)
}

func (s TournamentService) UpdateMatchSlotOverride(ctx context.Context, input ports.UpdateMatchSlotOverrideInput) (domain.Tournament, error) {
	tournamentID := strings.TrimSpace(input.TournamentID)
	matchID := strings.TrimSpace(input.MatchID)
	actorUserID := strings.TrimSpace(input.ActorUserID)
	reason := strings.TrimSpace(input.Reason)
	homeTeamID := strings.TrimSpace(input.HomeTeamID)
	awayTeamID := strings.TrimSpace(input.AwayTeamID)
	if tournamentID == "" || matchID == "" || actorUserID == "" || reason == "" {
		return domain.Tournament{}, domain.ErrInvalidInput
	}
	if homeTeamID != "" && homeTeamID == awayTeamID {
		return domain.Tournament{}, domain.ErrInvalidInput
	}

	return s.repository.UpdateMatchSlotOverride(ctx, domain.MatchSlotOverride{
		TournamentID: tournamentID,
		MatchID:      matchID,
		HomeTeamID:   homeTeamID,
		AwayTeamID:   awayTeamID,
		ActorUserID:  actorUserID,
		Reason:       reason,
	})
}
