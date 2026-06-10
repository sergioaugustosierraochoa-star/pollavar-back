package usecases

import (
	"context"
	"errors"
	"testing"
	"time"

	"pollavar-back/internal/core/domain"
	"pollavar-back/internal/core/ports"
)

func TestIsMatchPredictionClosedUsesAbsoluteInstant(t *testing.T) {
	match := domain.Match{
		ID:       "match-1",
		StartsAt: time.Date(2026, time.June, 11, 14, 0, 0, 0, time.FixedZone("Mexico City", -6*60*60)),
	}

	if isMatchPredictionClosed(match, 6, time.Date(2026, time.June, 11, 13, 59, 59, 0, time.UTC)) {
		t.Fatal("expected prediction to remain open before the absolute close instant")
	}

	if !isMatchPredictionClosed(match, 6, time.Date(2026, time.June, 11, 14, 0, 0, 0, time.UTC)) {
		t.Fatal("expected prediction to close at the same absolute instant for every timezone")
	}
}

type predictionPoolRepositoryStub struct {
	get              func(context.Context, string, string) (domain.Pool, error)
	listTiebreakers  func(context.Context, string) ([]domain.RankingTiebreaker, error)
	listManualTies   func(context.Context, string) ([]domain.RankingManualTiebreaker, error)
	listScoring      func(context.Context, string) ([]domain.ScoringRule, error)
	listOverrides    func(context.Context, string) ([]domain.PredictionSettingsOverride, error)
	replaceOverrides func(context.Context, string, []domain.PredictionSettingsOverride) ([]domain.PredictionSettingsOverride, error)
	listPayments     func(context.Context, string) ([]domain.Payment, error)
}

type predictionTournamentRepositoryStub struct {
	list  func(context.Context) ([]domain.Tournament, error)
	getID func(context.Context, string) (domain.Tournament, error)
}

func (s predictionTournamentRepositoryStub) List(ctx context.Context) ([]domain.Tournament, error) {
	if s.list == nil {
		return nil, errors.New("unexpected list tournaments")
	}
	return s.list(ctx)
}

func (s predictionTournamentRepositoryStub) GetByID(ctx context.Context, id string) (domain.Tournament, error) {
	if s.getID == nil {
		return domain.Tournament{}, errors.New("unexpected get tournament by id")
	}
	return s.getID(ctx, id)
}

func (s predictionTournamentRepositoryStub) GetBySlug(context.Context, string) (domain.Tournament, error) {
	return domain.Tournament{}, errors.New("unexpected get tournament")
}

func (s predictionTournamentRepositoryStub) SaveGeneratedBracket(context.Context, string, []domain.Match, []domain.AdvancementRule) ([]domain.Match, []domain.AdvancementRule, error) {
	return nil, nil, errors.New("unexpected save generated bracket")
}

func (s predictionTournamentRepositoryStub) UpdateTiebreakers(context.Context, string, []domain.AdvancementTiebreaker) (domain.Tournament, error) {
	return domain.Tournament{}, errors.New("unexpected update tiebreakers")
}

func (s predictionTournamentRepositoryStub) UpdateMatchSlotOverride(context.Context, domain.MatchSlotOverride) (domain.Tournament, error) {
	return domain.Tournament{}, errors.New("unexpected update match slot override")
}

func (s predictionPoolRepositoryStub) Create(context.Context, domain.Pool, domain.PoolParticipant) (domain.Pool, error) {
	return domain.Pool{}, errors.New("unexpected create")
}

func (s predictionPoolRepositoryStub) ListByUser(context.Context, string) ([]domain.Pool, error) {
	return nil, errors.New("unexpected list")
}

func (s predictionPoolRepositoryStub) GetByIDForUser(ctx context.Context, id string, userID string) (domain.Pool, error) {
	if s.get == nil {
		return domain.Pool{}, errors.New("unexpected get")
	}
	return s.get(ctx, id, userID)
}

func (s predictionPoolRepositoryStub) CreateJoinRequestByInviteCode(context.Context, string, string, time.Time) (domain.PoolJoinRequest, error) {
	return domain.PoolJoinRequest{}, errors.New("unexpected create join request")
}

func (s predictionPoolRepositoryStub) ListJoinRequests(context.Context, string) ([]domain.PoolJoinRequest, error) {
	return nil, errors.New("unexpected list join requests")
}

func (s predictionPoolRepositoryStub) ApproveJoinRequest(context.Context, string, string, string, time.Time) (domain.PoolJoinRequest, error) {
	return domain.PoolJoinRequest{}, errors.New("unexpected approve join request")
}

func (s predictionPoolRepositoryStub) RejectJoinRequest(context.Context, string, string, string, time.Time) (domain.PoolJoinRequest, error) {
	return domain.PoolJoinRequest{}, errors.New("unexpected reject join request")
}

func (s predictionPoolRepositoryStub) ListScoringRules(ctx context.Context, poolID string) ([]domain.ScoringRule, error) {
	if s.listScoring == nil {
		return nil, errors.New("unexpected list scoring rules")
	}
	return s.listScoring(ctx, poolID)
}

func (s predictionPoolRepositoryStub) ReplaceScoringRules(context.Context, string, []domain.ScoringRule) ([]domain.ScoringRule, error) {
	return nil, errors.New("unexpected replace scoring rules")
}

func (s predictionPoolRepositoryStub) UpdatePredictionSettings(context.Context, string, domain.PredictionMode, domain.MatchResultScoringMode, time.Time) error {
	return errors.New("unexpected update prediction settings")
}

func (s predictionPoolRepositoryStub) UpdateRankingTiePolicy(context.Context, string, string, time.Time) error {
	return errors.New("unexpected update ranking tie policy")
}

func (s predictionPoolRepositoryStub) UpdatePrizePoolPercentage(context.Context, string, float64, time.Time) error {
	return errors.New("unexpected update prize pool percentage")
}

func (s predictionPoolRepositoryStub) ListRankingTiebreakers(ctx context.Context, poolID string) ([]domain.RankingTiebreaker, error) {
	if s.listTiebreakers == nil {
		return nil, nil
	}
	return s.listTiebreakers(ctx, poolID)
}

func (s predictionPoolRepositoryStub) ReplaceRankingTiebreakers(context.Context, string, []domain.RankingTiebreaker) ([]domain.RankingTiebreaker, error) {
	return nil, errors.New("unexpected replace ranking tiebreakers")
}

func (s predictionPoolRepositoryStub) ListRankingManualTiebreakers(ctx context.Context, poolID string) ([]domain.RankingManualTiebreaker, error) {
	if s.listManualTies == nil {
		return nil, nil
	}
	return s.listManualTies(ctx, poolID)
}

func (s predictionPoolRepositoryStub) ReplaceRankingManualTiebreakers(context.Context, string, []domain.RankingManualTiebreaker, domain.RankingManualTiebreakerAuditLog) ([]domain.RankingManualTiebreaker, error) {
	return nil, errors.New("unexpected replace ranking manual tiebreakers")
}

func (s predictionPoolRepositoryStub) ListRankingManualTiebreakerAuditLogs(context.Context, string) ([]domain.RankingManualTiebreakerAuditLog, error) {
	return nil, errors.New("unexpected list ranking manual tiebreaker audit logs")
}

func (s predictionPoolRepositoryStub) ListPredictionSettingsOverrides(ctx context.Context, poolID string) ([]domain.PredictionSettingsOverride, error) {
	if s.listOverrides == nil {
		return nil, nil
	}
	return s.listOverrides(ctx, poolID)
}

func (s predictionPoolRepositoryStub) ReplacePredictionSettingsOverrides(ctx context.Context, poolID string, overrides []domain.PredictionSettingsOverride) ([]domain.PredictionSettingsOverride, error) {
	if s.replaceOverrides == nil {
		return nil, errors.New("unexpected replace prediction settings overrides")
	}
	return s.replaceOverrides(ctx, poolID, overrides)
}

func (s predictionPoolRepositoryStub) UpdateTheme(context.Context, string, domain.PoolTheme) error {
	return errors.New("unexpected update theme")
}

func (s predictionPoolRepositoryStub) ListPrizeRules(context.Context, string) ([]domain.PrizeRule, error) {
	return nil, errors.New("unexpected list prize rules")
}

func (s predictionPoolRepositoryStub) ReplacePrizeRules(context.Context, string, []domain.PrizeRule) ([]domain.PrizeRule, error) {
	return nil, errors.New("unexpected replace prize rules")
}

func (s predictionPoolRepositoryStub) ReplacePrizeConfiguration(context.Context, string, float64, []domain.PrizeRule, time.Time) ([]domain.PrizeRule, error) {
	return nil, errors.New("unexpected replace prize configuration")
}

func (s predictionPoolRepositoryStub) ListPayments(ctx context.Context, poolID string) ([]domain.Payment, error) {
	if s.listPayments == nil {
		return nil, errors.New("unexpected list payments")
	}
	return s.listPayments(ctx, poolID)
}

func (s predictionPoolRepositoryStub) UpsertPayment(context.Context, domain.Payment) (domain.Payment, error) {
	return domain.Payment{}, errors.New("unexpected upsert payment")
}

type predictionRepositoryStub struct {
	activity                          func(context.Context, string) (bool, error)
	getMatch                          func(context.Context, string, string) (domain.Match, error)
	matches                           func(context.Context, string) ([]domain.Match, error)
	advancementRules                  func(context.Context, string) ([]domain.AdvancementRule, error)
	officialStandings                 func(context.Context, string, string, string) ([]domain.OfficialStanding, error)
	replaceOfficialStandings          func(context.Context, string, string, string, string, []domain.OfficialStanding, string, string) ([]domain.OfficialStanding, error)
	officialStandingAuditLogs         func(context.Context, string, string, string) ([]domain.OfficialStandingAuditLog, error)
	matchResults                      func(context.Context, string) ([]domain.MatchResult, error)
	auditLogs                         func(context.Context, string, string) ([]domain.MatchResultAuditLog, error)
	poolAuditLogs                     func(context.Context, string, domain.AuditLogFilter) ([]domain.AuditLog, error)
	insertPoolAuditLog                func(context.Context, string, string, string, string) (domain.AuditLog, error)
	predictionReportRows              func(context.Context, string) ([]domain.PredictionReportRow, error)
	listBonuses                       func(context.Context, string) ([]domain.MatchUnderdogBonus, error)
	upsertBonus                       func(context.Context, domain.MatchUnderdogBonus) (domain.MatchUnderdogBonus, error)
	listGlobalTemplates               func(context.Context, string) ([]domain.GlobalPredictionTemplate, error)
	upsertGlobalTemplate              func(context.Context, domain.GlobalPredictionTemplate) (domain.GlobalPredictionTemplate, error)
	listGlobalDefs                    func(context.Context, string) ([]domain.GlobalPredictionDefinition, error)
	replaceGlobalDefs                 func(context.Context, string, []domain.GlobalPredictionDefinition) ([]domain.GlobalPredictionDefinition, error)
	upsertGlobalPrediction            func(context.Context, domain.GlobalPrediction) (domain.GlobalPrediction, error)
	listGlobalPredictions             func(context.Context, string, string) ([]domain.GlobalPrediction, error)
	listGlobalPredictionsByDefinition func(context.Context, string, string) ([]domain.GlobalPrediction, error)
	listGlobalResults                 func(context.Context, string) ([]domain.GlobalPredictionResult, error)
	listGlobalAliases                 func(context.Context, string, string) ([]domain.GlobalPredictionAlias, error)
	saveGlobalResult                  func(context.Context, string, domain.GlobalPredictionResult, string, []domain.PointEvent) (domain.GlobalPredictionResult, error)
	replaceGlobalAliases              func(context.Context, string, string, string, []domain.GlobalPredictionAlias, string, []domain.PointEvent) ([]domain.GlobalPredictionAlias, error)
	ensureSnapshot                    func(context.Context, string, string, time.Time, time.Time, string, []domain.PredictionSnapshotEntry) (domain.PredictionSnapshot, error)
	upsert                            func(context.Context, domain.Prediction) (domain.Prediction, error)
	list                              func(context.Context, string, string) ([]domain.Prediction, error)
	listByMatch                       func(context.Context, string, string) ([]domain.Prediction, error)
	pointTotals                       func(context.Context, string, string) ([]domain.PredictionPointTotal, error)
	poolTotals                        func(context.Context, string) ([]domain.UserPointTotal, error)
	pointDetails                      func(context.Context, string, string) ([]domain.PointEventDetail, error)
	saveResult                        func(context.Context, string, domain.MatchResult, string, []domain.PointEvent, string, *domain.MatchUnderdogBonus) (domain.MatchResult, error)
	upsertStanding                    func(context.Context, domain.StandingPrediction) (domain.StandingPrediction, error)
	listStandings                     func(context.Context, string, string) ([]domain.StandingPrediction, error)
	groupStandings                    func(context.Context, string, string) ([]domain.StandingPrediction, error)
}

func (s predictionRepositoryStub) HasPoolPredictionActivity(ctx context.Context, poolID string) (bool, error) {
	if s.activity == nil {
		return false, errors.New("unexpected prediction activity")
	}
	return s.activity(ctx, poolID)
}

func (s predictionRepositoryStub) GetMatch(ctx context.Context, tournamentID string, matchID string) (domain.Match, error) {
	if s.getMatch == nil {
		return domain.Match{}, errors.New("unexpected get match")
	}
	return s.getMatch(ctx, tournamentID, matchID)
}

func (s predictionRepositoryStub) ListMatches(ctx context.Context, tournamentID string) ([]domain.Match, error) {
	if s.matches == nil {
		return nil, errors.New("unexpected list matches")
	}
	return s.matches(ctx, tournamentID)
}

func (s predictionRepositoryStub) ListAdvancementRules(ctx context.Context, tournamentID string) ([]domain.AdvancementRule, error) {
	if s.advancementRules == nil {
		return []domain.AdvancementRule{}, nil
	}
	return s.advancementRules(ctx, tournamentID)
}

func (s predictionRepositoryStub) ListOfficialStandings(ctx context.Context, poolID string, stageID string, groupID string) ([]domain.OfficialStanding, error) {
	if s.officialStandings == nil {
		return nil, nil
	}
	return s.officialStandings(ctx, poolID, stageID, groupID)
}

func (s predictionRepositoryStub) ReplaceOfficialStandings(ctx context.Context, poolID string, tournamentID string, stageID string, groupID string, standings []domain.OfficialStanding, actorUserID string, reason string) ([]domain.OfficialStanding, error) {
	if s.replaceOfficialStandings == nil {
		return nil, errors.New("unexpected replace official standings")
	}
	return s.replaceOfficialStandings(ctx, poolID, tournamentID, stageID, groupID, standings, actorUserID, reason)
}

func (s predictionRepositoryStub) ListOfficialStandingAuditLogs(ctx context.Context, poolID string, stageID string, groupID string) ([]domain.OfficialStandingAuditLog, error) {
	if s.officialStandingAuditLogs == nil {
		return nil, errors.New("unexpected official standing audit logs")
	}
	return s.officialStandingAuditLogs(ctx, poolID, stageID, groupID)
}

func (s predictionRepositoryStub) ListMatchResults(ctx context.Context, poolID string) ([]domain.MatchResult, error) {
	if s.matchResults == nil {
		return []domain.MatchResult{}, nil
	}
	return s.matchResults(ctx, poolID)
}

func (s predictionRepositoryStub) ListMatchResultAuditLogs(ctx context.Context, poolID string, matchID string) ([]domain.MatchResultAuditLog, error) {
	if s.auditLogs == nil {
		return []domain.MatchResultAuditLog{}, nil
	}
	return s.auditLogs(ctx, poolID, matchID)
}

func (s predictionRepositoryStub) ListAuditLogs(ctx context.Context, poolID string, filter domain.AuditLogFilter) ([]domain.AuditLog, error) {
	if s.poolAuditLogs == nil {
		return []domain.AuditLog{}, nil
	}
	return s.poolAuditLogs(ctx, poolID, filter)
}

func (s predictionRepositoryStub) InsertPoolAuditLog(ctx context.Context, poolID string, actorUserID string, action string, metadata string) (domain.AuditLog, error) {
	if s.insertPoolAuditLog == nil {
		return domain.AuditLog{}, errors.New("unexpected insert pool audit log")
	}
	return s.insertPoolAuditLog(ctx, poolID, actorUserID, action, metadata)
}

func (s predictionRepositoryStub) ListPredictionReportRows(ctx context.Context, poolID string) ([]domain.PredictionReportRow, error) {
	if s.predictionReportRows == nil {
		return []domain.PredictionReportRow{}, nil
	}
	return s.predictionReportRows(ctx, poolID)
}

func (s predictionRepositoryStub) ListMatchUnderdogBonuses(ctx context.Context, poolID string) ([]domain.MatchUnderdogBonus, error) {
	if s.listBonuses == nil {
		return []domain.MatchUnderdogBonus{}, nil
	}
	return s.listBonuses(ctx, poolID)
}

func (s predictionRepositoryStub) UpsertMatchUnderdogBonus(ctx context.Context, bonus domain.MatchUnderdogBonus) (domain.MatchUnderdogBonus, error) {
	if s.upsertBonus == nil {
		return domain.MatchUnderdogBonus{}, errors.New("unexpected upsert match underdog bonus")
	}
	return s.upsertBonus(ctx, bonus)
}

func (s predictionRepositoryStub) ListGlobalPredictionTemplates(ctx context.Context, poolID string) ([]domain.GlobalPredictionTemplate, error) {
	if s.listGlobalTemplates == nil {
		return []domain.GlobalPredictionTemplate{}, nil
	}
	return s.listGlobalTemplates(ctx, poolID)
}

func (s predictionRepositoryStub) UpsertGlobalPredictionTemplate(ctx context.Context, template domain.GlobalPredictionTemplate) (domain.GlobalPredictionTemplate, error) {
	if s.upsertGlobalTemplate == nil {
		return domain.GlobalPredictionTemplate{}, errors.New("unexpected upsert global prediction template")
	}
	return s.upsertGlobalTemplate(ctx, template)
}

func (s predictionRepositoryStub) ListGlobalPredictionDefinitions(ctx context.Context, poolID string) ([]domain.GlobalPredictionDefinition, error) {
	if s.listGlobalDefs == nil {
		return []domain.GlobalPredictionDefinition{}, nil
	}
	return s.listGlobalDefs(ctx, poolID)
}

func (s predictionRepositoryStub) ReplaceGlobalPredictionDefinitions(ctx context.Context, poolID string, definitions []domain.GlobalPredictionDefinition) ([]domain.GlobalPredictionDefinition, error) {
	if s.replaceGlobalDefs == nil {
		return nil, errors.New("unexpected replace global prediction definitions")
	}
	return s.replaceGlobalDefs(ctx, poolID, definitions)
}

func (s predictionRepositoryStub) UpsertGlobalPrediction(ctx context.Context, prediction domain.GlobalPrediction) (domain.GlobalPrediction, error) {
	if s.upsertGlobalPrediction == nil {
		return domain.GlobalPrediction{}, errors.New("unexpected upsert global prediction")
	}
	return s.upsertGlobalPrediction(ctx, prediction)
}

func (s predictionRepositoryStub) ListGlobalPredictionsByPoolUser(ctx context.Context, poolID string, userID string) ([]domain.GlobalPrediction, error) {
	if s.listGlobalPredictions == nil {
		return []domain.GlobalPrediction{}, nil
	}
	return s.listGlobalPredictions(ctx, poolID, userID)
}

func (s predictionRepositoryStub) ListGlobalPredictionsByPoolDefinition(ctx context.Context, poolID string, definitionID string) ([]domain.GlobalPrediction, error) {
	if s.listGlobalPredictionsByDefinition == nil {
		return []domain.GlobalPrediction{}, nil
	}
	return s.listGlobalPredictionsByDefinition(ctx, poolID, definitionID)
}

func (s predictionRepositoryStub) ListGlobalPredictionResults(ctx context.Context, poolID string) ([]domain.GlobalPredictionResult, error) {
	if s.listGlobalResults == nil {
		return []domain.GlobalPredictionResult{}, nil
	}
	return s.listGlobalResults(ctx, poolID)
}

func (s predictionRepositoryStub) ListGlobalPredictionAliases(ctx context.Context, poolID string, definitionID string) ([]domain.GlobalPredictionAlias, error) {
	if s.listGlobalAliases == nil {
		return []domain.GlobalPredictionAlias{}, nil
	}
	return s.listGlobalAliases(ctx, poolID, definitionID)
}

func (s predictionRepositoryStub) SaveGlobalPredictionResultWithPointEvents(ctx context.Context, poolID string, result domain.GlobalPredictionResult, recordedBy string, events []domain.PointEvent) (domain.GlobalPredictionResult, error) {
	if s.saveGlobalResult == nil {
		return domain.GlobalPredictionResult{}, errors.New("unexpected save global prediction result")
	}
	return s.saveGlobalResult(ctx, poolID, result, recordedBy, events)
}

func (s predictionRepositoryStub) ReplaceGlobalPredictionAliasesWithPointEvents(ctx context.Context, poolID string, definitionID string, targetKey string, aliases []domain.GlobalPredictionAlias, recordedBy string, events []domain.PointEvent) ([]domain.GlobalPredictionAlias, error) {
	if s.replaceGlobalAliases == nil {
		return aliases, nil
	}
	return s.replaceGlobalAliases(ctx, poolID, definitionID, targetKey, aliases, recordedBy, events)
}

func (s predictionRepositoryStub) EnsurePredictionSnapshot(ctx context.Context, poolID string, matchID string, closesAt time.Time, generatedAt time.Time, checksum string, entries []domain.PredictionSnapshotEntry) (domain.PredictionSnapshot, error) {
	if s.ensureSnapshot == nil {
		return domain.PredictionSnapshot{PoolID: poolID, MatchID: matchID, GeneratedAt: generatedAt, RowCount: len(entries), Checksum: checksum, Entries: entries}, nil
	}
	return s.ensureSnapshot(ctx, poolID, matchID, closesAt, generatedAt, checksum, entries)
}

func (s predictionRepositoryStub) Upsert(ctx context.Context, prediction domain.Prediction) (domain.Prediction, error) {
	if s.upsert == nil {
		return domain.Prediction{}, errors.New("unexpected upsert")
	}
	return s.upsert(ctx, prediction)
}

func (s predictionRepositoryStub) ListByPoolUser(ctx context.Context, poolID string, userID string) ([]domain.Prediction, error) {
	if s.list == nil {
		return nil, errors.New("unexpected list")
	}
	return s.list(ctx, poolID, userID)
}

func (s predictionRepositoryStub) ListByPoolMatch(ctx context.Context, poolID string, matchID string) ([]domain.Prediction, error) {
	if s.listByMatch == nil {
		return nil, errors.New("unexpected list by pool match")
	}
	return s.listByMatch(ctx, poolID, matchID)
}

func (s predictionRepositoryStub) ListPointTotalsByPoolUser(ctx context.Context, poolID string, userID string) ([]domain.PredictionPointTotal, error) {
	if s.pointTotals == nil {
		return []domain.PredictionPointTotal{}, nil
	}
	return s.pointTotals(ctx, poolID, userID)
}

func (s predictionRepositoryStub) ListPointTotalsByPool(ctx context.Context, poolID string) ([]domain.UserPointTotal, error) {
	if s.poolTotals == nil {
		return []domain.UserPointTotal{}, nil
	}
	return s.poolTotals(ctx, poolID)
}

func (s predictionRepositoryStub) ListPointEventDetailsByPoolUser(ctx context.Context, poolID string, userID string) ([]domain.PointEventDetail, error) {
	if s.pointDetails == nil {
		return []domain.PointEventDetail{}, nil
	}
	return s.pointDetails(ctx, poolID, userID)
}

func (s predictionRepositoryStub) SaveMatchResultWithPointEvents(ctx context.Context, poolID string, result domain.MatchResult, recordedBy string, events []domain.PointEvent, standingGroupID string, underdogBonus *domain.MatchUnderdogBonus) (domain.MatchResult, error) {
	if s.saveResult == nil {
		return domain.MatchResult{}, errors.New("unexpected save match result")
	}
	return s.saveResult(ctx, poolID, result, recordedBy, events, standingGroupID, underdogBonus)
}

func (s predictionRepositoryStub) UpsertStanding(ctx context.Context, prediction domain.StandingPrediction) (domain.StandingPrediction, error) {
	if s.upsertStanding == nil {
		return domain.StandingPrediction{}, errors.New("unexpected upsert standing")
	}
	return s.upsertStanding(ctx, prediction)
}

func (s predictionRepositoryStub) ListStandingsByPoolUser(ctx context.Context, poolID string, userID string) ([]domain.StandingPrediction, error) {
	if s.listStandings == nil {
		return nil, errors.New("unexpected list standings")
	}
	return s.listStandings(ctx, poolID, userID)
}

func (s predictionRepositoryStub) ListStandingsByPoolGroup(ctx context.Context, poolID string, groupID string) ([]domain.StandingPrediction, error) {
	if s.groupStandings == nil {
		return []domain.StandingPrediction{}, nil
	}
	return s.groupStandings(ctx, poolID, groupID)
}

func TestPredictionServiceSaveMatchPrediction(t *testing.T) {
	now := time.Date(2026, time.June, 11, 12, 0, 0, 0, time.UTC)
	matchStartsAt := time.Date(2026, time.June, 11, 19, 0, 0, 0, time.UTC)
	var gotPrediction domain.Prediction
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			if id != "pool-id" || userID != "user-id" {
				t.Fatalf("GetByIDForUser = %q/%q, want pool-id/user-id", id, userID)
			}
			return domain.Pool{ID: id, TournamentID: "tournament-id", PredictionCloseHoursBefore: 6}, nil
		},
	}, predictionRepositoryStub{
		getMatch: func(_ context.Context, tournamentID string, matchID string) (domain.Match, error) {
			if tournamentID != "tournament-id" || matchID != "match-id" {
				t.Fatalf("GetMatch = %q/%q, want tournament-id/match-id", tournamentID, matchID)
			}
			return domain.Match{ID: matchID, TournamentID: tournamentID, StartsAt: matchStartsAt}, nil
		},
		upsert: func(_ context.Context, prediction domain.Prediction) (domain.Prediction, error) {
			gotPrediction = prediction
			prediction.ID = "prediction-id"
			return prediction, nil
		},
	})
	service.now = func() time.Time { return now }

	prediction, err := service.SaveMatchPrediction(context.Background(), ports.SaveMatchPredictionInput{
		PoolID:    " pool-id ",
		UserID:    " user-id ",
		MatchID:   " match-id ",
		HomeScore: 2,
		AwayScore: 1,
	})
	if err != nil {
		t.Fatalf("SaveMatchPrediction returned error: %v", err)
	}

	if prediction.ID != "prediction-id" || !prediction.HasScore || prediction.HomeScore != 2 || prediction.AwayScore != 1 || prediction.Outcome != domain.MatchOutcomeHome {
		t.Fatalf("unexpected prediction: %#v", prediction)
	}
	if gotPrediction.PoolID != "pool-id" || gotPrediction.UserID != "user-id" || gotPrediction.MatchID != "match-id" {
		t.Fatalf("upsert prediction not normalized: %#v", gotPrediction)
	}
	if !gotPrediction.CreatedAt.Equal(now) || !gotPrediction.UpdatedAt.Equal(now) {
		t.Fatalf("upsert timestamps = %v/%v, want %v", gotPrediction.CreatedAt, gotPrediction.UpdatedAt, now)
	}
}

func TestPredictionServiceSaveMatchPredictionSupportsOutcomeMode(t *testing.T) {
	now := time.Date(2026, time.June, 11, 12, 0, 0, 0, time.UTC)
	matchStartsAt := time.Date(2026, time.June, 11, 19, 0, 0, 0, time.UTC)
	var gotPrediction domain.Prediction
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(context.Context, string, string) (domain.Pool, error) {
			return domain.Pool{
				ID:                         "pool-id",
				TournamentID:               "tournament-id",
				PredictionCloseHoursBefore: 6,
				PredictionMode:             domain.PredictionModeOutcome,
			}, nil
		},
	}, predictionRepositoryStub{
		getMatch: func(context.Context, string, string) (domain.Match, error) {
			return domain.Match{ID: "match-id", TournamentID: "tournament-id", StartsAt: matchStartsAt}, nil
		},
		upsert: func(_ context.Context, prediction domain.Prediction) (domain.Prediction, error) {
			gotPrediction = prediction
			prediction.ID = "prediction-id"
			return prediction, nil
		},
	})
	service.now = func() time.Time { return now }

	prediction, err := service.SaveMatchPrediction(context.Background(), ports.SaveMatchPredictionInput{
		PoolID:  "pool-id",
		UserID:  "user-id",
		MatchID: "match-id",
		Outcome: "away",
	})
	if err != nil {
		t.Fatalf("SaveMatchPrediction returned error: %v", err)
	}

	if prediction.ID != "prediction-id" || prediction.HasScore || prediction.Outcome != domain.MatchOutcomeAway {
		t.Fatalf("unexpected outcome-only prediction: %#v", prediction)
	}
	if gotPrediction.HomeScore != 0 || gotPrediction.AwayScore != 0 {
		t.Fatalf("outcome-only prediction should not persist scores in domain: %#v", gotPrediction)
	}
}

func TestPredictionServiceSaveMatchPredictionUsesMatchPredictionModeOverride(t *testing.T) {
	now := time.Date(2026, time.June, 11, 12, 0, 0, 0, time.UTC)
	matchStartsAt := time.Date(2026, time.June, 11, 19, 0, 0, 0, time.UTC)
	outcomeMode := domain.PredictionModeOutcome
	var gotPrediction domain.Prediction
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(context.Context, string, string) (domain.Pool, error) {
			return domain.Pool{
				ID:                         "pool-id",
				TournamentID:               "tournament-id",
				PredictionCloseHoursBefore: 6,
				PredictionMode:             domain.PredictionModeScore,
			}, nil
		},
		listOverrides: func(context.Context, string) ([]domain.PredictionSettingsOverride, error) {
			return []domain.PredictionSettingsOverride{{
				PoolID:         "pool-id",
				ScopeType:      domain.PredictionSettingsOverrideScopeMatch,
				MatchID:        "match-id",
				PredictionMode: &outcomeMode,
			}}, nil
		},
	}, predictionRepositoryStub{
		getMatch: func(context.Context, string, string) (domain.Match, error) {
			return domain.Match{ID: "match-id", TournamentID: "tournament-id", StartsAt: matchStartsAt}, nil
		},
		upsert: func(_ context.Context, prediction domain.Prediction) (domain.Prediction, error) {
			gotPrediction = prediction
			prediction.ID = "prediction-id"
			return prediction, nil
		},
	})
	service.now = func() time.Time { return now }

	prediction, err := service.SaveMatchPrediction(context.Background(), ports.SaveMatchPredictionInput{
		PoolID:  "pool-id",
		UserID:  "user-id",
		MatchID: "match-id",
		Outcome: "draw",
	})
	if err != nil {
		t.Fatalf("SaveMatchPrediction returned error: %v", err)
	}

	if prediction.ID != "prediction-id" || prediction.HasScore || prediction.Outcome != domain.MatchOutcomeDraw {
		t.Fatalf("unexpected prediction with match override: %#v", prediction)
	}
	if gotPrediction.PoolID != "pool-id" || gotPrediction.MatchID != "match-id" {
		t.Fatalf("upsert prediction = %#v", gotPrediction)
	}
}

func TestPredictionServiceSaveMatchPredictionRejectsInvalidInput(t *testing.T) {
	service := NewPredictionService(predictionPoolRepositoryStub{}, predictionRepositoryStub{})

	tests := []ports.SaveMatchPredictionInput{
		{},
		{PoolID: "pool-id", UserID: "user-id", MatchID: "match-id", HomeScore: -1},
		{PoolID: "pool-id", UserID: "user-id", MatchID: "match-id", AwayScore: -1},
		{PoolID: "pool-id", UserID: "user-id", MatchID: "match-id", Outcome: "   "},
	}

	for _, input := range tests {
		_, err := service.SaveMatchPrediction(context.Background(), input)
		if !errors.Is(err, domain.ErrInvalidInput) {
			t.Fatalf("SaveMatchPrediction(%#v) error = %v, want ErrInvalidInput", input, err)
		}
	}
}

func TestPredictionServiceSaveMatchPredictionRejectsClosedMatch(t *testing.T) {
	closesAt := time.Date(2026, time.June, 11, 13, 0, 0, 0, time.UTC)
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(context.Context, string, string) (domain.Pool, error) {
			return domain.Pool{ID: "pool-id", TournamentID: "tournament-id", PredictionCloseHoursBefore: 6}, nil
		},
	}, predictionRepositoryStub{
		getMatch: func(context.Context, string, string) (domain.Match, error) {
			return domain.Match{ID: "match-id", StartsAt: closesAt.Add(6 * time.Hour)}, nil
		},
	})
	service.now = func() time.Time { return closesAt }

	_, err := service.SaveMatchPrediction(context.Background(), ports.SaveMatchPredictionInput{
		PoolID:    "pool-id",
		UserID:    "user-id",
		MatchID:   "match-id",
		HomeScore: 1,
		AwayScore: 1,
	})
	if !errors.Is(err, domain.ErrPredictionClosed) {
		t.Fatalf("err = %v, want ErrPredictionClosed", err)
	}
}

func TestPredictionServiceSaveMatchPredictionPropagatesErrors(t *testing.T) {
	repositoryErr := errors.New("repository failed")
	tests := []struct {
		name        string
		pools       ports.PoolRepository
		predictions ports.PredictionRepository
		wantErr     error
	}{
		{
			name: "pool error",
			pools: predictionPoolRepositoryStub{get: func(context.Context, string, string) (domain.Pool, error) {
				return domain.Pool{}, domain.ErrPoolNotFound
			}},
			predictions: predictionRepositoryStub{},
			wantErr:     domain.ErrPoolNotFound,
		},
		{
			name: "match error",
			pools: predictionPoolRepositoryStub{get: func(context.Context, string, string) (domain.Pool, error) {
				return domain.Pool{ID: "pool-id", TournamentID: "tournament-id"}, nil
			}},
			predictions: predictionRepositoryStub{getMatch: func(context.Context, string, string) (domain.Match, error) {
				return domain.Match{}, domain.ErrMatchNotFound
			}},
			wantErr: domain.ErrMatchNotFound,
		},
		{
			name: "negative closure rule",
			pools: predictionPoolRepositoryStub{get: func(context.Context, string, string) (domain.Pool, error) {
				return domain.Pool{ID: "pool-id", TournamentID: "tournament-id", PredictionCloseHoursBefore: -1}, nil
			}},
			predictions: predictionRepositoryStub{},
			wantErr:     domain.ErrInvalidInput,
		},
		{
			name: "closure rule too large",
			pools: predictionPoolRepositoryStub{get: func(context.Context, string, string) (domain.Pool, error) {
				return domain.Pool{ID: "pool-id", TournamentID: "tournament-id", PredictionCloseHoursBefore: domain.MaxPredictionCloseHoursBefore + 1}, nil
			}},
			predictions: predictionRepositoryStub{},
			wantErr:     domain.ErrInvalidInput,
		},
		{
			name: "zero match start",
			pools: predictionPoolRepositoryStub{get: func(context.Context, string, string) (domain.Pool, error) {
				return domain.Pool{ID: "pool-id", TournamentID: "tournament-id"}, nil
			}},
			predictions: predictionRepositoryStub{getMatch: func(context.Context, string, string) (domain.Match, error) {
				return domain.Match{ID: "match-id"}, nil
			}},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "upsert error",
			pools: predictionPoolRepositoryStub{get: func(context.Context, string, string) (domain.Pool, error) {
				return domain.Pool{ID: "pool-id", TournamentID: "tournament-id"}, nil
			}},
			predictions: predictionRepositoryStub{
				getMatch: func(context.Context, string, string) (domain.Match, error) {
					return domain.Match{ID: "match-id", StartsAt: time.Date(2026, time.June, 11, 19, 0, 0, 0, time.UTC)}, nil
				},
				upsert: func(context.Context, domain.Prediction) (domain.Prediction, error) {
					return domain.Prediction{}, repositoryErr
				},
			},
			wantErr: repositoryErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewPredictionService(tt.pools, tt.predictions)
			service.now = func() time.Time { return time.Date(2026, time.June, 11, 1, 0, 0, 0, time.UTC) }

			_, err := service.SaveMatchPrediction(context.Background(), ports.SaveMatchPredictionInput{
				PoolID:    "pool-id",
				UserID:    "user-id",
				MatchID:   "match-id",
				HomeScore: 1,
				AwayScore: 0,
			})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestPredictionServiceSaveMatchUnderdogBonus(t *testing.T) {
	now := time.Date(2026, time.June, 11, 12, 0, 0, 0, time.UTC)
	matchStartsAt := time.Date(2026, time.June, 11, 19, 0, 0, 0, time.UTC)
	homeProbability := 70.5
	drawProbability := 20.0
	awayProbability := 9.5
	var gotBonus domain.MatchUnderdogBonus
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			if id != "pool-id" || userID != "admin-id" {
				t.Fatalf("GetByIDForUser = %q/%q, want pool-id/admin-id", id, userID)
			}
			return domain.Pool{
				ID:                         id,
				TournamentID:               "tournament-id",
				CurrentUserRole:            domain.PoolParticipantRoleAdmin,
				PredictionCloseHoursBefore: 6,
			}, nil
		},
	}, predictionRepositoryStub{
		getMatch: func(_ context.Context, tournamentID string, matchID string) (domain.Match, error) {
			if tournamentID != "tournament-id" || matchID != "match-id" {
				t.Fatalf("GetMatch = %q/%q, want tournament-id/match-id", tournamentID, matchID)
			}
			return domain.Match{ID: matchID, TournamentID: tournamentID, StartsAt: matchStartsAt}, nil
		},
		upsertBonus: func(_ context.Context, bonus domain.MatchUnderdogBonus) (domain.MatchUnderdogBonus, error) {
			gotBonus = bonus
			bonus.ID = "bonus-id"
			return bonus, nil
		},
	})
	service.now = func() time.Time { return now }

	bonus, err := service.SaveMatchUnderdogBonus(context.Background(), ports.SaveMatchUnderdogBonusInput{
		PoolID:          " pool-id ",
		UserID:          " admin-id ",
		MatchID:         " match-id ",
		Enabled:         true,
		Outcome:         " away ",
		HomeProbability: &homeProbability,
		DrawProbability: &drawProbability,
		AwayProbability: &awayProbability,
	})
	if err != nil {
		t.Fatalf("SaveMatchUnderdogBonus returned error: %v", err)
	}

	if bonus.ID != "bonus-id" || !bonus.Enabled || bonus.Outcome != domain.MatchOutcomeAway || bonus.Source != "manual" {
		t.Fatalf("unexpected bonus: %#v", bonus)
	}
	if gotBonus.PoolID != "pool-id" || gotBonus.MatchID != "match-id" {
		t.Fatalf("upsert bonus not normalized: %#v", gotBonus)
	}
	if !gotBonus.CreatedAt.Equal(now) || !gotBonus.UpdatedAt.Equal(now) {
		t.Fatalf("upsert timestamps = %v/%v, want %v", gotBonus.CreatedAt, gotBonus.UpdatedAt, now)
	}
	if gotBonus.HomeProbability == nil || gotBonus.DrawProbability == nil || gotBonus.AwayProbability == nil ||
		*gotBonus.HomeProbability != homeProbability ||
		*gotBonus.DrawProbability != drawProbability ||
		*gotBonus.AwayProbability != awayProbability {
		t.Fatalf("upsert probabilities = %#v", gotBonus)
	}
	if gotBonus.HomeProbability == &homeProbability || gotBonus.DrawProbability == &drawProbability || gotBonus.AwayProbability == &awayProbability {
		t.Fatalf("upsert probabilities should be cloned, got %#v", gotBonus)
	}
}

func TestPredictionServiceSaveMatchUnderdogBonusErrors(t *testing.T) {
	repositoryErr := errors.New("repository failed")
	now := time.Date(2026, time.June, 11, 12, 0, 0, 0, time.UTC)
	matchStartsAt := time.Date(2026, time.June, 11, 19, 0, 0, 0, time.UTC)
	invalidProbability := 101.0
	adminPool := predictionPoolRepositoryStub{
		get: func(context.Context, string, string) (domain.Pool, error) {
			return domain.Pool{
				ID:                         "pool-id",
				TournamentID:               "tournament-id",
				CurrentUserRole:            domain.PoolParticipantRoleAdmin,
				PredictionCloseHoursBefore: 6,
			}, nil
		},
	}
	openMatch := predictionRepositoryStub{
		getMatch: func(context.Context, string, string) (domain.Match, error) {
			return domain.Match{ID: "match-id", TournamentID: "tournament-id", StartsAt: matchStartsAt}, nil
		},
	}
	validInput := ports.SaveMatchUnderdogBonusInput{
		PoolID:  "pool-id",
		UserID:  "admin-id",
		MatchID: "match-id",
		Enabled: true,
		Outcome: string(domain.MatchOutcomeAway),
	}
	tests := []struct {
		name        string
		input       ports.SaveMatchUnderdogBonusInput
		pools       ports.PoolRepository
		predictions ports.PredictionRepository
		now         time.Time
		wantErr     error
	}{
		{
			name:    "missing user",
			input:   ports.SaveMatchUnderdogBonusInput{PoolID: "pool-id", MatchID: "match-id"},
			wantErr: domain.ErrUnauthorized,
		},
		{
			name:    "missing match",
			input:   ports.SaveMatchUnderdogBonusInput{PoolID: "pool-id", UserID: "admin-id"},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name:  "pool error",
			input: validInput,
			pools: predictionPoolRepositoryStub{get: func(context.Context, string, string) (domain.Pool, error) {
				return domain.Pool{}, domain.ErrPoolNotFound
			}},
			predictions: predictionRepositoryStub{},
			wantErr:     domain.ErrPoolNotFound,
		},
		{
			name:  "not admin",
			input: validInput,
			pools: predictionPoolRepositoryStub{get: func(context.Context, string, string) (domain.Pool, error) {
				return domain.Pool{ID: "pool-id", TournamentID: "tournament-id", CurrentUserRole: domain.PoolParticipantRoleParticipant}, nil
			}},
			predictions: predictionRepositoryStub{},
			wantErr:     domain.ErrForbidden,
		},
		{
			name:  "invalid closure rule",
			input: validInput,
			pools: predictionPoolRepositoryStub{get: func(context.Context, string, string) (domain.Pool, error) {
				return domain.Pool{
					ID:                         "pool-id",
					TournamentID:               "tournament-id",
					CurrentUserRole:            domain.PoolParticipantRoleAdmin,
					PredictionCloseHoursBefore: -1,
				}, nil
			}},
			predictions: predictionRepositoryStub{},
			wantErr:     domain.ErrInvalidInput,
		},
		{
			name:  "match error",
			input: validInput,
			pools: adminPool,
			predictions: predictionRepositoryStub{getMatch: func(context.Context, string, string) (domain.Match, error) {
				return domain.Match{}, domain.ErrMatchNotFound
			}},
			wantErr: domain.ErrMatchNotFound,
		},
		{
			name:  "zero match start",
			input: validInput,
			pools: adminPool,
			predictions: predictionRepositoryStub{getMatch: func(context.Context, string, string) (domain.Match, error) {
				return domain.Match{ID: "match-id", TournamentID: "tournament-id"}, nil
			}},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name:  "closed match",
			input: validInput,
			pools: adminPool,
			predictions: predictionRepositoryStub{getMatch: func(context.Context, string, string) (domain.Match, error) {
				return domain.Match{ID: "match-id", TournamentID: "tournament-id", StartsAt: now.Add(6 * time.Hour)}, nil
			}},
			wantErr: domain.ErrPredictionClosed,
		},
		{
			name:        "invalid outcome",
			input:       ports.SaveMatchUnderdogBonusInput{PoolID: "pool-id", UserID: "admin-id", MatchID: "match-id", Enabled: true, Outcome: "neutral"},
			pools:       adminPool,
			predictions: openMatch,
			wantErr:     domain.ErrInvalidInput,
		},
		{
			name:        "probability out of range",
			input:       ports.SaveMatchUnderdogBonusInput{PoolID: "pool-id", UserID: "admin-id", MatchID: "match-id", Enabled: true, Outcome: string(domain.MatchOutcomeAway), HomeProbability: &invalidProbability},
			pools:       adminPool,
			predictions: openMatch,
			wantErr:     domain.ErrInvalidInput,
		},
		{
			name:  "upsert error",
			input: validInput,
			pools: adminPool,
			predictions: predictionRepositoryStub{
				getMatch: openMatch.getMatch,
				upsertBonus: func(context.Context, domain.MatchUnderdogBonus) (domain.MatchUnderdogBonus, error) {
					return domain.MatchUnderdogBonus{}, repositoryErr
				},
			},
			wantErr: repositoryErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewPredictionService(tt.pools, tt.predictions)
			currentTime := tt.now
			if currentTime.IsZero() {
				currentTime = now
			}
			service.now = func() time.Time { return currentTime }

			_, err := service.SaveMatchUnderdogBonus(context.Background(), tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestPredictionServiceListEffectiveMatchPredictionSettingsAppliesStageAndMatchOverrides(t *testing.T) {
	stageMode := domain.PredictionModeOutcome
	matchMode := domain.PredictionModeScore
	stageUnderdogEnabled := true
	stageUnderdogPoints := 4
	matchUnderdogPoints := 6
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(context.Context, string, string) (domain.Pool, error) {
			return domain.Pool{
				ID:                         "pool-id",
				TournamentID:               "tournament-id",
				PredictionMode:             domain.PredictionModeScoreWithOutcome,
				MatchResultScoringMode:     domain.MatchResultScoringModeExclusive,
				PredictionCloseHoursBefore: 6,
			}, nil
		},
		listScoring: func(context.Context, string) ([]domain.ScoringRule, error) {
			return []domain.ScoringRule{{Code: domain.ScoringRuleUnderdogBonus, Points: 2, Enabled: false}}, nil
		},
		listOverrides: func(context.Context, string) ([]domain.PredictionSettingsOverride, error) {
			return []domain.PredictionSettingsOverride{
				{
					PoolID:               "pool-id",
					ScopeType:            domain.PredictionSettingsOverrideScopeStage,
					StageID:              "stage-group",
					PredictionMode:       &stageMode,
					UnderdogBonusEnabled: &stageUnderdogEnabled,
					UnderdogBonusPoints:  &stageUnderdogPoints,
				},
				{
					PoolID:              "pool-id",
					ScopeType:           domain.PredictionSettingsOverrideScopeMatch,
					MatchID:             "match-1",
					PredictionMode:      &matchMode,
					UnderdogBonusPoints: &matchUnderdogPoints,
				},
			}, nil
		},
	}, predictionRepositoryStub{
		matches: func(context.Context, string) ([]domain.Match, error) {
			return []domain.Match{
				{ID: "match-2", StageID: "stage-group", MatchNumber: 2},
				{ID: "match-1", StageID: "stage-group", MatchNumber: 1},
			}, nil
		},
	})

	settings, err := service.ListEffectiveMatchPredictionSettings(context.Background(), " pool-id ", " user-id ")
	if err != nil {
		t.Fatalf("ListEffectiveMatchPredictionSettings returned error: %v", err)
	}
	if len(settings) != 2 {
		t.Fatalf("settings length = %d, want 2", len(settings))
	}
	if settings[0].MatchID != "match-1" || settings[0].PredictionMode != domain.PredictionModeScore || settings[0].PredictionModeSource != domain.PredictionSettingsSourceMatch {
		t.Fatalf("first settings = %#v, want match override", settings[0])
	}
	if !settings[0].UnderdogBonusEnabled || settings[0].UnderdogBonusEnabledSource != domain.PredictionSettingsSourceStage || settings[0].UnderdogBonusPoints != 6 || settings[0].UnderdogBonusPointsSource != domain.PredictionSettingsSourceMatch {
		t.Fatalf("first underdog settings = %#v, want stage enabled and match points", settings[0])
	}
	if settings[1].MatchID != "match-2" || settings[1].PredictionMode != domain.PredictionModeOutcome || settings[1].PredictionModeSource != domain.PredictionSettingsSourceStage {
		t.Fatalf("second settings = %#v, want stage override", settings[1])
	}
	if settings[1].UnderdogBonusPoints != 4 || settings[1].UnderdogBonusPointsSource != domain.PredictionSettingsSourceStage {
		t.Fatalf("second underdog settings = %#v, want stage points", settings[1])
	}
}

func TestPredictionServiceUpdatePredictionSettingsOverridesPersistsNormalizedOverrides(t *testing.T) {
	now := time.Date(2026, time.June, 1, 12, 0, 0, 0, time.UTC)
	predictionMode := "outcome"
	scoringMode := "cumulative"
	underdogEnabled := true
	underdogPoints := 5
	var replaced []domain.PredictionSettingsOverride
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(context.Context, string, string) (domain.Pool, error) {
			return domain.Pool{
				ID:                         "pool-id",
				TournamentID:               "tournament-id",
				CurrentUserRole:            domain.PoolParticipantRoleAdmin,
				PredictionCloseHoursBefore: 6,
			}, nil
		},
		replaceOverrides: func(_ context.Context, poolID string, overrides []domain.PredictionSettingsOverride) ([]domain.PredictionSettingsOverride, error) {
			if poolID != "pool-id" {
				t.Fatalf("ReplacePredictionSettingsOverrides pool = %q, want pool-id", poolID)
			}
			replaced = overrides
			return overrides, nil
		},
	}, predictionRepositoryStub{
		activity: func(context.Context, string) (bool, error) {
			return false, nil
		},
		matches: func(context.Context, string) ([]domain.Match, error) {
			return []domain.Match{{ID: "match-id", StageID: "stage-id", StartsAt: now.Add(48 * time.Hour)}}, nil
		},
	})
	service.now = func() time.Time { return now }

	overrides, err := service.UpdatePredictionSettingsOverrides(context.Background(), ports.UpdatePredictionSettingsOverridesInput{
		PoolID: " pool-id ",
		UserID: " admin-id ",
		Overrides: []ports.PredictionSettingsOverrideInput{{
			ScopeType:              "stage",
			StageID:                " stage-id ",
			PredictionMode:         &predictionMode,
			MatchResultScoringMode: &scoringMode,
			UnderdogBonusEnabled:   &underdogEnabled,
			UnderdogBonusPoints:    &underdogPoints,
		}},
	})
	if err != nil {
		t.Fatalf("UpdatePredictionSettingsOverrides returned error: %v", err)
	}
	if len(overrides) != 1 || len(replaced) != 1 {
		t.Fatalf("overrides = %#v replaced = %#v, want one", overrides, replaced)
	}
	if replaced[0].ScopeType != domain.PredictionSettingsOverrideScopeStage || replaced[0].StageID != "stage-id" || replaced[0].PredictionMode == nil || *replaced[0].PredictionMode != domain.PredictionModeOutcome {
		t.Fatalf("replaced override = %#v, want normalized stage outcome", replaced[0])
	}
	if replaced[0].MatchResultScoringMode == nil || *replaced[0].MatchResultScoringMode != domain.MatchResultScoringModeCumulative || replaced[0].UnderdogBonusPoints == nil || *replaced[0].UnderdogBonusPoints != 5 {
		t.Fatalf("replaced override config = %#v", replaced[0])
	}
	if !replaced[0].CreatedAt.Equal(now) || !replaced[0].UpdatedAt.Equal(now) {
		t.Fatalf("replaced timestamps = %v/%v, want %v", replaced[0].CreatedAt, replaced[0].UpdatedAt, now)
	}
}

func TestPredictionServiceUpdatePredictionSettingsOverridesLocksDeletedModeOverrideWithActivity(t *testing.T) {
	now := time.Date(2026, time.June, 1, 12, 0, 0, 0, time.UTC)
	predictionMode := domain.PredictionModeOutcome
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(context.Context, string, string) (domain.Pool, error) {
			return domain.Pool{
				ID:                         "pool-id",
				TournamentID:               "tournament-id",
				CurrentUserRole:            domain.PoolParticipantRoleAdmin,
				PredictionCloseHoursBefore: 6,
			}, nil
		},
		listOverrides: func(context.Context, string) ([]domain.PredictionSettingsOverride, error) {
			return []domain.PredictionSettingsOverride{{
				PoolID:         "pool-id",
				ScopeType:      domain.PredictionSettingsOverrideScopeMatch,
				MatchID:        "match-id",
				PredictionMode: &predictionMode,
			}}, nil
		},
		replaceOverrides: func(context.Context, string, []domain.PredictionSettingsOverride) ([]domain.PredictionSettingsOverride, error) {
			t.Fatalf("ReplacePredictionSettingsOverrides should not be called")
			return nil, nil
		},
	}, predictionRepositoryStub{
		activity: func(_ context.Context, poolID string) (bool, error) {
			if poolID != "pool-id" {
				t.Fatalf("HasPoolPredictionActivity pool = %q, want pool-id", poolID)
			}
			return true, nil
		},
		matches: func(context.Context, string) ([]domain.Match, error) {
			return []domain.Match{{ID: "match-id", StageID: "stage-id", StartsAt: now.Add(48 * time.Hour)}}, nil
		},
	})
	service.now = func() time.Time { return now }

	_, err := service.UpdatePredictionSettingsOverrides(context.Background(), ports.UpdatePredictionSettingsOverridesInput{
		PoolID:    "pool-id",
		UserID:    "admin-id",
		Overrides: []ports.PredictionSettingsOverrideInput{},
	})
	if !errors.Is(err, domain.ErrPredictionSettingsLocked) {
		t.Fatalf("err = %v, want ErrPredictionSettingsLocked", err)
	}
}

func TestPredictionServiceUpdatePredictionSettingsOverridesRejectsDeletedUnderdogOverrideForClosedMatch(t *testing.T) {
	now := time.Date(2026, time.June, 1, 12, 0, 0, 0, time.UTC)
	underdogEnabled := true
	underdogPoints := 5
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(context.Context, string, string) (domain.Pool, error) {
			return domain.Pool{
				ID:                         "pool-id",
				TournamentID:               "tournament-id",
				CurrentUserRole:            domain.PoolParticipantRoleAdmin,
				PredictionCloseHoursBefore: 6,
			}, nil
		},
		listOverrides: func(context.Context, string) ([]domain.PredictionSettingsOverride, error) {
			return []domain.PredictionSettingsOverride{{
				PoolID:               "pool-id",
				ScopeType:            domain.PredictionSettingsOverrideScopeMatch,
				MatchID:              "match-id",
				UnderdogBonusEnabled: &underdogEnabled,
				UnderdogBonusPoints:  &underdogPoints,
			}}, nil
		},
		replaceOverrides: func(context.Context, string, []domain.PredictionSettingsOverride) ([]domain.PredictionSettingsOverride, error) {
			t.Fatalf("ReplacePredictionSettingsOverrides should not be called")
			return nil, nil
		},
	}, predictionRepositoryStub{
		matches: func(context.Context, string) ([]domain.Match, error) {
			return []domain.Match{{ID: "match-id", StageID: "stage-id", StartsAt: now.Add(6 * time.Hour)}}, nil
		},
	})
	service.now = func() time.Time { return now }

	_, err := service.UpdatePredictionSettingsOverrides(context.Background(), ports.UpdatePredictionSettingsOverridesInput{
		PoolID:    "pool-id",
		UserID:    "admin-id",
		Overrides: []ports.PredictionSettingsOverrideInput{},
	})
	if !errors.Is(err, domain.ErrPredictionClosed) {
		t.Fatalf("err = %v, want ErrPredictionClosed", err)
	}
}

func TestPredictionServiceSaveGlobalPredictionCreatesDefaultDefinitions(t *testing.T) {
	now := time.Date(2026, time.June, 10, 12, 0, 0, 0, time.UTC)
	var replacedDefaults []domain.GlobalPredictionDefinition
	var gotPrediction domain.GlobalPrediction
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			if id != "pool-id" || userID != "user-id" {
				t.Fatalf("GetByIDForUser = %q/%q, want pool-id/user-id", id, userID)
			}
			return domain.Pool{ID: "pool-id"}, nil
		},
	}, predictionRepositoryStub{
		listGlobalTemplates: func(_ context.Context, poolID string) ([]domain.GlobalPredictionTemplate, error) {
			if poolID != "pool-id" {
				t.Fatalf("ListGlobalPredictionTemplates pool = %q, want pool-id", poolID)
			}
			return nil, nil
		},
		replaceGlobalDefs: func(_ context.Context, poolID string, definitions []domain.GlobalPredictionDefinition) ([]domain.GlobalPredictionDefinition, error) {
			if poolID != "pool-id" {
				t.Fatalf("ReplaceGlobalPredictionDefinitions pool = %q, want pool-id", poolID)
			}
			replacedDefaults = definitions
			for index := range definitions {
				definitions[index].ID = "definition-" + definitions[index].Code
			}
			return definitions, nil
		},
		upsertGlobalPrediction: func(_ context.Context, prediction domain.GlobalPrediction) (domain.GlobalPrediction, error) {
			gotPrediction = prediction
			prediction.ID = "global-prediction-id"
			return prediction, nil
		},
	})
	service.now = func() time.Time { return now }

	prediction, err := service.SaveGlobalPrediction(context.Background(), ports.SaveGlobalPredictionInput{
		PoolID:         " pool-id ",
		UserID:         " user-id ",
		DefinitionCode: " global_champion ",
		ValueText:      " team-colombia ",
	})
	if err != nil {
		t.Fatalf("SaveGlobalPrediction returned error: %v", err)
	}

	if prediction.ID != "global-prediction-id" || gotPrediction.DefinitionID != "definition-global_champion" || gotPrediction.Code != domain.ScoringRuleGlobalChampion {
		t.Fatalf("unexpected global prediction: returned=%#v saved=%#v", prediction, gotPrediction)
	}
	if gotPrediction.PoolID != "pool-id" || gotPrediction.UserID != "user-id" || gotPrediction.ValueText != "team-colombia" || gotPrediction.ValueType != domain.GlobalPredictionValueTypeTeam {
		t.Fatalf("global prediction not normalized: %#v", gotPrediction)
	}
	if len(replacedDefaults) != 12 || replacedDefaults[0].Code != domain.ScoringRuleGlobalChampion || replacedDefaults[0].Points != 10 {
		t.Fatalf("default definitions not created as expected: %#v", replacedDefaults)
	}
}

func TestPredictionServiceSaveGlobalPredictionStoresBoolean(t *testing.T) {
	now := time.Date(2026, time.June, 10, 12, 0, 0, 0, time.UTC)
	yes := 1
	definition := domain.GlobalPredictionDefinition{
		ID:        "definition-id",
		PoolID:    "pool-id",
		Code:      "custom_final_extra_time",
		Label:     "Final con alargue",
		ValueType: domain.GlobalPredictionValueTypeBoolean,
		Enabled:   true,
	}
	var gotPrediction domain.GlobalPrediction
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			if id != "pool-id" || userID != "user-id" {
				t.Fatalf("GetByIDForUser = %q/%q, want pool-id/user-id", id, userID)
			}
			return domain.Pool{ID: "pool-id"}, nil
		},
	}, predictionRepositoryStub{
		listGlobalDefs: func(_ context.Context, poolID string) ([]domain.GlobalPredictionDefinition, error) {
			if poolID != "pool-id" {
				t.Fatalf("ListGlobalPredictionDefinitions pool = %q, want pool-id", poolID)
			}
			return []domain.GlobalPredictionDefinition{definition}, nil
		},
		upsertGlobalPrediction: func(_ context.Context, prediction domain.GlobalPrediction) (domain.GlobalPrediction, error) {
			gotPrediction = prediction
			prediction.ID = "global-prediction-id"
			return prediction, nil
		},
	})
	service.now = func() time.Time { return now }

	prediction, err := service.SaveGlobalPrediction(context.Background(), ports.SaveGlobalPredictionInput{
		PoolID:         " pool-id ",
		UserID:         " user-id ",
		DefinitionCode: " custom_final_extra_time ",
		ValueNumber:    &yes,
	})
	if err != nil {
		t.Fatalf("SaveGlobalPrediction returned error: %v", err)
	}

	if prediction.ID != "global-prediction-id" ||
		gotPrediction.ValueType != domain.GlobalPredictionValueTypeBoolean ||
		gotPrediction.ValueNumber == nil ||
		*gotPrediction.ValueNumber != 1 ||
		gotPrediction.ValueText != "" {
		t.Fatalf("boolean global prediction not stored correctly: returned=%#v saved=%#v", prediction, gotPrediction)
	}
}

func TestPredictionServiceListGlobalPredictionTemplatesUsesTournamentSport(t *testing.T) {
	service := NewPredictionServiceWithTournaments(predictionPoolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			if id != "pool-id" || userID != "admin-id" {
				t.Fatalf("GetByIDForUser = %q/%q, want pool-id/admin-id", id, userID)
			}
			return domain.Pool{
				ID:              "pool-id",
				TournamentID:    "tournament-id",
				CurrentUserRole: domain.PoolParticipantRoleAdmin,
			}, nil
		},
	}, predictionRepositoryStub{}, predictionTournamentRepositoryStub{
		list: func(context.Context) ([]domain.Tournament, error) {
			return []domain.Tournament{
				{ID: "tournament-id", Sport: "football"},
			}, nil
		},
	})

	templates, err := service.ListGlobalPredictionTemplates(context.Background(), " pool-id ", " admin-id ")
	if err != nil {
		t.Fatalf("ListGlobalPredictionTemplates returned error: %v", err)
	}

	if !globalPredictionTemplateExists(templates, domain.ScoringRuleGlobalChampion) {
		t.Fatalf("expected general champion template: %#v", templates)
	}
	if !globalPredictionTemplateExists(templates, domain.ScoringRuleGlobalBestDefense) {
		t.Fatalf("expected football best defense template: %#v", templates)
	}
}

func TestPredictionServiceListGlobalPredictionTemplatesRequiresPoolAdmin(t *testing.T) {
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			if id != "pool-id" || userID != "user-id" {
				t.Fatalf("GetByIDForUser = %q/%q, want pool-id/user-id", id, userID)
			}
			return domain.Pool{
				ID:              "pool-id",
				CurrentUserRole: domain.PoolParticipantRoleParticipant,
			}, nil
		},
	}, predictionRepositoryStub{})

	_, err := service.ListGlobalPredictionTemplates(context.Background(), "pool-id", "user-id")
	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("err = %v, want ErrForbidden", err)
	}
}

func TestPredictionServiceSaveGlobalPredictionTemplatePersistsAdminTemplate(t *testing.T) {
	now := time.Date(2026, time.June, 10, 12, 0, 0, 0, time.UTC)
	var savedTemplate domain.GlobalPredictionTemplate
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			if id != "pool-id" || userID != "admin-id" {
				t.Fatalf("GetByIDForUser = %q/%q, want pool-id/admin-id", id, userID)
			}
			return domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleAdmin}, nil
		},
	}, predictionRepositoryStub{
		upsertGlobalTemplate: func(_ context.Context, template domain.GlobalPredictionTemplate) (domain.GlobalPredictionTemplate, error) {
			savedTemplate = template
			template.ID = "template-id"
			return template, nil
		},
	})
	service.now = func() time.Time { return now }

	template, err := service.SaveGlobalPredictionTemplate(context.Background(), ports.GlobalPredictionTemplateInput{
		PoolID:         " pool-id ",
		UserID:         " admin-id ",
		Code:           " Custom_Template ",
		Label:          " Valla menos vencida ",
		ValueType:      "team",
		Sport:          " Football ",
		Category:       " Teams ",
		ResolutionMode: "manual",
		Enabled:        true,
		PointsEnabled:  true,
		PrizeEnabled:   true,
		Points:         4,
		SortOrder:      65,
		DefaultEnabled: false,
	})
	if err != nil {
		t.Fatalf("SaveGlobalPredictionTemplate returned error: %v", err)
	}

	if template.ID != "template-id" ||
		savedTemplate.Code != "custom_template" ||
		savedTemplate.PoolID != "pool-id" ||
		savedTemplate.Label != "Valla menos vencida" ||
		savedTemplate.ValueType != domain.GlobalPredictionValueTypeTeam ||
		savedTemplate.Sport != "football" ||
		savedTemplate.Category != "teams" ||
		savedTemplate.ResolutionMode != domain.GlobalPredictionResolutionManual ||
		!savedTemplate.Enabled ||
		!savedTemplate.PrizeEnabled ||
		savedTemplate.Points != 4 ||
		!savedTemplate.CreatedAt.Equal(now) ||
		!savedTemplate.UpdatedAt.Equal(now) {
		t.Fatalf("template not normalized or persisted: returned=%#v saved=%#v", template, savedTemplate)
	}
}

func TestPredictionServiceSaveGlobalPredictionTemplateRequiresPoolAdmin(t *testing.T) {
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			if id != "pool-id" || userID != "user-id" {
				t.Fatalf("GetByIDForUser = %q/%q, want pool-id/user-id", id, userID)
			}
			return domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleParticipant}, nil
		},
	}, predictionRepositoryStub{})

	_, err := service.SaveGlobalPredictionTemplate(context.Background(), ports.GlobalPredictionTemplateInput{
		PoolID:    "pool-id",
		UserID:    "user-id",
		Code:      "custom_template",
		Label:     "Custom",
		ValueType: "text",
		Enabled:   true,
	})
	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("err = %v, want ErrForbidden", err)
	}
}

func TestPredictionServiceUpdateGlobalPredictionDefinitionsRejectsTypeChangeWithActivity(t *testing.T) {
	now := time.Date(2026, time.June, 10, 12, 0, 0, 0, time.UTC)
	definition := domain.GlobalPredictionDefinition{
		ID:        "definition-id",
		PoolID:    "pool-id",
		Code:      domain.ScoringRuleGlobalChampion,
		Label:     "Campeon",
		ValueType: domain.GlobalPredictionValueTypeTeam,
		Enabled:   true,
		Points:    10,
	}

	tests := []struct {
		name           string
		predictions    []domain.GlobalPrediction
		results        []domain.GlobalPredictionResult
		wantResultLoad bool
	}{
		{
			name: "prediction exists",
			predictions: []domain.GlobalPrediction{
				{ID: "prediction-id", PoolID: "pool-id", DefinitionID: "definition-id", Code: domain.ScoringRuleGlobalChampion, ValueType: domain.GlobalPredictionValueTypeTeam, ValueText: "team-mexico"},
			},
		},
		{
			name:        "result exists",
			predictions: []domain.GlobalPrediction{},
			results: []domain.GlobalPredictionResult{
				{ID: "result-id", PoolID: "pool-id", DefinitionID: "definition-id", Code: domain.ScoringRuleGlobalChampion, ValueType: domain.GlobalPredictionValueTypeTeam, ValueText: "team-mexico"},
			},
			wantResultLoad: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewPredictionService(predictionPoolRepositoryStub{
				get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
					if id != "pool-id" || userID != "admin-id" {
						t.Fatalf("GetByIDForUser = %q/%q, want pool-id/admin-id", id, userID)
					}
					return domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleAdmin}, nil
				},
			}, predictionRepositoryStub{
				listGlobalDefs: func(_ context.Context, poolID string) ([]domain.GlobalPredictionDefinition, error) {
					if poolID != "pool-id" {
						t.Fatalf("ListGlobalPredictionDefinitions pool = %q, want pool-id", poolID)
					}
					return []domain.GlobalPredictionDefinition{definition}, nil
				},
				listGlobalPredictionsByDefinition: func(_ context.Context, poolID string, definitionID string) ([]domain.GlobalPrediction, error) {
					if poolID != "pool-id" || definitionID != "definition-id" {
						t.Fatalf("ListGlobalPredictionsByPoolDefinition = %q/%q, want pool-id/definition-id", poolID, definitionID)
					}
					return tt.predictions, nil
				},
				listGlobalResults: func(_ context.Context, poolID string) ([]domain.GlobalPredictionResult, error) {
					if !tt.wantResultLoad {
						t.Fatalf("ListGlobalPredictionResults should not be called")
					}
					if poolID != "pool-id" {
						t.Fatalf("ListGlobalPredictionResults pool = %q, want pool-id", poolID)
					}
					return tt.results, nil
				},
			})
			service.now = func() time.Time { return now }

			_, err := service.UpdateGlobalPredictionDefinitions(context.Background(), ports.UpdateGlobalPredictionDefinitionsInput{
				PoolID: "pool-id",
				UserID: "admin-id",
				Definitions: []ports.GlobalPredictionDefinitionInput{
					{
						Code:          domain.ScoringRuleGlobalChampion,
						Label:         "Campeon",
						ValueType:     string(domain.GlobalPredictionValueTypeNumber),
						Enabled:       true,
						PointsEnabled: true,
						Points:        10,
						SortOrder:     10,
					},
				},
			})
			if !errors.Is(err, domain.ErrPredictionSettingsLocked) {
				t.Fatalf("err = %v, want ErrPredictionSettingsLocked", err)
			}
		})
	}
}

func TestPredictionServiceGetGlobalPredictionAnswerSummaryGroupsTextAnswers(t *testing.T) {
	now := time.Date(2026, time.July, 20, 23, 0, 0, 0, time.UTC)
	definition := domain.GlobalPredictionDefinition{
		ID:        "definition-id",
		PoolID:    "pool-id",
		Code:      domain.ScoringRuleGlobalTopScorer,
		Label:     "Goleador",
		ValueType: domain.GlobalPredictionValueTypePlayer,
		Enabled:   true,
	}
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			if id != "pool-id" || userID != "admin-id" {
				t.Fatalf("GetByIDForUser = %q/%q, want pool-id/admin-id", id, userID)
			}
			return domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleAdmin}, nil
		},
	}, predictionRepositoryStub{
		listGlobalDefs: func(_ context.Context, poolID string) ([]domain.GlobalPredictionDefinition, error) {
			if poolID != "pool-id" {
				t.Fatalf("ListGlobalPredictionDefinitions pool = %q, want pool-id", poolID)
			}
			return []domain.GlobalPredictionDefinition{definition}, nil
		},
		listGlobalPredictionsByDefinition: func(_ context.Context, poolID string, definitionID string) ([]domain.GlobalPrediction, error) {
			if poolID != "pool-id" || definitionID != "definition-id" {
				t.Fatalf("ListGlobalPredictionsByPoolDefinition = %q/%q, want pool-id/definition-id", poolID, definitionID)
			}
			return []domain.GlobalPrediction{
				{ID: "prediction-a", PoolID: "pool-id", UserID: "user-a", DefinitionID: "definition-id", Code: domain.ScoringRuleGlobalTopScorer, ValueType: domain.GlobalPredictionValueTypePlayer, ValueText: "Mbappé"},
				{ID: "prediction-b", PoolID: "pool-id", UserID: "user-b", DefinitionID: "definition-id", Code: domain.ScoringRuleGlobalTopScorer, ValueType: domain.GlobalPredictionValueTypePlayer, ValueText: "Kylian Mbappe"},
				{ID: "prediction-c", PoolID: "pool-id", UserID: "user-c", DefinitionID: "definition-id", Code: domain.ScoringRuleGlobalTopScorer, ValueType: domain.GlobalPredictionValueTypePlayer, ValueText: "Empappe"},
			}, nil
		},
		listGlobalResults: func(_ context.Context, poolID string) ([]domain.GlobalPredictionResult, error) {
			if poolID != "pool-id" {
				t.Fatalf("ListGlobalPredictionResults pool = %q, want pool-id", poolID)
			}
			return []domain.GlobalPredictionResult{
				{ID: "result-id", PoolID: "pool-id", DefinitionID: "definition-id", Code: domain.ScoringRuleGlobalTopScorer, ValueType: domain.GlobalPredictionValueTypePlayer, ValueText: "Kylian Mbappé"},
			}, nil
		},
		listGlobalAliases: func(_ context.Context, poolID string, definitionID string) ([]domain.GlobalPredictionAlias, error) {
			if poolID != "pool-id" || definitionID != "definition-id" {
				t.Fatalf("ListGlobalPredictionAliases = %q/%q, want pool-id/definition-id", poolID, definitionID)
			}
			return []domain.GlobalPredictionAlias{
				{ID: "alias-id", PoolID: "pool-id", DefinitionID: "definition-id", Code: domain.ScoringRuleGlobalTopScorer, AliasText: "Mbappé", AliasKey: "mbappe", TargetText: "Kylian Mbappé", TargetKey: "kylianmbappe", UpdatedBy: "admin-id", UpdatedAt: now},
			}, nil
		},
	})

	summary, err := service.GetGlobalPredictionAnswerSummary(context.Background(), " pool-id ", " admin-id ", " GLOBAL_TOP_SCORER ")
	if err != nil {
		t.Fatalf("GetGlobalPredictionAnswerSummary returned error: %v", err)
	}

	if summary.Code != domain.ScoringRuleGlobalTopScorer || !summary.ResultRecorded || summary.ResultNormalizedValue != "kylianmbappe" {
		t.Fatalf("unexpected summary header: %#v", summary)
	}
	if len(summary.Answers) != 3 {
		t.Fatalf("answers = %#v, want three groups", summary.Answers)
	}
	approvedByKey := map[string]bool{}
	for _, answer := range summary.Answers {
		approvedByKey[answer.NormalizedValue] = answer.Approved
	}
	if !approvedByKey["mbappe"] || !approvedByKey["kylianmbappe"] || approvedByKey["empappe"] {
		t.Fatalf("unexpected approved answer groups: %#v", summary.Answers)
	}
}

func TestPredictionServiceUpdateGlobalPredictionAliasesRecalculatesGlobalPoints(t *testing.T) {
	now := time.Date(2026, time.July, 20, 23, 0, 0, 0, time.UTC)
	definition := domain.GlobalPredictionDefinition{
		ID:            "definition-id",
		PoolID:        "pool-id",
		Code:          domain.ScoringRuleGlobalTopScorer,
		Label:         "Goleador",
		ValueType:     domain.GlobalPredictionValueTypePlayer,
		Enabled:       true,
		PointsEnabled: true,
		Points:        4,
	}
	var savedAliases []domain.GlobalPredictionAlias
	var savedEvents []domain.PointEvent
	var savedTargetKey string
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			if id != "pool-id" || userID != "admin-id" {
				t.Fatalf("GetByIDForUser = %q/%q, want pool-id/admin-id", id, userID)
			}
			return domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleAdmin}, nil
		},
	}, predictionRepositoryStub{
		listGlobalDefs: func(_ context.Context, poolID string) ([]domain.GlobalPredictionDefinition, error) {
			if poolID != "pool-id" {
				t.Fatalf("ListGlobalPredictionDefinitions pool = %q, want pool-id", poolID)
			}
			return []domain.GlobalPredictionDefinition{definition}, nil
		},
		listGlobalResults: func(_ context.Context, poolID string) ([]domain.GlobalPredictionResult, error) {
			if poolID != "pool-id" {
				t.Fatalf("ListGlobalPredictionResults pool = %q, want pool-id", poolID)
			}
			return []domain.GlobalPredictionResult{
				{ID: "result-id", PoolID: "pool-id", DefinitionID: "definition-id", Code: domain.ScoringRuleGlobalTopScorer, ValueType: domain.GlobalPredictionValueTypePlayer, ValueText: "Kylian Mbappé"},
			}, nil
		},
		listGlobalPredictionsByDefinition: func(_ context.Context, poolID string, definitionID string) ([]domain.GlobalPrediction, error) {
			if poolID != "pool-id" || definitionID != "definition-id" {
				t.Fatalf("ListGlobalPredictionsByPoolDefinition = %q/%q, want pool-id/definition-id", poolID, definitionID)
			}
			return []domain.GlobalPrediction{
				{ID: "prediction-a", PoolID: "pool-id", UserID: "user-a", DefinitionID: "definition-id", Code: domain.ScoringRuleGlobalTopScorer, ValueType: domain.GlobalPredictionValueTypePlayer, ValueText: "Mbappe"},
				{ID: "prediction-b", PoolID: "pool-id", UserID: "user-b", DefinitionID: "definition-id", Code: domain.ScoringRuleGlobalTopScorer, ValueType: domain.GlobalPredictionValueTypePlayer, ValueText: "Empappe"},
				{ID: "prediction-c", PoolID: "pool-id", UserID: "user-c", DefinitionID: "definition-id", Code: domain.ScoringRuleGlobalTopScorer, ValueType: domain.GlobalPredictionValueTypePlayer, ValueText: "Kylian Mbappe"},
				{ID: "prediction-d", PoolID: "pool-id", UserID: "user-d", DefinitionID: "definition-id", Code: domain.ScoringRuleGlobalTopScorer, ValueType: domain.GlobalPredictionValueTypePlayer, ValueText: "Messi"},
			}, nil
		},
		replaceGlobalAliases: func(_ context.Context, poolID string, definitionID string, targetKey string, aliases []domain.GlobalPredictionAlias, recordedBy string, events []domain.PointEvent) ([]domain.GlobalPredictionAlias, error) {
			if poolID != "pool-id" || definitionID != "definition-id" || recordedBy != "admin-id" {
				t.Fatalf("ReplaceGlobalPredictionAliasesWithPointEvents input = %q/%q/%q", poolID, definitionID, recordedBy)
			}
			savedTargetKey = targetKey
			savedAliases = aliases
			savedEvents = events
			for index := range aliases {
				aliases[index].ID = aliases[index].AliasKey + "-alias"
			}
			return aliases, nil
		},
	})
	service.now = func() time.Time { return now }

	summary, err := service.UpdateGlobalPredictionAliases(context.Background(), ports.UpdateGlobalPredictionAliasesInput{
		PoolID:         " pool-id ",
		UserID:         " admin-id ",
		DefinitionCode: " global_top_scorer ",
		AliasValues:    []string{"Mbappe", "Empappe", "Kylian Mbappe"},
	})
	if err != nil {
		t.Fatalf("UpdateGlobalPredictionAliases returned error: %v", err)
	}

	if savedTargetKey != "kylianmbappe" {
		t.Fatalf("target key = %q, want kylianmbappe", savedTargetKey)
	}
	if len(savedAliases) != 2 || savedAliases[0].AliasKey != "mbappe" || savedAliases[1].AliasKey != "empappe" {
		t.Fatalf("aliases not normalized/deduplicated: %#v", savedAliases)
	}
	if len(savedEvents) != 3 {
		t.Fatalf("events = %#v, want three scoring events", savedEvents)
	}
	scoredUsers := map[string]bool{}
	for _, event := range savedEvents {
		if event.Points != 4 || event.RuleCode != domain.ScoringRuleGlobalTopScorer {
			t.Fatalf("unexpected event: %#v", event)
		}
		scoredUsers[event.UserID] = true
	}
	if !scoredUsers["user-a"] || !scoredUsers["user-b"] || !scoredUsers["user-c"] || scoredUsers["user-d"] {
		t.Fatalf("unexpected scored users: %#v", scoredUsers)
	}
	if len(summary.Answers) != 4 {
		t.Fatalf("summary answers = %#v, want four groups", summary.Answers)
	}
}

func TestPredictionServiceGetGlobalPredictionPrizePreviewSplitsEligibleWinners(t *testing.T) {
	now := time.Date(2026, time.July, 20, 23, 0, 0, 0, time.UTC)
	var listedDefinitionID string
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			if id != "pool-id" || userID != "viewer-id" {
				t.Fatalf("GetByIDForUser = %q/%q, want pool-id/viewer-id", id, userID)
			}
			return domain.Pool{
				ID:              "pool-id",
				Currency:        "cop",
				CurrentUserRole: domain.PoolParticipantRoleParticipant,
				Participants: []domain.PoolParticipant{
					{UserID: "user-a", UserName: "Ana", Username: "ana", PrizeEligible: true},
					{UserID: "user-b", UserName: "Beto", Username: "beto", PrizeEligible: true},
					{UserID: "user-c", UserName: "Carla", Username: "carla", PrizeEligible: false},
					{UserID: "user-d", UserName: "Dani", Username: "dani", PrizeEligible: true},
				},
			}, nil
		},
		listPayments: func(_ context.Context, poolID string) ([]domain.Payment, error) {
			if poolID != "pool-id" {
				t.Fatalf("ListPayments pool = %q, want pool-id", poolID)
			}
			return []domain.Payment{
				{PoolID: "pool-id", UserID: "user-a", AmountCents: 1000, Status: domain.PaymentStatusConfirmed},
				{PoolID: "pool-id", UserID: "user-b", AmountCents: 500, Status: domain.PaymentStatusPending},
			}, nil
		},
	}, predictionRepositoryStub{
		listGlobalDefs: func(_ context.Context, poolID string) ([]domain.GlobalPredictionDefinition, error) {
			if poolID != "pool-id" {
				t.Fatalf("ListGlobalPredictionDefinitions pool = %q, want pool-id", poolID)
			}
			return []domain.GlobalPredictionDefinition{
				{
					ID:                    "definition-id",
					PoolID:                "pool-id",
					Code:                  domain.ScoringRuleGlobalChampion,
					Label:                 "Campeon",
					ValueType:             domain.GlobalPredictionValueTypeTeam,
					Enabled:               true,
					PrizeEnabled:          true,
					PrizeType:             domain.GlobalPredictionPrizeTypeFixed,
					PrizeFixedAmountCents: 1001,
					PrizeSharePolicy:      domain.GlobalPredictionPrizeShareSplitEqual,
					SortOrder:             1,
				},
			}, nil
		},
		listGlobalResults: func(_ context.Context, poolID string) ([]domain.GlobalPredictionResult, error) {
			if poolID != "pool-id" {
				t.Fatalf("ListGlobalPredictionResults pool = %q, want pool-id", poolID)
			}
			return []domain.GlobalPredictionResult{
				{
					ID:           "result-id",
					PoolID:       "pool-id",
					DefinitionID: "definition-id",
					Code:         domain.ScoringRuleGlobalChampion,
					ValueType:    domain.GlobalPredictionValueTypeTeam,
					ValueText:    "team-colombia",
					RecordedAt:   now,
				},
			}, nil
		},
		listGlobalPredictionsByDefinition: func(_ context.Context, poolID string, definitionID string) ([]domain.GlobalPrediction, error) {
			if poolID != "pool-id" || definitionID != "definition-id" {
				t.Fatalf("ListGlobalPredictionsByPoolDefinition = %q/%q, want pool-id/definition-id", poolID, definitionID)
			}
			listedDefinitionID = definitionID
			return []domain.GlobalPrediction{
				{ID: "prediction-a", PoolID: "pool-id", UserID: "user-a", DefinitionID: "definition-id", Code: domain.ScoringRuleGlobalChampion, ValueType: domain.GlobalPredictionValueTypeTeam, ValueText: "team-colombia"},
				{ID: "prediction-b", PoolID: "pool-id", UserID: "user-b", DefinitionID: "definition-id", Code: domain.ScoringRuleGlobalChampion, ValueType: domain.GlobalPredictionValueTypeTeam, ValueText: " Team Colombia "},
				{ID: "prediction-c", PoolID: "pool-id", UserID: "user-c", DefinitionID: "definition-id", Code: domain.ScoringRuleGlobalChampion, ValueType: domain.GlobalPredictionValueTypeTeam, ValueText: "team-colombia"},
				{ID: "prediction-d", PoolID: "pool-id", UserID: "user-d", DefinitionID: "definition-id", Code: domain.ScoringRuleGlobalChampion, ValueType: domain.GlobalPredictionValueTypeTeam, ValueText: "team-mexico"},
			}, nil
		},
	})

	preview, err := service.GetGlobalPredictionPrizePreview(context.Background(), " pool-id ", " viewer-id ")
	if err != nil {
		t.Fatalf("GetGlobalPredictionPrizePreview returned error: %v", err)
	}

	if listedDefinitionID != "definition-id" {
		t.Fatalf("winner predictions were not loaded, definition = %q", listedDefinitionID)
	}
	if preview.PoolID != "pool-id" || preview.Currency != "COP" || preview.ConfirmedTotalCents != 1000 {
		t.Fatalf("unexpected preview header: %#v", preview)
	}
	if len(preview.Prizes) != 1 {
		t.Fatalf("preview prizes = %#v, want one", preview.Prizes)
	}
	prize := preview.Prizes[0]
	if prize.EstimatedTotalCents != 1001 || !prize.ResultRecorded || len(prize.Winners) != 2 {
		t.Fatalf("unexpected prize: %#v", prize)
	}
	if prize.Winners[0].UserID != "user-a" || prize.Winners[0].EstimatedAmountCents != 501 ||
		prize.Winners[1].UserID != "user-b" || prize.Winners[1].EstimatedAmountCents != 500 {
		t.Fatalf("unexpected split winners: %#v", prize.Winners)
	}
}

func TestPredictionServiceSaveGlobalPredictionResultScoresRange(t *testing.T) {
	now := time.Date(2026, time.July, 20, 23, 0, 0, 0, time.UTC)
	closeAt := now.Add(-time.Hour)
	rangeMin := 120
	rangeMax := 140
	wrongRangeMin := 141
	wrongRangeMax := 160
	resultNumber := 128
	definition := domain.GlobalPredictionDefinition{
		ID:            "definition-id",
		PoolID:        "pool-id",
		Code:          domain.ScoringRuleGlobalYellowRange,
		Label:         "Total amarillas por rango",
		ValueType:     domain.GlobalPredictionValueTypeNumberRange,
		Enabled:       true,
		PointsEnabled: true,
		Points:        5,
		ClosesAt:      &closeAt,
	}
	var savedResult domain.GlobalPredictionResult
	var savedEvents []domain.PointEvent
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			if id != "pool-id" || userID != "admin-id" {
				t.Fatalf("GetByIDForUser = %q/%q, want pool-id/admin-id", id, userID)
			}
			return domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleAdmin}, nil
		},
	}, predictionRepositoryStub{
		listGlobalDefs: func(_ context.Context, poolID string) ([]domain.GlobalPredictionDefinition, error) {
			if poolID != "pool-id" {
				t.Fatalf("ListGlobalPredictionDefinitions pool = %q, want pool-id", poolID)
			}
			return []domain.GlobalPredictionDefinition{definition}, nil
		},
		listGlobalPredictionsByDefinition: func(_ context.Context, poolID string, definitionID string) ([]domain.GlobalPrediction, error) {
			if poolID != "pool-id" || definitionID != "definition-id" {
				t.Fatalf("ListGlobalPredictionsByPoolDefinition = %q/%q, want pool-id/definition-id", poolID, definitionID)
			}
			return []domain.GlobalPrediction{
				{ID: "prediction-hit", PoolID: "pool-id", UserID: "user-hit", DefinitionID: "definition-id", Code: domain.ScoringRuleGlobalYellowRange, ValueType: domain.GlobalPredictionValueTypeNumberRange, RangeMin: &rangeMin, RangeMax: &rangeMax},
				{ID: "prediction-miss", PoolID: "pool-id", UserID: "user-miss", DefinitionID: "definition-id", Code: domain.ScoringRuleGlobalYellowRange, ValueType: domain.GlobalPredictionValueTypeNumberRange, RangeMin: &wrongRangeMin, RangeMax: &wrongRangeMax},
			}, nil
		},
		saveGlobalResult: func(_ context.Context, poolID string, result domain.GlobalPredictionResult, recordedBy string, events []domain.PointEvent) (domain.GlobalPredictionResult, error) {
			if poolID != "pool-id" || recordedBy != "admin-id" {
				t.Fatalf("SaveGlobalPredictionResultWithPointEvents pool/recordedBy = %q/%q", poolID, recordedBy)
			}
			savedResult = result
			savedEvents = events
			result.ID = "result-id"
			return result, nil
		},
	})
	service.now = func() time.Time { return now }

	result, err := service.SaveGlobalPredictionResult(context.Background(), ports.SaveGlobalPredictionResultInput{
		PoolID:         " pool-id ",
		UserID:         " admin-id ",
		DefinitionCode: domain.ScoringRuleGlobalYellowRange,
		ValueNumber:    &resultNumber,
	})
	if err != nil {
		t.Fatalf("SaveGlobalPredictionResult returned error: %v", err)
	}

	if result.ID != "result-id" || savedResult.ValueNumber == nil || *savedResult.ValueNumber != resultNumber || savedResult.ValueType != domain.GlobalPredictionValueTypeNumberRange {
		t.Fatalf("unexpected global result: returned=%#v saved=%#v", result, savedResult)
	}
	if len(savedEvents) != 1 ||
		savedEvents[0].GlobalPredictionID != "prediction-hit" ||
		savedEvents[0].UserID != "user-hit" ||
		savedEvents[0].RuleCode != domain.ScoringRuleGlobalYellowRange ||
		savedEvents[0].Points != 5 ||
		savedEvents[0].Explanation != "Prediccion global acertada: Total amarillas por rango" {
		t.Fatalf("unexpected global point events: %#v", savedEvents)
	}
}

func TestPredictionServiceSaveGlobalPredictionResultResolvesAutomaticChampion(t *testing.T) {
	now := time.Date(2026, time.July, 20, 23, 0, 0, 0, time.UTC)
	closeAt := now.Add(-time.Hour)
	definition := domain.GlobalPredictionDefinition{
		ID:            "definition-id",
		PoolID:        "pool-id",
		Code:          domain.ScoringRuleGlobalChampion,
		Label:         "Campeon",
		ValueType:     domain.GlobalPredictionValueTypeTeam,
		Enabled:       true,
		PointsEnabled: true,
		Points:        10,
		ClosesAt:      &closeAt,
	}
	var savedResult domain.GlobalPredictionResult
	var savedEvents []domain.PointEvent
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			if id != "pool-id" || userID != "admin-id" {
				t.Fatalf("GetByIDForUser = %q/%q, want pool-id/admin-id", id, userID)
			}
			return domain.Pool{ID: "pool-id", TournamentID: "tournament-id", CurrentUserRole: domain.PoolParticipantRoleAdmin}, nil
		},
	}, predictionRepositoryStub{
		listGlobalTemplates: func(_ context.Context, poolID string) ([]domain.GlobalPredictionTemplate, error) {
			if poolID != "pool-id" {
				t.Fatalf("ListGlobalPredictionTemplates pool = %q, want pool-id", poolID)
			}
			return []domain.GlobalPredictionTemplate{
				{Code: domain.ScoringRuleGlobalChampion, Label: "Campeon", ValueType: domain.GlobalPredictionValueTypeTeam, Sport: domain.GlobalPredictionSportGeneral, Category: "positions", ResolutionMode: domain.GlobalPredictionResolutionAutomatic, Enabled: true, PointsEnabled: true, Points: 10, SortOrder: 10, DefaultEnabled: true},
			}, nil
		},
		listGlobalDefs: func(_ context.Context, poolID string) ([]domain.GlobalPredictionDefinition, error) {
			if poolID != "pool-id" {
				t.Fatalf("ListGlobalPredictionDefinitions pool = %q, want pool-id", poolID)
			}
			return []domain.GlobalPredictionDefinition{definition}, nil
		},
		matches: func(_ context.Context, tournamentID string) ([]domain.Match, error) {
			if tournamentID != "tournament-id" {
				t.Fatalf("ListMatches tournament = %q, want tournament-id", tournamentID)
			}
			return []domain.Match{
				{
					ID:        "final-match",
					StageName: "Final",
					StageType: "knockout",
					HomeTeam:  domain.Team{ID: "team-colombia", Name: "Colombia"},
					AwayTeam:  domain.Team{ID: "team-france", Name: "France"},
				},
			}, nil
		},
		matchResults: func(_ context.Context, poolID string) ([]domain.MatchResult, error) {
			if poolID != "pool-id" {
				t.Fatalf("ListMatchResults pool = %q, want pool-id", poolID)
			}
			return []domain.MatchResult{{PoolID: "pool-id", MatchID: "final-match", HomeScore: 2, AwayScore: 1, ResultStatus: "final", RecordedAt: now}}, nil
		},
		listGlobalPredictionsByDefinition: func(_ context.Context, poolID string, definitionID string) ([]domain.GlobalPrediction, error) {
			if poolID != "pool-id" || definitionID != "definition-id" {
				t.Fatalf("ListGlobalPredictionsByPoolDefinition = %q/%q, want pool-id/definition-id", poolID, definitionID)
			}
			return []domain.GlobalPrediction{
				{ID: "prediction-hit", PoolID: "pool-id", UserID: "user-hit", DefinitionID: "definition-id", Code: domain.ScoringRuleGlobalChampion, ValueType: domain.GlobalPredictionValueTypeTeam, ValueText: "team-colombia"},
				{ID: "prediction-miss", PoolID: "pool-id", UserID: "user-miss", DefinitionID: "definition-id", Code: domain.ScoringRuleGlobalChampion, ValueType: domain.GlobalPredictionValueTypeTeam, ValueText: "team-france"},
			}, nil
		},
		saveGlobalResult: func(_ context.Context, poolID string, result domain.GlobalPredictionResult, recordedBy string, events []domain.PointEvent) (domain.GlobalPredictionResult, error) {
			if poolID != "pool-id" || recordedBy != "admin-id" {
				t.Fatalf("SaveGlobalPredictionResultWithPointEvents pool/recordedBy = %q/%q", poolID, recordedBy)
			}
			savedResult = result
			savedEvents = events
			result.ID = "result-id"
			return result, nil
		},
	})
	service.now = func() time.Time { return now }

	result, err := service.SaveGlobalPredictionResult(context.Background(), ports.SaveGlobalPredictionResultInput{
		PoolID:         " pool-id ",
		UserID:         " admin-id ",
		DefinitionCode: domain.ScoringRuleGlobalChampion,
		ValueText:      "ignored-manual-value",
	})
	if err != nil {
		t.Fatalf("SaveGlobalPredictionResult returned error: %v", err)
	}

	if result.ID != "result-id" || savedResult.ValueText != "team-colombia" || savedResult.ValueType != domain.GlobalPredictionValueTypeTeam {
		t.Fatalf("unexpected automatic global result: returned=%#v saved=%#v", result, savedResult)
	}
	if len(savedEvents) != 1 ||
		savedEvents[0].GlobalPredictionID != "prediction-hit" ||
		savedEvents[0].UserID != "user-hit" ||
		savedEvents[0].RuleCode != domain.ScoringRuleGlobalChampion ||
		savedEvents[0].Points != 10 {
		t.Fatalf("unexpected automatic global point events: %#v", savedEvents)
	}
}

func TestMatchMatchesAutomaticGlobalPredictionCodeDoesNotTreatSemifinalAsFinal(t *testing.T) {
	tests := []struct {
		name  string
		match domain.Match
		code  string
		want  bool
	}{
		{
			name:  "final resolves champion",
			match: domain.Match{StageName: "Final", StageType: "knockout"},
			code:  domain.ScoringRuleGlobalChampion,
			want:  true,
		},
		{
			name:  "semifinal does not resolve champion",
			match: domain.Match{StageName: "Semifinal", StageType: "knockout"},
			code:  domain.ScoringRuleGlobalChampion,
			want:  false,
		},
		{
			name:  "quarterfinal does not resolve runner up",
			match: domain.Match{StageName: "Quarterfinal", StageType: "knockout"},
			code:  domain.ScoringRuleGlobalRunnerUp,
			want:  false,
		},
		{
			name:  "third place resolves third place",
			match: domain.Match{StageName: "Third place", StageType: "knockout"},
			code:  domain.ScoringRuleGlobalThirdPlace,
			want:  true,
		},
		{
			name:  "third place does not resolve champion",
			match: domain.Match{StageName: "Third place", StageType: "knockout"},
			code:  domain.ScoringRuleGlobalChampion,
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := matchMatchesAutomaticGlobalPredictionCode(tt.match, tt.code)
			if got != tt.want {
				t.Fatalf("matchMatchesAutomaticGlobalPredictionCode() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPredictionServiceSaveGlobalPredictionResultScoresBoolean(t *testing.T) {
	now := time.Date(2026, time.July, 20, 23, 0, 0, 0, time.UTC)
	closeAt := now.Add(-time.Hour)
	yes := 1
	no := 0
	definition := domain.GlobalPredictionDefinition{
		ID:            "definition-id",
		PoolID:        "pool-id",
		Code:          "custom_final_extra_time",
		Label:         "Final con alargue",
		ValueType:     domain.GlobalPredictionValueTypeBoolean,
		Enabled:       true,
		PointsEnabled: true,
		Points:        2,
		ClosesAt:      &closeAt,
	}
	var savedResult domain.GlobalPredictionResult
	var savedEvents []domain.PointEvent
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			if id != "pool-id" || userID != "admin-id" {
				t.Fatalf("GetByIDForUser = %q/%q, want pool-id/admin-id", id, userID)
			}
			return domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleAdmin}, nil
		},
	}, predictionRepositoryStub{
		listGlobalDefs: func(_ context.Context, poolID string) ([]domain.GlobalPredictionDefinition, error) {
			if poolID != "pool-id" {
				t.Fatalf("ListGlobalPredictionDefinitions pool = %q, want pool-id", poolID)
			}
			return []domain.GlobalPredictionDefinition{definition}, nil
		},
		listGlobalPredictionsByDefinition: func(_ context.Context, poolID string, definitionID string) ([]domain.GlobalPrediction, error) {
			if poolID != "pool-id" || definitionID != "definition-id" {
				t.Fatalf("ListGlobalPredictionsByPoolDefinition = %q/%q, want pool-id/definition-id", poolID, definitionID)
			}
			return []domain.GlobalPrediction{
				{ID: "prediction-hit", PoolID: "pool-id", UserID: "user-hit", DefinitionID: "definition-id", Code: "custom_final_extra_time", ValueType: domain.GlobalPredictionValueTypeBoolean, ValueNumber: &yes},
				{ID: "prediction-miss", PoolID: "pool-id", UserID: "user-miss", DefinitionID: "definition-id", Code: "custom_final_extra_time", ValueType: domain.GlobalPredictionValueTypeBoolean, ValueNumber: &no},
			}, nil
		},
		saveGlobalResult: func(_ context.Context, poolID string, result domain.GlobalPredictionResult, recordedBy string, events []domain.PointEvent) (domain.GlobalPredictionResult, error) {
			if poolID != "pool-id" || recordedBy != "admin-id" {
				t.Fatalf("SaveGlobalPredictionResultWithPointEvents pool/recordedBy = %q/%q", poolID, recordedBy)
			}
			savedResult = result
			savedEvents = events
			result.ID = "result-id"
			return result, nil
		},
	})
	service.now = func() time.Time { return now }

	result, err := service.SaveGlobalPredictionResult(context.Background(), ports.SaveGlobalPredictionResultInput{
		PoolID:         " pool-id ",
		UserID:         " admin-id ",
		DefinitionCode: " custom_final_extra_time ",
		ValueNumber:    &yes,
	})
	if err != nil {
		t.Fatalf("SaveGlobalPredictionResult returned error: %v", err)
	}

	if result.ID != "result-id" ||
		savedResult.ValueNumber == nil ||
		*savedResult.ValueNumber != 1 ||
		savedResult.ValueType != domain.GlobalPredictionValueTypeBoolean {
		t.Fatalf("unexpected boolean global result: returned=%#v saved=%#v", result, savedResult)
	}
	if len(savedEvents) != 1 ||
		savedEvents[0].GlobalPredictionID != "prediction-hit" ||
		savedEvents[0].UserID != "user-hit" ||
		savedEvents[0].RuleCode != "custom_final_extra_time" ||
		savedEvents[0].Points != 2 ||
		savedEvents[0].Explanation != "Prediccion global acertada: Final con alargue" {
		t.Fatalf("unexpected boolean global point events: %#v", savedEvents)
	}
}

func TestPredictionServiceSaveGlobalPredictionResultRejectsDisabledDefinition(t *testing.T) {
	resultNumber := 128
	definition := domain.GlobalPredictionDefinition{
		ID:            "definition-id",
		PoolID:        "pool-id",
		Code:          domain.ScoringRuleGlobalYellowRange,
		Label:         "Total amarillas por rango",
		ValueType:     domain.GlobalPredictionValueTypeNumberRange,
		Enabled:       false,
		PointsEnabled: true,
		Points:        5,
	}
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			if id != "pool-id" || userID != "admin-id" {
				t.Fatalf("GetByIDForUser = %q/%q, want pool-id/admin-id", id, userID)
			}
			return domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleAdmin}, nil
		},
	}, predictionRepositoryStub{
		listGlobalDefs: func(_ context.Context, poolID string) ([]domain.GlobalPredictionDefinition, error) {
			if poolID != "pool-id" {
				t.Fatalf("ListGlobalPredictionDefinitions pool = %q, want pool-id", poolID)
			}
			return []domain.GlobalPredictionDefinition{definition}, nil
		},
	})

	_, err := service.SaveGlobalPredictionResult(context.Background(), ports.SaveGlobalPredictionResultInput{
		PoolID:         "pool-id",
		UserID:         "admin-id",
		DefinitionCode: domain.ScoringRuleGlobalYellowRange,
		ValueNumber:    &resultNumber,
	})
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("err = %v, want ErrInvalidInput", err)
	}
}

func TestPredictionServiceSaveGlobalPredictionResultRejectsOpenDefinition(t *testing.T) {
	now := time.Date(2026, time.July, 20, 23, 0, 0, 0, time.UTC)
	futureCloseAt := now.Add(time.Hour)
	resultNumber := 128

	tests := []struct {
		name     string
		closesAt *time.Time
	}{
		{name: "without close", closesAt: nil},
		{name: "before close", closesAt: &futureCloseAt},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			definition := domain.GlobalPredictionDefinition{
				ID:            "definition-id",
				PoolID:        "pool-id",
				Code:          domain.ScoringRuleGlobalYellowRange,
				Label:         "Total amarillas por rango",
				ValueType:     domain.GlobalPredictionValueTypeNumberRange,
				Enabled:       true,
				PointsEnabled: true,
				Points:        5,
				ClosesAt:      tt.closesAt,
			}
			service := NewPredictionService(predictionPoolRepositoryStub{
				get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
					if id != "pool-id" || userID != "admin-id" {
						t.Fatalf("GetByIDForUser = %q/%q, want pool-id/admin-id", id, userID)
					}
					return domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleAdmin}, nil
				},
			}, predictionRepositoryStub{
				listGlobalDefs: func(_ context.Context, poolID string) ([]domain.GlobalPredictionDefinition, error) {
					if poolID != "pool-id" {
						t.Fatalf("ListGlobalPredictionDefinitions pool = %q, want pool-id", poolID)
					}
					return []domain.GlobalPredictionDefinition{definition}, nil
				},
			})
			service.now = func() time.Time { return now }

			_, err := service.SaveGlobalPredictionResult(context.Background(), ports.SaveGlobalPredictionResultInput{
				PoolID:         "pool-id",
				UserID:         "admin-id",
				DefinitionCode: domain.ScoringRuleGlobalYellowRange,
				ValueNumber:    &resultNumber,
			})
			if !errors.Is(err, domain.ErrPredictionStillOpen) {
				t.Fatalf("err = %v, want ErrPredictionStillOpen", err)
			}
		})
	}
}

func TestGlobalPredictionMatchesNormalizesText(t *testing.T) {
	if !globalPredictionMatches(
		domain.GlobalPrediction{
			DefinitionID: "definition-id",
			Code:         domain.ScoringRuleGlobalChampion,
			ValueType:    domain.GlobalPredictionValueTypeTeam,
			ValueText:    " Mexico ",
		},
		domain.GlobalPredictionResult{
			DefinitionID: "definition-id",
			Code:         domain.ScoringRuleGlobalChampion,
			ValueType:    domain.GlobalPredictionValueTypeTeam,
			ValueText:    "México",
		},
		nil,
	) {
		t.Fatalf("globalPredictionMatches should normalize accents, spaces and case")
	}
}

func globalPredictionTemplateExists(templates []domain.GlobalPredictionTemplate, code string) bool {
	for _, template := range templates {
		if template.Code == code {
			return true
		}
	}

	return false
}

func TestPredictionServiceSaveMatchResultCalculatesPointEvents(t *testing.T) {
	now := time.Date(2026, time.June, 11, 22, 0, 0, 0, time.UTC)
	matchStartsAt := time.Date(2026, time.June, 11, 19, 0, 0, 0, time.UTC)
	var savedResult domain.MatchResult
	var savedEvents []domain.PointEvent
	var snapshotEntries []domain.PredictionSnapshotEntry
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			if id != "pool-id" || userID != "admin-id" {
				t.Fatalf("GetByIDForUser = %q/%q, want pool-id/admin-id", id, userID)
			}
			return domain.Pool{
				ID:              id,
				TournamentID:    "tournament-id",
				CurrentUserRole: domain.PoolParticipantRoleAdmin,
				Participants: []domain.PoolParticipant{
					{UserID: "user-exact", UserName: "Exact"},
					{UserID: "user-difference", UserName: "Difference"},
					{UserID: "user-result", Username: "result"},
					{UserID: "user-wrong", UserName: "Wrong"},
					{UserID: "user-missing", UserName: "Missing"},
				},
			}, nil
		},
		listScoring: func(_ context.Context, poolID string) ([]domain.ScoringRule, error) {
			if poolID != "pool-id" {
				t.Fatalf("ListScoringRules pool = %q, want pool-id", poolID)
			}
			return domain.DefaultScoringRules(), nil
		},
	}, predictionRepositoryStub{
		getMatch: func(_ context.Context, tournamentID string, matchID string) (domain.Match, error) {
			if tournamentID != "tournament-id" || matchID != "match-id" {
				t.Fatalf("GetMatch = %q/%q, want tournament-id/match-id", tournamentID, matchID)
			}
			return domain.Match{ID: matchID, TournamentID: tournamentID, StartsAt: matchStartsAt}, nil
		},
		listByMatch: func(_ context.Context, poolID string, matchID string) ([]domain.Prediction, error) {
			if poolID != "pool-id" || matchID != "match-id" {
				t.Fatalf("ListByPoolMatch = %q/%q, want pool-id/match-id", poolID, matchID)
			}
			return []domain.Prediction{
				{ID: "prediction-exact", PoolID: poolID, UserID: "user-exact", MatchID: matchID, HomeScore: 2, AwayScore: 1, CreatedAt: now.Add(-time.Hour), UpdatedAt: now.Add(-time.Hour)},
				{ID: "prediction-difference", PoolID: poolID, UserID: "user-difference", MatchID: matchID, HomeScore: 1, AwayScore: 0, CreatedAt: now.Add(-time.Hour), UpdatedAt: now.Add(-time.Hour)},
				{ID: "prediction-result", PoolID: poolID, UserID: "user-result", MatchID: matchID, HomeScore: 3, AwayScore: 1, CreatedAt: now.Add(-time.Hour), UpdatedAt: now.Add(-time.Hour)},
				{ID: "prediction-wrong", PoolID: poolID, UserID: "user-wrong", MatchID: matchID, HomeScore: 0, AwayScore: 2, CreatedAt: now.Add(-time.Hour), UpdatedAt: now.Add(-time.Hour)},
			}, nil
		},
		ensureSnapshot: func(_ context.Context, poolID string, matchID string, closesAt time.Time, generatedAt time.Time, checksum string, entries []domain.PredictionSnapshotEntry) (domain.PredictionSnapshot, error) {
			if poolID != "pool-id" || matchID != "match-id" || !closesAt.Equal(matchStartsAt) || !generatedAt.Equal(now) || checksum == "" {
				t.Fatalf("EnsurePredictionSnapshot input = %q/%q/%s/%s/%q", poolID, matchID, closesAt, generatedAt, checksum)
			}
			snapshotEntries = entries
			return domain.PredictionSnapshot{ID: "snapshot-id", PoolID: poolID, MatchID: matchID, GeneratedAt: generatedAt, RowCount: len(entries), Checksum: checksum, Entries: entries}, nil
		},
		saveResult: func(_ context.Context, poolID string, result domain.MatchResult, recordedBy string, events []domain.PointEvent, standingGroupID string, underdogBonus *domain.MatchUnderdogBonus) (domain.MatchResult, error) {
			if poolID != "pool-id" || recordedBy != "admin-id" {
				t.Fatalf("SaveMatchResultWithPointEvents pool/recordedBy = %q/%q", poolID, recordedBy)
			}
			if standingGroupID != "prediction-group-stage-pending-general" {
				t.Fatalf("SaveMatchResultWithPointEvents standing group = %q", standingGroupID)
			}
			if underdogBonus != nil {
				t.Fatalf("SaveMatchResultWithPointEvents underdog bonus = %#v, want nil", underdogBonus)
			}
			savedResult = result
			savedEvents = events
			return result, nil
		},
	})
	service.now = func() time.Time { return now }

	result, err := service.SaveMatchResult(context.Background(), ports.SaveMatchResultInput{
		PoolID:    " pool-id ",
		UserID:    " admin-id ",
		MatchID:   " match-id ",
		HomeScore: 2,
		AwayScore: 1,
	})
	if err != nil {
		t.Fatalf("SaveMatchResult returned error: %v", err)
	}

	if result.PoolID != "pool-id" || result.MatchID != "match-id" || result.ResultStatus != "final" || !result.RecordedAt.Equal(now) {
		t.Fatalf("SaveMatchResult returned unexpected result: %#v", result)
	}
	if savedResult.HomeScore != 2 || savedResult.AwayScore != 1 {
		t.Fatalf("SaveMatchResult saved unexpected result: %#v", savedResult)
	}
	if len(snapshotEntries) != 5 || !snapshotEntries[0].HasPrediction || snapshotEntries[0].ParticipantName != "Exact" || snapshotEntries[4].HasPrediction || snapshotEntries[4].ParticipantName != "Missing" {
		t.Fatalf("SaveMatchResult snapshot entries = %#v, want four predictions and one missing", snapshotEntries)
	}
	if len(savedEvents) != 3 {
		t.Fatalf("SaveMatchResult saved events = %#v, want 3", savedEvents)
	}
	if savedEvents[0].PredictionID != "prediction-exact" || savedEvents[0].RuleCode != domain.ScoringRuleExactScore || savedEvents[0].Points != 5 || savedEvents[0].Explanation != "Marcador exacto" {
		t.Fatalf("unexpected exact event: %#v", savedEvents[0])
	}
	if savedEvents[1].PredictionID != "prediction-difference" || savedEvents[1].RuleCode != domain.ScoringRuleScoreDifference || savedEvents[1].Points != 2 || savedEvents[1].Explanation != "Diferencia correcta" {
		t.Fatalf("unexpected difference event: %#v", savedEvents[1])
	}
	if savedEvents[2].PredictionID != "prediction-result" || savedEvents[2].RuleCode != domain.ScoringRuleMatchResult || savedEvents[2].Points != 3 || savedEvents[2].Explanation != "Resultado correcto" {
		t.Fatalf("unexpected result event: %#v", savedEvents[2])
	}
}

func TestScoreMatchPredictionsSupportsOutcomeOnlyAndCumulativeMode(t *testing.T) {
	now := time.Date(2026, time.June, 11, 22, 0, 0, 0, time.UTC)
	pool := domain.Pool{
		ID:                     "pool-id",
		MatchResultScoringMode: domain.MatchResultScoringModeCumulative,
	}
	settings := domain.EffectiveMatchPredictionSettings{
		MatchResultScoringMode: domain.MatchResultScoringModeCumulative,
	}
	events := scoreMatchPredictions(pool, []domain.Prediction{
		{
			ID:        "prediction-exact",
			UserID:    "user-exact",
			HasScore:  true,
			HomeScore: 2,
			AwayScore: 1,
			Outcome:   domain.MatchOutcomeHome,
		},
		{
			ID:        "prediction-difference",
			UserID:    "user-difference",
			HasScore:  true,
			HomeScore: 1,
			AwayScore: 0,
			Outcome:   domain.MatchOutcomeHome,
		},
		{
			ID:      "prediction-outcome",
			UserID:  "user-outcome",
			Outcome: domain.MatchOutcomeHome,
		},
		{
			ID:      "prediction-wrong",
			UserID:  "user-wrong",
			Outcome: domain.MatchOutcomeDraw,
		},
	}, domain.MatchResult{PoolID: "pool-id", MatchID: "match-id", HomeScore: 2, AwayScore: 1}, domain.DefaultScoringRules(), nil, settings, now)

	if len(events) != 5 {
		t.Fatalf("scoreMatchPredictions events = %#v, want exact, difference and cumulative results", events)
	}
	if events[0].PredictionID != "prediction-exact" || events[0].RuleCode != domain.ScoringRuleExactScore {
		t.Fatalf("first event = %#v, want exact score", events[0])
	}
	if events[1].PredictionID != "prediction-exact" || events[1].RuleCode != domain.ScoringRuleMatchResult {
		t.Fatalf("second event = %#v, want cumulative match result for exact prediction", events[1])
	}
	if events[2].PredictionID != "prediction-difference" || events[2].RuleCode != domain.ScoringRuleScoreDifference {
		t.Fatalf("third event = %#v, want score difference", events[2])
	}
	if events[3].PredictionID != "prediction-difference" || events[3].RuleCode != domain.ScoringRuleMatchResult {
		t.Fatalf("fourth event = %#v, want cumulative match result for difference prediction", events[3])
	}
	if events[4].PredictionID != "prediction-outcome" || events[4].RuleCode != domain.ScoringRuleMatchResult {
		t.Fatalf("fifth event = %#v, want outcome-only match result", events[4])
	}
}

func TestScoreMatchPredictionsAddsUnderdogBonus(t *testing.T) {
	now := time.Date(2026, time.June, 11, 22, 0, 0, 0, time.UTC)
	pool := domain.Pool{
		ID:                     "pool-id",
		MatchResultScoringMode: domain.MatchResultScoringModeExclusive,
	}
	rules := []domain.ScoringRule{
		{Code: domain.ScoringRuleExactScore, Points: 5, Enabled: true},
		{Code: domain.ScoringRuleMatchResult, Points: 3, Enabled: true},
		{Code: domain.ScoringRuleUnderdogBonus, Points: 2, Enabled: true},
	}
	settings := domain.EffectiveMatchPredictionSettings{
		MatchResultScoringMode: domain.MatchResultScoringModeExclusive,
		UnderdogBonusEnabled:   true,
		UnderdogBonusPoints:    2,
	}
	events := scoreMatchPredictions(pool, []domain.Prediction{
		{
			ID:        "prediction-exact",
			UserID:    "user-exact",
			HasScore:  true,
			HomeScore: 0,
			AwayScore: 1,
			Outcome:   domain.MatchOutcomeAway,
		},
		{
			ID:      "prediction-outcome",
			UserID:  "user-outcome",
			Outcome: domain.MatchOutcomeAway,
		},
		{
			ID:      "prediction-favorite",
			UserID:  "user-favorite",
			Outcome: domain.MatchOutcomeHome,
		},
	}, domain.MatchResult{PoolID: "pool-id", MatchID: "match-id", HomeScore: 0, AwayScore: 1}, rules, &domain.MatchUnderdogBonus{
		PoolID:  "pool-id",
		MatchID: "match-id",
		Enabled: true,
		Outcome: domain.MatchOutcomeAway,
		Source:  "manual",
	}, settings, now)

	if len(events) != 4 {
		t.Fatalf("scoreMatchPredictions events = %#v, want exact, two underdog bonuses and outcome result", events)
	}
	if events[0].PredictionID != "prediction-exact" || events[0].RuleCode != domain.ScoringRuleExactScore {
		t.Fatalf("first event = %#v, want exact score", events[0])
	}
	if events[1].PredictionID != "prediction-exact" || events[1].RuleCode != domain.ScoringRuleUnderdogBonus || events[1].Points != 2 {
		t.Fatalf("second event = %#v, want underdog bonus for exact prediction", events[1])
	}
	if events[2].PredictionID != "prediction-outcome" || events[2].RuleCode != domain.ScoringRuleMatchResult {
		t.Fatalf("third event = %#v, want match result for outcome prediction", events[2])
	}
	if events[3].PredictionID != "prediction-outcome" || events[3].RuleCode != domain.ScoringRuleUnderdogBonus || events[3].Explanation != "Bonus sorpresa: visitante" {
		t.Fatalf("fourth event = %#v, want underdog bonus for outcome prediction", events[3])
	}
}

func TestPredictionServiceSaveMatchResultCalculatesStandingPointEvents(t *testing.T) {
	now := time.Date(2026, time.June, 15, 22, 0, 0, 0, time.UTC)
	matchStartsAt := time.Date(2026, time.June, 15, 19, 0, 0, 0, time.UTC)
	groupID := "prediction-group-group-stage-group-a"
	var savedEvents []domain.PointEvent
	var savedStandingGroupID string
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			return domain.Pool{
				ID:              id,
				TournamentID:    "tournament-id",
				CurrentUserRole: domain.PoolParticipantRoleAdmin,
			}, nil
		},
		listScoring: func(context.Context, string) ([]domain.ScoringRule, error) {
			return domain.DefaultScoringRules(), nil
		},
	}, predictionRepositoryStub{
		getMatch: func(context.Context, string, string) (domain.Match, error) {
			return domain.Match{
				ID:           "match-3",
				TournamentID: "tournament-id",
				StageID:      "group-stage",
				GroupID:      "group-a",
				HomeTeam:     domain.Team{ID: "team-b"},
				AwayTeam:     domain.Team{ID: "team-c"},
				StartsAt:     matchStartsAt,
			}, nil
		},
		listByMatch: func(context.Context, string, string) ([]domain.Prediction, error) {
			return []domain.Prediction{}, nil
		},
		groupStandings: func(_ context.Context, poolID string, requestedGroupID string) ([]domain.StandingPrediction, error) {
			if poolID != "pool-id" || requestedGroupID != groupID {
				t.Fatalf("ListStandingsByPoolGroup = %q/%q, want pool-id/%s", poolID, requestedGroupID, groupID)
			}
			return []domain.StandingPrediction{
				{ID: "standing-perfect", PoolID: "pool-id", UserID: "user-perfect", GroupID: groupID, TeamIDs: []string{"team-a", "team-b", "team-c"}},
				{ID: "standing-partial", PoolID: "pool-id", UserID: "user-partial", GroupID: groupID, TeamIDs: []string{"team-b", "team-a", "team-c"}},
				{ID: "standing-wrong", PoolID: "pool-id", UserID: "user-wrong", GroupID: groupID, TeamIDs: []string{"team-c", "team-a", "team-b"}},
			}, nil
		},
		matches: func(context.Context, string) ([]domain.Match, error) {
			return []domain.Match{
				{
					ID:       "match-1",
					StageID:  "group-stage",
					GroupID:  "group-a",
					HomeTeam: domain.Team{ID: "team-a"},
					AwayTeam: domain.Team{ID: "team-b"},
					StartsAt: matchStartsAt.Add(-48 * time.Hour),
				},
				{
					ID:       "match-2",
					StageID:  "group-stage",
					GroupID:  "group-a",
					HomeTeam: domain.Team{ID: "team-a"},
					AwayTeam: domain.Team{ID: "team-c"},
					StartsAt: matchStartsAt.Add(-24 * time.Hour),
				},
				{
					ID:       "match-3",
					StageID:  "group-stage",
					GroupID:  "group-a",
					HomeTeam: domain.Team{ID: "team-b"},
					AwayTeam: domain.Team{ID: "team-c"},
					StartsAt: matchStartsAt,
				},
			}, nil
		},
		matchResults: func(context.Context, string) ([]domain.MatchResult, error) {
			return []domain.MatchResult{
				{PoolID: "pool-id", MatchID: "match-1", HomeScore: 2, AwayScore: 0, ResultStatus: "final", RecordedAt: now.Add(-48 * time.Hour)},
				{PoolID: "pool-id", MatchID: "match-2", HomeScore: 1, AwayScore: 1, ResultStatus: "final", RecordedAt: now.Add(-24 * time.Hour)},
			}, nil
		},
		saveResult: func(_ context.Context, _ string, result domain.MatchResult, _ string, events []domain.PointEvent, standingGroupID string, _ *domain.MatchUnderdogBonus) (domain.MatchResult, error) {
			savedEvents = events
			savedStandingGroupID = standingGroupID
			return result, nil
		},
	})
	service.now = func() time.Time { return now }

	_, err := service.SaveMatchResult(context.Background(), ports.SaveMatchResultInput{
		PoolID:    "pool-id",
		UserID:    "admin-id",
		MatchID:   "match-3",
		HomeScore: 3,
		AwayScore: 0,
	})
	if err != nil {
		t.Fatalf("SaveMatchResult returned error: %v", err)
	}

	if savedStandingGroupID != groupID {
		t.Fatalf("standing group = %q, want %q", savedStandingGroupID, groupID)
	}
	if len(savedEvents) != 2 {
		t.Fatalf("saved standing events = %#v, want two events", savedEvents)
	}
	if savedEvents[0].StandingPredictionID != "standing-perfect" || savedEvents[0].PredictionID != "" || savedEvents[0].RuleCode != domain.ScoringRuleGroupPositionExact || savedEvents[0].Points != 6 || savedEvents[0].Explanation != "3 posiciones exactas de grupo" {
		t.Fatalf("unexpected perfect standing event: %#v", savedEvents[0])
	}
	if savedEvents[1].StandingPredictionID != "standing-partial" || savedEvents[1].PredictionID != "" || savedEvents[1].RuleCode != domain.ScoringRuleGroupPositionExact || savedEvents[1].Points != 2 || savedEvents[1].Explanation != "1 posicion exacta de grupo" {
		t.Fatalf("unexpected partial standing event: %#v", savedEvents[1])
	}
}

func TestPredictionServiceSaveMatchResultSkipsStandingPointEventsWhenTieIsUnresolved(t *testing.T) {
	now := time.Date(2026, time.June, 15, 22, 0, 0, 0, time.UTC)
	matchStartsAt := time.Date(2026, time.June, 15, 19, 0, 0, 0, time.UTC)
	groupID := "prediction-group-group-stage-group-a"
	var savedEvents []domain.PointEvent
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			return domain.Pool{
				ID:              id,
				TournamentID:    "tournament-id",
				CurrentUserRole: domain.PoolParticipantRoleAdmin,
			}, nil
		},
		listScoring: func(context.Context, string) ([]domain.ScoringRule, error) {
			return domain.DefaultScoringRules(), nil
		},
	}, predictionRepositoryStub{
		getMatch: func(context.Context, string, string) (domain.Match, error) {
			return domain.Match{
				ID:           "match-1",
				TournamentID: "tournament-id",
				StageID:      "group-stage",
				GroupID:      "group-a",
				HomeTeam:     domain.Team{ID: "team-a"},
				AwayTeam:     domain.Team{ID: "team-b"},
				StartsAt:     matchStartsAt,
			}, nil
		},
		listByMatch: func(context.Context, string, string) ([]domain.Prediction, error) {
			return []domain.Prediction{}, nil
		},
		groupStandings: func(context.Context, string, string) ([]domain.StandingPrediction, error) {
			return []domain.StandingPrediction{
				{ID: "standing-id", PoolID: "pool-id", UserID: "user-id", GroupID: groupID, TeamIDs: []string{"team-a", "team-b"}},
			}, nil
		},
		matches: func(context.Context, string) ([]domain.Match, error) {
			return []domain.Match{
				{
					ID:       "match-1",
					StageID:  "group-stage",
					GroupID:  "group-a",
					HomeTeam: domain.Team{ID: "team-a"},
					AwayTeam: domain.Team{ID: "team-b"},
					StartsAt: matchStartsAt,
				},
			}, nil
		},
		matchResults: func(context.Context, string) ([]domain.MatchResult, error) {
			return []domain.MatchResult{}, nil
		},
		saveResult: func(_ context.Context, _ string, result domain.MatchResult, _ string, events []domain.PointEvent, _ string, _ *domain.MatchUnderdogBonus) (domain.MatchResult, error) {
			savedEvents = events
			return result, nil
		},
	})
	service.now = func() time.Time { return now }

	_, err := service.SaveMatchResult(context.Background(), ports.SaveMatchResultInput{
		PoolID:    "pool-id",
		UserID:    "admin-id",
		MatchID:   "match-1",
		HomeScore: 0,
		AwayScore: 0,
	})
	if err != nil {
		t.Fatalf("SaveMatchResult returned error: %v", err)
	}
	if len(savedEvents) != 0 {
		t.Fatalf("SaveMatchResult should not score unresolved standing tie, got %#v", savedEvents)
	}
}

func TestPredictionServiceSaveMatchResultErrors(t *testing.T) {
	repositoryErr := errors.New("repository failed")
	now := time.Date(2026, time.June, 11, 22, 0, 0, 0, time.UTC)
	closedMatchStartsAt := time.Date(2026, time.June, 11, 19, 0, 0, 0, time.UTC)
	tests := []struct {
		name        string
		input       ports.SaveMatchResultInput
		pools       ports.PoolRepository
		predictions ports.PredictionRepository
		wantErr     error
	}{
		{
			name:    "invalid input",
			input:   ports.SaveMatchResultInput{},
			pools:   predictionPoolRepositoryStub{},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name:    "invalid status",
			input:   ports.SaveMatchResultInput{PoolID: "pool-id", UserID: "admin-id", MatchID: "match-id", ResultStatus: "draft"},
			pools:   predictionPoolRepositoryStub{},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name:  "not admin",
			input: ports.SaveMatchResultInput{PoolID: "pool-id", UserID: "user-id", MatchID: "match-id"},
			pools: predictionPoolRepositoryStub{get: func(context.Context, string, string) (domain.Pool, error) {
				return domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleParticipant}, nil
			}},
			wantErr: domain.ErrForbidden,
		},
		{
			name:  "pool error",
			input: ports.SaveMatchResultInput{PoolID: "pool-id", UserID: "admin-id", MatchID: "match-id"},
			pools: predictionPoolRepositoryStub{get: func(context.Context, string, string) (domain.Pool, error) {
				return domain.Pool{}, domain.ErrPoolNotFound
			}},
			wantErr: domain.ErrPoolNotFound,
		},
		{
			name:  "invalid closure rule",
			input: ports.SaveMatchResultInput{PoolID: "pool-id", UserID: "admin-id", MatchID: "match-id"},
			pools: predictionPoolRepositoryStub{get: func(context.Context, string, string) (domain.Pool, error) {
				return domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleAdmin, PredictionCloseHoursBefore: -1}, nil
			}},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name:  "match error",
			input: ports.SaveMatchResultInput{PoolID: "pool-id", UserID: "admin-id", MatchID: "match-id"},
			pools: predictionPoolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return domain.Pool{ID: "pool-id", TournamentID: "tournament-id", CurrentUserRole: domain.PoolParticipantRoleAdmin}, nil
				},
			},
			predictions: predictionRepositoryStub{getMatch: func(context.Context, string, string) (domain.Match, error) {
				return domain.Match{}, domain.ErrMatchNotFound
			}},
			wantErr: domain.ErrMatchNotFound,
		},
		{
			name:  "zero match start",
			input: ports.SaveMatchResultInput{PoolID: "pool-id", UserID: "admin-id", MatchID: "match-id"},
			pools: predictionPoolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return domain.Pool{ID: "pool-id", TournamentID: "tournament-id", CurrentUserRole: domain.PoolParticipantRoleAdmin}, nil
				},
			},
			predictions: predictionRepositoryStub{getMatch: func(context.Context, string, string) (domain.Match, error) {
				return domain.Match{ID: "match-id"}, nil
			}},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name:  "open match",
			input: ports.SaveMatchResultInput{PoolID: "pool-id", UserID: "admin-id", MatchID: "match-id"},
			pools: predictionPoolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return domain.Pool{ID: "pool-id", TournamentID: "tournament-id", CurrentUserRole: domain.PoolParticipantRoleAdmin}, nil
				},
			},
			predictions: predictionRepositoryStub{getMatch: func(context.Context, string, string) (domain.Match, error) {
				return domain.Match{ID: "match-id", StartsAt: now.Add(time.Hour)}, nil
			}},
			wantErr: domain.ErrPredictionStillOpen,
		},
		{
			name:  "scoring rules error",
			input: ports.SaveMatchResultInput{PoolID: "pool-id", UserID: "admin-id", MatchID: "match-id"},
			pools: predictionPoolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return domain.Pool{ID: "pool-id", TournamentID: "tournament-id", CurrentUserRole: domain.PoolParticipantRoleAdmin}, nil
				},
				listScoring: func(context.Context, string) ([]domain.ScoringRule, error) {
					return nil, repositoryErr
				},
			},
			predictions: predictionRepositoryStub{getMatch: func(context.Context, string, string) (domain.Match, error) {
				return domain.Match{ID: "match-id", StartsAt: closedMatchStartsAt}, nil
			}},
			wantErr: repositoryErr,
		},
		{
			name:  "predictions error",
			input: ports.SaveMatchResultInput{PoolID: "pool-id", UserID: "admin-id", MatchID: "match-id"},
			pools: predictionPoolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return domain.Pool{ID: "pool-id", TournamentID: "tournament-id", CurrentUserRole: domain.PoolParticipantRoleAdmin}, nil
				},
				listScoring: func(context.Context, string) ([]domain.ScoringRule, error) {
					return domain.DefaultScoringRules(), nil
				},
			},
			predictions: predictionRepositoryStub{
				getMatch: func(context.Context, string, string) (domain.Match, error) {
					return domain.Match{ID: "match-id", StartsAt: closedMatchStartsAt}, nil
				},
				listByMatch: func(context.Context, string, string) ([]domain.Prediction, error) {
					return nil, repositoryErr
				},
			},
			wantErr: repositoryErr,
		},
		{
			name:  "save error",
			input: ports.SaveMatchResultInput{PoolID: "pool-id", UserID: "admin-id", MatchID: "match-id"},
			pools: predictionPoolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return domain.Pool{ID: "pool-id", TournamentID: "tournament-id", CurrentUserRole: domain.PoolParticipantRoleAdmin}, nil
				},
				listScoring: func(context.Context, string) ([]domain.ScoringRule, error) {
					return domain.DefaultScoringRules(), nil
				},
			},
			predictions: predictionRepositoryStub{
				getMatch: func(context.Context, string, string) (domain.Match, error) {
					return domain.Match{ID: "match-id", StartsAt: closedMatchStartsAt}, nil
				},
				listByMatch: func(context.Context, string, string) ([]domain.Prediction, error) {
					return []domain.Prediction{}, nil
				},
				saveResult: func(context.Context, string, domain.MatchResult, string, []domain.PointEvent, string, *domain.MatchUnderdogBonus) (domain.MatchResult, error) {
					return domain.MatchResult{}, repositoryErr
				},
			},
			wantErr: repositoryErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.predictions == nil {
				tt.predictions = predictionRepositoryStub{}
			}
			service := NewPredictionService(tt.pools, tt.predictions)
			service.now = func() time.Time { return now }
			_, err := service.SaveMatchResult(context.Background(), tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("SaveMatchResult error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestPredictionServiceGeneratePredictionSnapshot(t *testing.T) {
	now := time.Date(2026, time.June, 11, 22, 0, 0, 0, time.UTC)
	matchStartsAt := time.Date(2026, time.June, 11, 19, 0, 0, 0, time.UTC)
	closesAt := matchStartsAt.Add(-6 * time.Hour)
	joinedAt := closesAt.Add(-24 * time.Hour)
	joinedAfterClose := closesAt.Add(time.Hour)
	var gotEntries []domain.PredictionSnapshotEntry
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(_ context.Context, poolID string, userID string) (domain.Pool, error) {
			if poolID != "pool-id" || userID != "admin-id" {
				t.Fatalf("GetByIDForUser = %q/%q, want pool-id/admin-id", poolID, userID)
			}
			return domain.Pool{
				ID:                         "pool-id",
				TournamentID:               "tournament-id",
				CurrentUserRole:            domain.PoolParticipantRoleAdmin,
				PredictionCloseHoursBefore: 6,
				Participants: []domain.PoolParticipant{
					{UserID: "user-predicted", UserName: "Predicted", JoinedAt: joinedAt},
					{UserID: "user-missing", Username: "missing", JoinedAt: joinedAt},
					{UserID: "user-late", UserName: "Late", JoinedAt: joinedAfterClose},
				},
			}, nil
		},
	}, predictionRepositoryStub{
		getMatch: func(_ context.Context, tournamentID string, matchID string) (domain.Match, error) {
			if tournamentID != "tournament-id" || matchID != "match-id" {
				t.Fatalf("GetMatch = %q/%q, want tournament-id/match-id", tournamentID, matchID)
			}
			return domain.Match{ID: "match-id", TournamentID: "tournament-id", StartsAt: matchStartsAt}, nil
		},
		listByMatch: func(_ context.Context, poolID string, matchID string) ([]domain.Prediction, error) {
			if poolID != "pool-id" || matchID != "match-id" {
				t.Fatalf("ListByPoolMatch = %q/%q, want pool-id/match-id", poolID, matchID)
			}
			return []domain.Prediction{
				{ID: "prediction-id", PoolID: poolID, UserID: "user-predicted", MatchID: matchID, HomeScore: 2, AwayScore: 1, CreatedAt: now.Add(-time.Hour), UpdatedAt: now.Add(-30 * time.Minute)},
			}, nil
		},
		ensureSnapshot: func(_ context.Context, poolID string, matchID string, closesAt time.Time, generatedAt time.Time, checksum string, entries []domain.PredictionSnapshotEntry) (domain.PredictionSnapshot, error) {
			if poolID != "pool-id" || matchID != "match-id" || !closesAt.Equal(matchStartsAt.Add(-6*time.Hour)) || !generatedAt.Equal(now) || checksum == "" {
				t.Fatalf("EnsurePredictionSnapshot input = %q/%q/%s/%s/%q", poolID, matchID, closesAt, generatedAt, checksum)
			}
			gotEntries = entries
			return domain.PredictionSnapshot{ID: "snapshot-id", PoolID: poolID, MatchID: matchID, GeneratedAt: generatedAt, RowCount: len(entries), Checksum: checksum, Entries: entries}, nil
		},
	})
	service.now = func() time.Time { return now }

	snapshot, err := service.GeneratePredictionSnapshot(context.Background(), " pool-id ", " admin-id ", " match-id ")
	if err != nil {
		t.Fatalf("GeneratePredictionSnapshot returned error: %v", err)
	}
	if snapshot.ID != "snapshot-id" || snapshot.RowCount != 2 {
		t.Fatalf("GeneratePredictionSnapshot returned unexpected snapshot: %#v", snapshot)
	}
	if len(gotEntries) != 2 ||
		gotEntries[0].UserID != "user-predicted" ||
		!gotEntries[0].HasPrediction ||
		gotEntries[0].HomeScore == nil ||
		*gotEntries[0].HomeScore != 2 ||
		gotEntries[1].UserID != "user-missing" ||
		gotEntries[1].HasPrediction ||
		gotEntries[1].ParticipantName != "missing" {
		t.Fatalf("GeneratePredictionSnapshot entries = %#v", gotEntries)
	}
}

func TestPredictionServiceGeneratePredictionSnapshotErrors(t *testing.T) {
	now := time.Date(2026, time.June, 11, 12, 0, 0, 0, time.UTC)

	_, err := NewPredictionService(predictionPoolRepositoryStub{}, predictionRepositoryStub{}).GeneratePredictionSnapshot(context.Background(), "", "admin-id", "match-id")
	if !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("blank input error = %v, want ErrUnauthorized", err)
	}

	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(context.Context, string, string) (domain.Pool, error) {
			return domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleParticipant}, nil
		},
	}, predictionRepositoryStub{})
	_, err = service.GeneratePredictionSnapshot(context.Background(), "pool-id", "user-id", "match-id")
	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("participant error = %v, want ErrForbidden", err)
	}

	service = NewPredictionService(predictionPoolRepositoryStub{
		get: func(context.Context, string, string) (domain.Pool, error) {
			return domain.Pool{ID: "pool-id", TournamentID: "tournament-id", CurrentUserRole: domain.PoolParticipantRoleAdmin, PredictionCloseHoursBefore: 6}, nil
		},
	}, predictionRepositoryStub{
		getMatch: func(context.Context, string, string) (domain.Match, error) {
			return domain.Match{ID: "match-id", StartsAt: now.Add(8 * time.Hour)}, nil
		},
	})
	service.now = func() time.Time { return now }
	_, err = service.GeneratePredictionSnapshot(context.Background(), "pool-id", "admin-id", "match-id")
	if !errors.Is(err, domain.ErrPredictionStillOpen) {
		t.Fatalf("open match error = %v, want ErrPredictionStillOpen", err)
	}
}

func TestPredictionServiceGetPredictionSnapshot(t *testing.T) {
	now := time.Date(2026, time.June, 11, 22, 0, 0, 0, time.UTC)
	matchStartsAt := time.Date(2026, time.June, 11, 19, 0, 0, 0, time.UTC)
	var gotEntries []domain.PredictionSnapshotEntry
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(_ context.Context, poolID string, userID string) (domain.Pool, error) {
			if poolID != "pool-id" || userID != "participant-id" {
				t.Fatalf("GetByIDForUser = %q/%q, want pool-id/participant-id", poolID, userID)
			}
			return domain.Pool{
				ID:                         "pool-id",
				TournamentID:               "tournament-id",
				CurrentUserRole:            domain.PoolParticipantRoleParticipant,
				PredictionCloseHoursBefore: 6,
				Participants: []domain.PoolParticipant{
					{UserID: "participant-id", UserName: "Participant", JoinedAt: matchStartsAt.Add(-24 * time.Hour)},
					{UserID: "missing-id", Username: "missing", JoinedAt: matchStartsAt.Add(-24 * time.Hour)},
				},
			}, nil
		},
	}, predictionRepositoryStub{
		getMatch: func(_ context.Context, tournamentID string, matchID string) (domain.Match, error) {
			if tournamentID != "tournament-id" || matchID != "match-id" {
				t.Fatalf("GetMatch = %q/%q, want tournament-id/match-id", tournamentID, matchID)
			}
			return domain.Match{ID: "match-id", TournamentID: "tournament-id", StartsAt: matchStartsAt}, nil
		},
		listByMatch: func(_ context.Context, poolID string, matchID string) ([]domain.Prediction, error) {
			if poolID != "pool-id" || matchID != "match-id" {
				t.Fatalf("ListByPoolMatch = %q/%q, want pool-id/match-id", poolID, matchID)
			}
			return []domain.Prediction{
				{ID: "prediction-id", PoolID: poolID, UserID: "participant-id", MatchID: matchID, HomeScore: 2, AwayScore: 1, CreatedAt: now.Add(-time.Hour), UpdatedAt: now.Add(-time.Hour)},
			}, nil
		},
		ensureSnapshot: func(_ context.Context, poolID string, matchID string, closesAt time.Time, generatedAt time.Time, checksum string, entries []domain.PredictionSnapshotEntry) (domain.PredictionSnapshot, error) {
			if poolID != "pool-id" || matchID != "match-id" || !closesAt.Equal(matchStartsAt.Add(-6*time.Hour)) || !generatedAt.Equal(now) || checksum == "" {
				t.Fatalf("EnsurePredictionSnapshot input = %q/%q/%s/%s/%q", poolID, matchID, closesAt, generatedAt, checksum)
			}
			gotEntries = entries
			return domain.PredictionSnapshot{ID: "snapshot-id", PoolID: poolID, MatchID: matchID, GeneratedAt: generatedAt, RowCount: len(entries), Checksum: checksum, Entries: entries}, nil
		},
	})
	service.now = func() time.Time { return now }

	snapshot, err := service.GetPredictionSnapshot(context.Background(), " pool-id ", " participant-id ", " match-id ")
	if err != nil {
		t.Fatalf("GetPredictionSnapshot returned error: %v", err)
	}
	if snapshot.ID != "snapshot-id" || snapshot.RowCount != 2 {
		t.Fatalf("GetPredictionSnapshot returned unexpected snapshot: %#v", snapshot)
	}
	if len(gotEntries) != 2 ||
		gotEntries[0].UserID != "participant-id" ||
		!gotEntries[0].HasPrediction ||
		gotEntries[1].UserID != "missing-id" ||
		gotEntries[1].HasPrediction {
		t.Fatalf("GetPredictionSnapshot entries = %#v", gotEntries)
	}
}

func TestPredictionServiceGetPredictionSnapshotRejectsOpenMatch(t *testing.T) {
	now := time.Date(2026, time.June, 11, 12, 0, 0, 0, time.UTC)
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(context.Context, string, string) (domain.Pool, error) {
			return domain.Pool{ID: "pool-id", TournamentID: "tournament-id", PredictionCloseHoursBefore: 6}, nil
		},
	}, predictionRepositoryStub{
		getMatch: func(context.Context, string, string) (domain.Match, error) {
			return domain.Match{ID: "match-id", StartsAt: now.Add(8 * time.Hour)}, nil
		},
	})
	service.now = func() time.Time { return now }

	_, err := service.GetPredictionSnapshot(context.Background(), "pool-id", "participant-id", "match-id")
	if !errors.Is(err, domain.ErrPredictionStillOpen) {
		t.Fatalf("GetPredictionSnapshot open match error = %v, want ErrPredictionStillOpen", err)
	}
}

func TestPredictionServiceListMatchResultAuditLogs(t *testing.T) {
	now := time.Date(2026, time.June, 11, 22, 0, 0, 0, time.UTC)
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(_ context.Context, poolID string, userID string) (domain.Pool, error) {
			if poolID != "pool-id" || userID != "admin-id" {
				t.Fatalf("GetByIDForUser = %q/%q, want pool-id/admin-id", poolID, userID)
			}
			return domain.Pool{ID: "pool-id", TournamentID: "tournament-id", CurrentUserRole: domain.PoolParticipantRoleAdmin}, nil
		},
	}, predictionRepositoryStub{
		getMatch: func(_ context.Context, tournamentID string, matchID string) (domain.Match, error) {
			if tournamentID != "tournament-id" || matchID != "match-id" {
				t.Fatalf("GetMatch = %q/%q, want tournament-id/match-id", tournamentID, matchID)
			}
			return domain.Match{ID: "match-id"}, nil
		},
		auditLogs: func(_ context.Context, poolID string, matchID string) ([]domain.MatchResultAuditLog, error) {
			if poolID != "pool-id" || matchID != "match-id" {
				t.Fatalf("ListMatchResultAuditLogs = %q/%q, want pool-id/match-id", poolID, matchID)
			}
			return []domain.MatchResultAuditLog{
				{
					ID:          "audit-id",
					PoolID:      poolID,
					MatchID:     matchID,
					ActorUserID: "admin-id",
					Action:      domain.MatchResultAuditActionUpdated,
					Current:     domain.MatchResultSnapshot{HomeScore: 2, AwayScore: 1, ResultStatus: "final"},
					CreatedAt:   now,
				},
			}, nil
		},
	})

	logs, err := service.ListMatchResultAuditLogs(context.Background(), " pool-id ", " admin-id ", " match-id ")
	if err != nil {
		t.Fatalf("ListMatchResultAuditLogs returned error: %v", err)
	}
	if len(logs) != 1 || logs[0].ID != "audit-id" || logs[0].Current.HomeScore != 2 {
		t.Fatalf("unexpected audit logs: %#v", logs)
	}
}

func TestPredictionServiceListMatchResultAuditLogsErrors(t *testing.T) {
	_, err := NewPredictionService(predictionPoolRepositoryStub{}, predictionRepositoryStub{}).ListMatchResultAuditLogs(context.Background(), "", "admin-id", "match-id")
	if !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("blank input error = %v, want ErrUnauthorized", err)
	}

	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(context.Context, string, string) (domain.Pool, error) {
			return domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleParticipant}, nil
		},
	}, predictionRepositoryStub{})
	_, err = service.ListMatchResultAuditLogs(context.Background(), "pool-id", "user-id", "match-id")
	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("participant error = %v, want ErrForbidden", err)
	}
}

func TestPredictionServiceListUserPredictions(t *testing.T) {
	now := time.Date(2026, time.June, 11, 12, 0, 0, 0, time.UTC)
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			if id != "pool-id" || userID != "user-id" {
				t.Fatalf("GetByIDForUser = %q/%q, want pool-id/user-id", id, userID)
			}
			return domain.Pool{ID: id}, nil
		},
	}, predictionRepositoryStub{
		list: func(_ context.Context, poolID string, userID string) ([]domain.Prediction, error) {
			if poolID != "pool-id" || userID != "user-id" {
				t.Fatalf("ListByPoolUser = %q/%q, want pool-id/user-id", poolID, userID)
			}
			return []domain.Prediction{{ID: "prediction-id", UpdatedAt: now}}, nil
		},
	})

	predictions, err := service.ListUserPredictions(context.Background(), " pool-id ", " user-id ")
	if err != nil {
		t.Fatalf("ListUserPredictions returned error: %v", err)
	}
	if len(predictions) != 1 || predictions[0].ID != "prediction-id" {
		t.Fatalf("unexpected predictions: %#v", predictions)
	}
}

func TestPredictionServiceListUserPredictionsErrors(t *testing.T) {
	_, err := NewPredictionService(predictionPoolRepositoryStub{}, predictionRepositoryStub{}).ListUserPredictions(context.Background(), "", "user-id")
	if !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("blank input error = %v, want ErrUnauthorized", err)
	}

	repositoryErr := errors.New("repository failed")
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(context.Context, string, string) (domain.Pool, error) {
			return domain.Pool{}, repositoryErr
		},
	}, predictionRepositoryStub{})
	_, err = service.ListUserPredictions(context.Background(), "pool-id", "user-id")
	if !errors.Is(err, repositoryErr) {
		t.Fatalf("pool error = %v, want %v", err, repositoryErr)
	}
}

func TestPredictionServiceGetPredictionSummary(t *testing.T) {
	now := time.Date(2026, time.June, 11, 12, 0, 0, 0, time.UTC)
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			if id != "pool-id" || userID != "user-id" {
				t.Fatalf("GetByIDForUser = %q/%q, want pool-id/user-id", id, userID)
			}
			return domain.Pool{ID: id, TournamentID: "tournament-id", PredictionCloseHoursBefore: 6}, nil
		},
	}, predictionRepositoryStub{
		matches: func(_ context.Context, tournamentID string) ([]domain.Match, error) {
			if tournamentID != "tournament-id" {
				t.Fatalf("ListMatches tournament = %q, want tournament-id", tournamentID)
			}
			return []domain.Match{
				{ID: "match-open-predicted", StartsAt: now.Add(7 * time.Hour)},
				{ID: "match-closed-predicted", StartsAt: now.Add(6 * time.Hour)},
				{ID: "match-open-missing", StartsAt: now.Add(8 * time.Hour)},
				{ID: "match-unscheduled"},
			}, nil
		},
		list: func(_ context.Context, poolID string, userID string) ([]domain.Prediction, error) {
			if poolID != "pool-id" || userID != "user-id" {
				t.Fatalf("ListByPoolUser = %q/%q, want pool-id/user-id", poolID, userID)
			}
			return []domain.Prediction{
				{ID: "prediction-1", MatchID: "match-open-predicted"},
				{ID: "prediction-2", MatchID: "match-closed-predicted"},
				{ID: "duplicate", MatchID: "match-open-predicted"},
				{ID: "stray", MatchID: "other-tournament-match"},
			}, nil
		},
		pointTotals: func(_ context.Context, poolID string, userID string) ([]domain.PredictionPointTotal, error) {
			if poolID != "pool-id" || userID != "user-id" {
				t.Fatalf("ListPointTotalsByPoolUser = %q/%q, want pool-id/user-id", poolID, userID)
			}
			return []domain.PredictionPointTotal{
				{PredictionID: "prediction-1", Points: 5, EventCount: 2},
				{PredictionID: "stray", Points: 9, EventCount: 1},
			}, nil
		},
	})
	service.now = func() time.Time { return now }

	summary, err := service.GetPredictionSummary(context.Background(), " pool-id ", " user-id ")
	if err != nil {
		t.Fatalf("GetPredictionSummary returned error: %v", err)
	}
	if summary.TotalMatches != 4 || summary.PredictedMatches != 2 || summary.MissingMatches != 2 {
		t.Fatalf("unexpected prediction summary totals: %#v", summary)
	}
	if summary.OpenMatches != 3 || summary.ClosedMatches != 1 || summary.ScoredMatches != 1 {
		t.Fatalf("unexpected prediction summary states: %#v", summary)
	}
}

func TestPredictionServiceGetPredictionSummaryErrors(t *testing.T) {
	repositoryErr := errors.New("repository failed")
	tests := []struct {
		name        string
		poolID      string
		userID      string
		pools       ports.PoolRepository
		predictions ports.PredictionRepository
		wantErr     error
	}{
		{
			name:        "blank input",
			poolID:      "",
			userID:      "user-id",
			pools:       predictionPoolRepositoryStub{},
			predictions: predictionRepositoryStub{},
			wantErr:     domain.ErrUnauthorized,
		},
		{
			name:   "pool error",
			poolID: "pool-id",
			userID: "user-id",
			pools: predictionPoolRepositoryStub{get: func(context.Context, string, string) (domain.Pool, error) {
				return domain.Pool{}, domain.ErrPoolNotFound
			}},
			predictions: predictionRepositoryStub{},
			wantErr:     domain.ErrPoolNotFound,
		},
		{
			name:   "invalid closure rule",
			poolID: "pool-id",
			userID: "user-id",
			pools: predictionPoolRepositoryStub{get: func(context.Context, string, string) (domain.Pool, error) {
				return domain.Pool{ID: "pool-id", PredictionCloseHoursBefore: domain.MaxPredictionCloseHoursBefore + 1}, nil
			}},
			predictions: predictionRepositoryStub{},
			wantErr:     domain.ErrInvalidInput,
		},
		{
			name:   "matches error",
			poolID: "pool-id",
			userID: "user-id",
			pools: predictionPoolRepositoryStub{get: func(context.Context, string, string) (domain.Pool, error) {
				return domain.Pool{ID: "pool-id", TournamentID: "tournament-id"}, nil
			}},
			predictions: predictionRepositoryStub{matches: func(context.Context, string) ([]domain.Match, error) {
				return nil, repositoryErr
			}},
			wantErr: repositoryErr,
		},
		{
			name:   "predictions error",
			poolID: "pool-id",
			userID: "user-id",
			pools: predictionPoolRepositoryStub{get: func(context.Context, string, string) (domain.Pool, error) {
				return domain.Pool{ID: "pool-id", TournamentID: "tournament-id"}, nil
			}},
			predictions: predictionRepositoryStub{
				matches: func(context.Context, string) ([]domain.Match, error) {
					return []domain.Match{{ID: "match-id"}}, nil
				},
				list: func(context.Context, string, string) ([]domain.Prediction, error) {
					return nil, repositoryErr
				},
			},
			wantErr: repositoryErr,
		},
		{
			name:   "point totals error",
			poolID: "pool-id",
			userID: "user-id",
			pools: predictionPoolRepositoryStub{get: func(context.Context, string, string) (domain.Pool, error) {
				return domain.Pool{ID: "pool-id", TournamentID: "tournament-id"}, nil
			}},
			predictions: predictionRepositoryStub{
				matches: func(context.Context, string) ([]domain.Match, error) {
					return []domain.Match{{ID: "match-id"}}, nil
				},
				list: func(context.Context, string, string) ([]domain.Prediction, error) {
					return []domain.Prediction{}, nil
				},
				pointTotals: func(context.Context, string, string) ([]domain.PredictionPointTotal, error) {
					return nil, repositoryErr
				},
			},
			wantErr: repositoryErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewPredictionService(tt.pools, tt.predictions).GetPredictionSummary(context.Background(), tt.poolID, tt.userID)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestPredictionServiceListUserPredictionStatuses(t *testing.T) {
	now := time.Date(2026, time.June, 11, 12, 0, 0, 0, time.UTC)
	recordedAt := now.Add(3 * time.Hour)
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			if id != "pool-id" || userID != "user-id" {
				t.Fatalf("GetByIDForUser = %q/%q, want pool-id/user-id", id, userID)
			}
			return domain.Pool{ID: id, TournamentID: "tournament-id", PredictionCloseHoursBefore: 6}, nil
		},
	}, predictionRepositoryStub{
		matches: func(_ context.Context, tournamentID string) ([]domain.Match, error) {
			if tournamentID != "tournament-id" {
				t.Fatalf("ListMatches tournament = %q, want tournament-id", tournamentID)
			}
			return []domain.Match{
				{ID: "match-pending", StartsAt: now.Add(8 * time.Hour)},
				{ID: "match-complete", StartsAt: now.Add(8 * time.Hour)},
				{ID: "match-closed", StartsAt: now.Add(6 * time.Hour)},
				{ID: "match-result", StartsAt: now.Add(-2 * time.Hour)},
				{ID: "match-scored", StartsAt: now.Add(-2 * time.Hour)},
				{
					ID:       "match-source",
					HomeTeam: domain.Team{ID: "team-a", Name: "Alpha", ShortName: "ALP"},
					AwayTeam: domain.Team{ID: "team-b", Name: "Beta", ShortName: "BET"},
					StartsAt: now.Add(-2 * time.Hour),
				},
				{ID: "match-target", StartsAt: now.Add(24 * time.Hour), HomeSlot: "W match-source"},
			}, nil
		},
		advancementRules: func(_ context.Context, tournamentID string) ([]domain.AdvancementRule, error) {
			if tournamentID != "tournament-id" {
				t.Fatalf("ListAdvancementRules tournament = %q, want tournament-id", tournamentID)
			}
			return []domain.AdvancementRule{
				{RuleType: domain.AdvancementRuleMatchWinner, SourceMatchID: "match-source", TargetMatchID: "match-target", TargetSlot: "home"},
			}, nil
		},
		list: func(_ context.Context, poolID string, userID string) ([]domain.Prediction, error) {
			if poolID != "pool-id" || userID != "user-id" {
				t.Fatalf("ListByPoolUser = %q/%q, want pool-id/user-id", poolID, userID)
			}
			return []domain.Prediction{
				{ID: "prediction-complete", MatchID: "match-complete"},
				{ID: "prediction-closed", MatchID: "match-closed"},
				{ID: "prediction-scored", MatchID: "match-scored"},
			}, nil
		},
		matchResults: func(_ context.Context, poolID string) ([]domain.MatchResult, error) {
			if poolID != "pool-id" {
				t.Fatalf("ListMatchResults pool = %q, want pool-id", poolID)
			}
			return []domain.MatchResult{
				{MatchID: "match-result", HomeScore: 1, AwayScore: 1, ResultStatus: "final", RecordedAt: recordedAt},
				{MatchID: "match-scored", HomeScore: 2, AwayScore: 0, ResultStatus: "final", RecordedAt: recordedAt},
				{MatchID: "match-source", HomeScore: 3, AwayScore: 1, ResultStatus: "final", RecordedAt: recordedAt},
			}, nil
		},
		pointTotals: func(_ context.Context, poolID string, userID string) ([]domain.PredictionPointTotal, error) {
			if poolID != "pool-id" || userID != "user-id" {
				t.Fatalf("ListPointTotalsByPoolUser = %q/%q, want pool-id/user-id", poolID, userID)
			}
			return []domain.PredictionPointTotal{
				{PredictionID: "prediction-complete", Points: 0, EventCount: 0},
				{PredictionID: "prediction-scored", Points: 5, EventCount: 2},
			}, nil
		},
	})
	service.now = func() time.Time { return now }

	statuses, err := service.ListUserPredictionStatuses(context.Background(), " pool-id ", " user-id ")
	if err != nil {
		t.Fatalf("ListUserPredictionStatuses returned error: %v", err)
	}
	if len(statuses) != 7 {
		t.Fatalf("statuses length = %d, want 7: %#v", len(statuses), statuses)
	}

	assertPredictionStatus(t, statuses[0], "match-pending", "", domain.PredictionMatchStatusPending, false, false, false, false, 0)
	assertPredictionStatus(t, statuses[1], "match-complete", "prediction-complete", domain.PredictionMatchStatusComplete, true, false, false, false, 0)
	assertPredictionStatus(t, statuses[2], "match-closed", "prediction-closed", domain.PredictionMatchStatusClosed, true, true, false, false, 0)
	assertPredictionStatus(t, statuses[3], "match-result", "", domain.PredictionMatchStatusOfficialResult, false, true, true, false, 0)
	assertPredictionStatus(t, statuses[4], "match-scored", "prediction-scored", domain.PredictionMatchStatusScored, true, true, true, true, 5)
	assertPredictionStatus(t, statuses[5], "match-source", "", domain.PredictionMatchStatusOfficialResult, false, true, true, false, 0)
	assertPredictionStatus(t, statuses[6], "match-target", "", domain.PredictionMatchStatusPending, false, false, false, false, 0)

	if statuses[3].OfficialResult == nil || statuses[3].OfficialResult.HomeScore != 1 || statuses[3].OfficialResult.AwayScore != 1 {
		t.Fatalf("official result not mapped: %#v", statuses[3].OfficialResult)
	}
	if statuses[4].OfficialResult == nil || statuses[4].OfficialResult.HomeScore != 2 || !statuses[4].OfficialResult.RecordedAt.Equal(recordedAt) {
		t.Fatalf("scored official result not mapped: %#v", statuses[4].OfficialResult)
	}
	if statuses[6].ResolvedHomeTeam.ID != "team-a" || statuses[6].ResolvedHomeTeam.ShortName != "ALP" {
		t.Fatalf("resolved home team not mapped: %#v", statuses[6].ResolvedHomeTeam)
	}
}

func TestPredictionServiceListUserPredictionStatusesUsesTournamentTiebreakers(t *testing.T) {
	now := time.Date(2026, time.June, 11, 12, 0, 0, 0, time.UTC)
	service := NewPredictionServiceWithTournaments(predictionPoolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			return domain.Pool{ID: id, TournamentID: "tournament-id", PredictionCloseHoursBefore: 6}, nil
		},
	}, predictionRepositoryStub{
		matches: func(context.Context, string) ([]domain.Match, error) {
			return []domain.Match{
				{ID: "m1", TournamentID: "tournament-id", StageID: "group-stage", GroupID: "group-a", HomeTeam: domain.Team{ID: "team-a"}, AwayTeam: domain.Team{ID: "team-c"}, StartsAt: now.Add(-2 * time.Hour)},
				{ID: "m2", TournamentID: "tournament-id", StageID: "group-stage", GroupID: "group-a", HomeTeam: domain.Team{ID: "team-a"}, AwayTeam: domain.Team{ID: "team-d"}, StartsAt: now.Add(-2 * time.Hour)},
				{ID: "m3", TournamentID: "tournament-id", StageID: "group-stage", GroupID: "group-a", HomeTeam: domain.Team{ID: "team-b"}, AwayTeam: domain.Team{ID: "team-c"}, StartsAt: now.Add(-2 * time.Hour)},
				{ID: "m4", TournamentID: "tournament-id", StageID: "group-stage", GroupID: "group-a", HomeTeam: domain.Team{ID: "team-b"}, AwayTeam: domain.Team{ID: "team-d"}, StartsAt: now.Add(-2 * time.Hour)},
				{ID: "round", TournamentID: "tournament-id", StartsAt: now.Add(24 * time.Hour), HomeSlotConfig: domain.MatchSlot{Type: domain.MatchSlotGroupPosition, SourceID: "group-a", Rank: 2}},
			}, nil
		},
		advancementRules: func(context.Context, string) ([]domain.AdvancementRule, error) {
			return []domain.AdvancementRule{{RuleType: domain.AdvancementRuleTopNPerGroup, FromStageID: "group-stage", Qualifiers: 2}}, nil
		},
		list: func(context.Context, string, string) ([]domain.Prediction, error) {
			return nil, nil
		},
		matchResults: func(context.Context, string) ([]domain.MatchResult, error) {
			return []domain.MatchResult{
				{MatchID: "m1", HomeScore: 1, AwayScore: 0, ResultStatus: domain.MatchResultStatusFinal},
				{MatchID: "m2", HomeScore: 0, AwayScore: 2, ResultStatus: domain.MatchResultStatusFinal},
				{MatchID: "m3", HomeScore: 2, AwayScore: 0, ResultStatus: domain.MatchResultStatusFinal},
				{MatchID: "m4", HomeScore: 0, AwayScore: 3, ResultStatus: domain.MatchResultStatusFinal},
			}, nil
		},
		pointTotals: func(context.Context, string, string) ([]domain.PredictionPointTotal, error) {
			return nil, nil
		},
	}, predictionTournamentRepositoryStub{
		getID: func(_ context.Context, id string) (domain.Tournament, error) {
			if id != "tournament-id" {
				t.Fatalf("GetByID tournament = %q, want tournament-id", id)
			}
			return domain.Tournament{
				ID: id,
				Tiebreakers: []domain.AdvancementTiebreaker{
					domain.AdvancementTiebreakerPoints,
					domain.AdvancementTiebreakerGoalDifference,
					domain.AdvancementTiebreakerGoalsAgainst,
				},
			}, nil
		},
	})
	service.now = func() time.Time { return now }

	statuses, err := service.ListUserPredictionStatuses(context.Background(), "pool-id", "user-id")
	if err != nil {
		t.Fatalf("ListUserPredictionStatuses returned error: %v", err)
	}

	if statuses[4].ResolvedHomeTeam.ID != "team-a" {
		t.Fatalf("resolved home team = %#v, want team-a from configured tiebreakers", statuses[4].ResolvedHomeTeam)
	}
}

func TestPredictionServiceListUserPredictionStatusesReturnsTournamentError(t *testing.T) {
	repositoryErr := errors.New("tournament failed")
	service := NewPredictionServiceWithTournaments(predictionPoolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			return domain.Pool{ID: id, TournamentID: "tournament-id", PredictionCloseHoursBefore: 6}, nil
		},
	}, predictionRepositoryStub{
		matches: func(context.Context, string) ([]domain.Match, error) {
			return nil, nil
		},
		advancementRules: func(context.Context, string) ([]domain.AdvancementRule, error) {
			return nil, nil
		},
		list: func(context.Context, string, string) ([]domain.Prediction, error) {
			return nil, nil
		},
		matchResults: func(context.Context, string) ([]domain.MatchResult, error) {
			return nil, nil
		},
		pointTotals: func(context.Context, string, string) ([]domain.PredictionPointTotal, error) {
			return nil, nil
		},
	}, predictionTournamentRepositoryStub{
		getID: func(context.Context, string) (domain.Tournament, error) {
			return domain.Tournament{}, repositoryErr
		},
	})

	_, err := service.ListUserPredictionStatuses(context.Background(), "pool-id", "user-id")
	if !errors.Is(err, repositoryErr) {
		t.Fatalf("err = %v, want tournament repository error", err)
	}
}

func TestPredictionServiceReplaceOfficialStandings(t *testing.T) {
	service := NewPredictionServiceWithTournaments(predictionPoolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			return domain.Pool{ID: id, TournamentID: "tournament-id", CurrentUserRole: domain.PoolParticipantRoleAdmin}, nil
		},
	}, predictionRepositoryStub{
		replaceOfficialStandings: func(_ context.Context, poolID string, tournamentID string, stageID string, groupID string, standings []domain.OfficialStanding, actorUserID string, reason string) ([]domain.OfficialStanding, error) {
			if poolID != "pool-id" || tournamentID != "tournament-id" || stageID != "group-stage" || groupID != "group-a" || actorUserID != "admin-id" || reason != "FIFA tiebreaker official decision" {
				t.Fatalf("replace official args = %q/%q/%q/%q/%q/%q", poolID, tournamentID, stageID, groupID, actorUserID, reason)
			}
			if len(standings) != 2 || standings[0].Team.ID != "team-b" || standings[0].Position != 1 || standings[1].Team.ID != "team-a" || standings[1].Position != 2 {
				t.Fatalf("unexpected standings: %#v", standings)
			}
			return standings, nil
		},
	}, predictionTournamentRepositoryStub{
		getID: func(context.Context, string) (domain.Tournament, error) {
			return domain.Tournament{
				ID: "tournament-id",
				Groups: []domain.Group{{
					ID: "group-a",
					Teams: []domain.Team{
						{ID: "team-a", Name: "Alpha"},
						{ID: "team-b", Name: "Beta"},
					},
				}},
			}, nil
		},
	})

	standings, err := service.ReplaceOfficialStandings(context.Background(), ports.ReplaceOfficialStandingsInput{
		PoolID:  " pool-id ",
		UserID:  " admin-id ",
		StageID: " group-stage ",
		GroupID: " group-a ",
		Reason:  " FIFA tiebreaker official decision ",
		Standings: []ports.OfficialStandingInput{
			{TeamID: "team-b", Position: 1},
			{TeamID: "team-a", Position: 2},
		},
	})
	if err != nil {
		t.Fatalf("ReplaceOfficialStandings returned error: %v", err)
	}
	if len(standings) != 2 {
		t.Fatalf("len(standings) = %d, want 2", len(standings))
	}
}

func TestPredictionServiceListUserPredictionStatusesErrors(t *testing.T) {
	repositoryErr := errors.New("repository failed")
	tests := []struct {
		name        string
		poolID      string
		userID      string
		pools       ports.PoolRepository
		predictions ports.PredictionRepository
		wantErr     error
	}{
		{
			name:        "blank input",
			poolID:      "",
			userID:      "user-id",
			pools:       predictionPoolRepositoryStub{},
			predictions: predictionRepositoryStub{},
			wantErr:     domain.ErrUnauthorized,
		},
		{
			name:   "pool error",
			poolID: "pool-id",
			userID: "user-id",
			pools: predictionPoolRepositoryStub{get: func(context.Context, string, string) (domain.Pool, error) {
				return domain.Pool{}, domain.ErrPoolNotFound
			}},
			predictions: predictionRepositoryStub{},
			wantErr:     domain.ErrPoolNotFound,
		},
		{
			name:   "invalid closure rule",
			poolID: "pool-id",
			userID: "user-id",
			pools: predictionPoolRepositoryStub{get: func(context.Context, string, string) (domain.Pool, error) {
				return domain.Pool{ID: "pool-id", PredictionCloseHoursBefore: domain.MaxPredictionCloseHoursBefore + 1}, nil
			}},
			predictions: predictionRepositoryStub{},
			wantErr:     domain.ErrInvalidInput,
		},
		{
			name:   "match results error",
			poolID: "pool-id",
			userID: "user-id",
			pools: predictionPoolRepositoryStub{get: func(context.Context, string, string) (domain.Pool, error) {
				return domain.Pool{ID: "pool-id", TournamentID: "tournament-id"}, nil
			}},
			predictions: predictionRepositoryStub{
				matches: func(context.Context, string) ([]domain.Match, error) {
					return []domain.Match{{ID: "match-id"}}, nil
				},
				list: func(context.Context, string, string) ([]domain.Prediction, error) {
					return []domain.Prediction{}, nil
				},
				matchResults: func(context.Context, string) ([]domain.MatchResult, error) {
					return nil, repositoryErr
				},
			},
			wantErr: repositoryErr,
		},
		{
			name:   "point totals error",
			poolID: "pool-id",
			userID: "user-id",
			pools: predictionPoolRepositoryStub{get: func(context.Context, string, string) (domain.Pool, error) {
				return domain.Pool{ID: "pool-id", TournamentID: "tournament-id"}, nil
			}},
			predictions: predictionRepositoryStub{
				matches: func(context.Context, string) ([]domain.Match, error) {
					return []domain.Match{{ID: "match-id"}}, nil
				},
				list: func(context.Context, string, string) ([]domain.Prediction, error) {
					return []domain.Prediction{}, nil
				},
				pointTotals: func(context.Context, string, string) ([]domain.PredictionPointTotal, error) {
					return nil, repositoryErr
				},
			},
			wantErr: repositoryErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewPredictionService(tt.pools, tt.predictions)

			_, err := service.ListUserPredictionStatuses(context.Background(), tt.poolID, tt.userID)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestPredictionServiceListPoolRanking(t *testing.T) {
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(_ context.Context, poolID string, userID string) (domain.Pool, error) {
			if poolID != "pool-id" || userID != "viewer-id" {
				t.Fatalf("GetByIDForUser = %q/%q, want pool-id/viewer-id", poolID, userID)
			}
			return domain.Pool{
				ID: "pool-id",
				Participants: []domain.PoolParticipant{
					{UserID: "user-a", Username: "ana"},
					{UserID: "user-b", Username: "ben"},
					{UserID: "user-c", Username: "cam"},
				},
			}, nil
		},
	}, predictionRepositoryStub{
		poolTotals: func(_ context.Context, poolID string) ([]domain.UserPointTotal, error) {
			if poolID != "pool-id" {
				t.Fatalf("ListPointTotalsByPool = %q, want pool-id", poolID)
			}
			return []domain.UserPointTotal{
				{UserID: "user-b", Points: 8, EventCount: 2},
				{UserID: "user-a", Points: 8, EventCount: 1},
				{UserID: "user-c", Points: 0, EventCount: 0},
			}, nil
		},
	})

	ranking, err := service.ListPoolRanking(context.Background(), " pool-id ", " viewer-id ")
	if err != nil {
		t.Fatalf("ListPoolRanking returned error: %v", err)
	}
	if len(ranking) != 3 {
		t.Fatalf("ranking length = %d, want 3: %#v", len(ranking), ranking)
	}
	if ranking[0].Participant.UserID != "user-a" || ranking[0].Position != 1 || ranking[0].Points != 8 {
		t.Fatalf("unexpected first ranking entry: %#v", ranking[0])
	}
	if ranking[1].Participant.UserID != "user-b" || ranking[1].Position != 1 || ranking[1].EventCount != 2 {
		t.Fatalf("unexpected second ranking entry: %#v", ranking[1])
	}
	if ranking[2].Participant.UserID != "user-c" || ranking[2].Position != 3 || ranking[2].Points != 0 {
		t.Fatalf("unexpected third ranking entry: %#v", ranking[2])
	}
}

func TestPredictionServiceListPoolRankingAppliesAutomaticTiebreakers(t *testing.T) {
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(_ context.Context, poolID string, userID string) (domain.Pool, error) {
			return domain.Pool{
				ID:               poolID,
				RankingTiePolicy: domain.RankingTiePolicyAutomatic,
				Participants: []domain.PoolParticipant{
					{UserID: "user-a", Username: "ana"},
					{UserID: "user-b", Username: "ben"},
				},
			}, nil
		},
		listTiebreakers: func(_ context.Context, poolID string) ([]domain.RankingTiebreaker, error) {
			if poolID != "pool-id" {
				t.Fatalf("ListRankingTiebreakers = %q, want pool-id", poolID)
			}
			return []domain.RankingTiebreaker{
				{Code: domain.RankingTiebreakerExactScore, Priority: 1, Enabled: true},
			}, nil
		},
	}, predictionRepositoryStub{
		poolTotals: func(_ context.Context, poolID string) ([]domain.UserPointTotal, error) {
			return []domain.UserPointTotal{
				{UserID: "user-a", Points: 8, EventCount: 2, RuleCounts: map[string]int{domain.ScoringRuleExactScore: 1}},
				{UserID: "user-b", Points: 8, EventCount: 2, RuleCounts: map[string]int{domain.ScoringRuleExactScore: 2}},
			}, nil
		},
	})

	ranking, err := service.ListPoolRanking(context.Background(), "pool-id", "viewer-id")
	if err != nil {
		t.Fatalf("ListPoolRanking returned error: %v", err)
	}
	if ranking[0].Participant.UserID != "user-b" || ranking[0].Position != 1 {
		t.Fatalf("unexpected first ranking entry: %#v", ranking[0])
	}
	if ranking[1].Participant.UserID != "user-a" || ranking[1].Position != 2 {
		t.Fatalf("unexpected second ranking entry: %#v", ranking[1])
	}
}

func TestPredictionServiceListPoolRankingAppliesManualTiebreakers(t *testing.T) {
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(_ context.Context, poolID string, userID string) (domain.Pool, error) {
			return domain.Pool{
				ID:               poolID,
				RankingTiePolicy: domain.RankingTiePolicyManual,
				Participants: []domain.PoolParticipant{
					{UserID: "user-a", Username: "ana"},
					{UserID: "user-b", Username: "ben"},
					{UserID: "user-c", Username: "cam"},
				},
			}, nil
		},
		listManualTies: func(_ context.Context, poolID string) ([]domain.RankingManualTiebreaker, error) {
			if poolID != "pool-id" {
				t.Fatalf("ListRankingManualTiebreakers = %q, want pool-id", poolID)
			}
			return []domain.RankingManualTiebreaker{
				{UserID: "user-b", Priority: 1},
				{UserID: "user-a", Priority: 2},
			}, nil
		},
	}, predictionRepositoryStub{
		poolTotals: func(_ context.Context, poolID string) ([]domain.UserPointTotal, error) {
			return []domain.UserPointTotal{
				{UserID: "user-a", Points: 8, EventCount: 2},
				{UserID: "user-b", Points: 8, EventCount: 1},
				{UserID: "user-c", Points: 8, EventCount: 3},
			}, nil
		},
	})

	ranking, err := service.ListPoolRanking(context.Background(), "pool-id", "viewer-id")
	if err != nil {
		t.Fatalf("ListPoolRanking returned error: %v", err)
	}
	if ranking[0].Participant.UserID != "user-b" || ranking[0].Position != 1 {
		t.Fatalf("unexpected first ranking entry: %#v", ranking[0])
	}
	if ranking[1].Participant.UserID != "user-a" || ranking[1].Position != 2 {
		t.Fatalf("unexpected second ranking entry: %#v", ranking[1])
	}
	if ranking[2].Participant.UserID != "user-c" || ranking[2].Position != 3 {
		t.Fatalf("unexpected third ranking entry: %#v", ranking[2])
	}
}

func TestPredictionServiceListUserPointDetails(t *testing.T) {
	now := time.Date(2026, time.June, 11, 22, 0, 0, 0, time.UTC)
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(_ context.Context, poolID string, userID string) (domain.Pool, error) {
			if poolID != "pool-id" || userID != "viewer-id" {
				t.Fatalf("GetByIDForUser = %q/%q, want pool-id/viewer-id", poolID, userID)
			}
			return domain.Pool{
				ID: "pool-id",
				Participants: []domain.PoolParticipant{
					{UserID: "viewer-id"},
					{UserID: "target-id"},
				},
			}, nil
		},
	}, predictionRepositoryStub{
		pointDetails: func(_ context.Context, poolID string, userID string) ([]domain.PointEventDetail, error) {
			if poolID != "pool-id" || userID != "target-id" {
				t.Fatalf("ListPointEventDetailsByPoolUser = %q/%q, want pool-id/target-id", poolID, userID)
			}
			return []domain.PointEventDetail{{UserID: userID, MatchID: "match-id", RuleCode: domain.ScoringRuleExactScore, Points: 5, CreatedAt: now}}, nil
		},
	})

	details, err := service.ListUserPointDetails(context.Background(), " pool-id ", " viewer-id ", " target-id ")
	if err != nil {
		t.Fatalf("ListUserPointDetails returned error: %v", err)
	}
	if len(details) != 1 || details[0].MatchID != "match-id" || details[0].Points != 5 {
		t.Fatalf("unexpected point details: %#v", details)
	}
}

func TestPredictionServiceRankingErrors(t *testing.T) {
	repositoryErr := errors.New("repository failed")
	_, err := NewPredictionService(predictionPoolRepositoryStub{}, predictionRepositoryStub{}).ListPoolRanking(context.Background(), "", "user-id")
	if !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("blank ranking input error = %v, want ErrUnauthorized", err)
	}

	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(context.Context, string, string) (domain.Pool, error) {
			return domain.Pool{ID: "pool-id"}, nil
		},
	}, predictionRepositoryStub{
		poolTotals: func(context.Context, string) ([]domain.UserPointTotal, error) {
			return nil, repositoryErr
		},
	})
	_, err = service.ListPoolRanking(context.Background(), "pool-id", "user-id")
	if !errors.Is(err, repositoryErr) {
		t.Fatalf("ranking repository error = %v, want %v", err, repositoryErr)
	}

	service = NewPredictionService(predictionPoolRepositoryStub{
		get: func(context.Context, string, string) (domain.Pool, error) {
			return domain.Pool{ID: "pool-id", Participants: []domain.PoolParticipant{{UserID: "viewer-id"}}}, nil
		},
	}, predictionRepositoryStub{})
	_, err = service.ListUserPointDetails(context.Background(), "pool-id", "viewer-id", "missing-id")
	if !errors.Is(err, domain.ErrUserNotFound) {
		t.Fatalf("missing target error = %v, want ErrUserNotFound", err)
	}
}

func TestPredictionServiceSaveStandingPrediction(t *testing.T) {
	now := time.Date(2026, time.June, 11, 12, 0, 0, 0, time.UTC)
	var gotPrediction domain.StandingPrediction
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			if id != "pool-id" || userID != "user-id" {
				t.Fatalf("GetByIDForUser = %q/%q, want pool-id/user-id", id, userID)
			}
			return domain.Pool{ID: id, TournamentID: "tournament-id", PredictionCloseHoursBefore: 6}, nil
		},
	}, predictionRepositoryStub{
		matches: func(_ context.Context, tournamentID string) ([]domain.Match, error) {
			if tournamentID != "tournament-id" {
				t.Fatalf("ListMatches tournament = %q, want tournament-id", tournamentID)
			}
			return standingPredictionMatches(), nil
		},
		upsertStanding: func(_ context.Context, prediction domain.StandingPrediction) (domain.StandingPrediction, error) {
			gotPrediction = prediction
			prediction.ID = "standing-id"
			return prediction, nil
		},
	})
	service.now = func() time.Time { return now }

	prediction, err := service.SaveStandingPrediction(context.Background(), ports.SaveStandingPredictionInput{
		PoolID:  " pool-id ",
		UserID:  " user-id ",
		GroupID: " prediction-group-group-stage-group-a ",
		TeamIDs: []string{" team-mexico ", " team-canada ", " team-usa "},
	})
	if err != nil {
		t.Fatalf("SaveStandingPrediction returned error: %v", err)
	}

	if prediction.ID != "standing-id" || prediction.GroupID != "prediction-group-group-stage-group-a" {
		t.Fatalf("unexpected standing prediction: %#v", prediction)
	}
	if gotPrediction.PoolID != "pool-id" || gotPrediction.UserID != "user-id" || gotPrediction.GroupID != "prediction-group-group-stage-group-a" {
		t.Fatalf("upsert standing prediction not normalized: %#v", gotPrediction)
	}
	if len(gotPrediction.TeamIDs) != 3 || gotPrediction.TeamIDs[0] != "team-mexico" || gotPrediction.TeamIDs[2] != "team-usa" {
		t.Fatalf("team ids not normalized: %#v", gotPrediction.TeamIDs)
	}
	if !gotPrediction.CreatedAt.Equal(now) || !gotPrediction.UpdatedAt.Equal(now) {
		t.Fatalf("upsert timestamps = %v/%v, want %v", gotPrediction.CreatedAt, gotPrediction.UpdatedAt, now)
	}
}

func TestPredictionServiceSaveStandingPredictionRejectsTeamsOutsideGroup(t *testing.T) {
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(context.Context, string, string) (domain.Pool, error) {
			return domain.Pool{ID: "pool-id", TournamentID: "tournament-id", PredictionCloseHoursBefore: 6}, nil
		},
	}, predictionRepositoryStub{
		matches: func(context.Context, string) ([]domain.Match, error) {
			return standingPredictionMatches(), nil
		},
	})

	tests := []ports.SaveStandingPredictionInput{
		{
			PoolID:  "pool-id",
			UserID:  "user-id",
			GroupID: "prediction-group-group-stage-missing",
			TeamIDs: []string{"team-mexico", "team-canada", "team-usa"},
		},
		{
			PoolID:  "pool-id",
			UserID:  "user-id",
			GroupID: "prediction-group-group-stage-group-a",
			TeamIDs: []string{"team-mexico", "team-canada", "team-invented"},
		},
		{
			PoolID:  "pool-id",
			UserID:  "user-id",
			GroupID: "prediction-group-group-stage-group-a",
			TeamIDs: []string{"team-mexico", "team-canada"},
		},
	}

	for _, input := range tests {
		_, err := service.SaveStandingPrediction(context.Background(), input)
		if !errors.Is(err, domain.ErrInvalidInput) {
			t.Fatalf("SaveStandingPrediction(%#v) error = %v, want ErrInvalidInput", input, err)
		}
	}
}

func TestPredictionServiceSaveStandingPredictionRejectsClosedGroup(t *testing.T) {
	closesAt := time.Date(2026, time.June, 11, 13, 0, 0, 0, time.UTC)
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(context.Context, string, string) (domain.Pool, error) {
			return domain.Pool{ID: "pool-id", TournamentID: "tournament-id", PredictionCloseHoursBefore: 6}, nil
		},
	}, predictionRepositoryStub{
		matches: func(context.Context, string) ([]domain.Match, error) {
			return standingPredictionMatchesStartingAt(closesAt.Add(6 * time.Hour)), nil
		},
	})
	service.now = func() time.Time { return closesAt }

	_, err := service.SaveStandingPrediction(context.Background(), ports.SaveStandingPredictionInput{
		PoolID:  "pool-id",
		UserID:  "user-id",
		GroupID: "prediction-group-group-stage-group-a",
		TeamIDs: []string{"team-mexico", "team-canada", "team-usa"},
	})
	if !errors.Is(err, domain.ErrPredictionClosed) {
		t.Fatalf("err = %v, want ErrPredictionClosed", err)
	}
}

func TestPredictionServiceSaveStandingPredictionRejectsInvalidInput(t *testing.T) {
	service := NewPredictionService(predictionPoolRepositoryStub{}, predictionRepositoryStub{})

	tests := []ports.SaveStandingPredictionInput{
		{},
		{PoolID: "pool-id", UserID: "user-id", GroupID: "group-a", TeamIDs: []string{"team-a"}},
		{PoolID: "pool-id", UserID: "user-id", GroupID: "group-a", TeamIDs: []string{"team-a", " "}},
		{PoolID: "pool-id", UserID: "user-id", GroupID: "group-a", TeamIDs: []string{"team-a", "team-a"}},
	}

	for _, input := range tests {
		_, err := service.SaveStandingPrediction(context.Background(), input)
		if !errors.Is(err, domain.ErrInvalidInput) {
			t.Fatalf("SaveStandingPrediction(%#v) error = %v, want ErrInvalidInput", input, err)
		}
	}
}

func TestPredictionServiceSaveStandingPredictionPropagatesErrors(t *testing.T) {
	repositoryErr := errors.New("repository failed")
	tests := []struct {
		name        string
		pools       ports.PoolRepository
		predictions ports.PredictionRepository
		wantErr     error
	}{
		{
			name: "pool error",
			pools: predictionPoolRepositoryStub{get: func(context.Context, string, string) (domain.Pool, error) {
				return domain.Pool{}, domain.ErrPoolNotFound
			}},
			predictions: predictionRepositoryStub{},
			wantErr:     domain.ErrPoolNotFound,
		},
		{
			name: "invalid closure rule",
			pools: predictionPoolRepositoryStub{get: func(context.Context, string, string) (domain.Pool, error) {
				return domain.Pool{ID: "pool-id", TournamentID: "tournament-id", PredictionCloseHoursBefore: domain.MaxPredictionCloseHoursBefore + 1}, nil
			}},
			predictions: predictionRepositoryStub{},
			wantErr:     domain.ErrInvalidInput,
		},
		{
			name: "matches error",
			pools: predictionPoolRepositoryStub{get: func(context.Context, string, string) (domain.Pool, error) {
				return domain.Pool{ID: "pool-id", TournamentID: "tournament-id", PredictionCloseHoursBefore: 6}, nil
			}},
			predictions: predictionRepositoryStub{matches: func(context.Context, string) ([]domain.Match, error) {
				return nil, repositoryErr
			}},
			wantErr: repositoryErr,
		},
		{
			name: "upsert error",
			pools: predictionPoolRepositoryStub{get: func(context.Context, string, string) (domain.Pool, error) {
				return domain.Pool{ID: "pool-id", TournamentID: "tournament-id", PredictionCloseHoursBefore: 6}, nil
			}},
			predictions: predictionRepositoryStub{
				matches: func(context.Context, string) ([]domain.Match, error) {
					return standingPredictionMatches(), nil
				},
				upsertStanding: func(context.Context, domain.StandingPrediction) (domain.StandingPrediction, error) {
					return domain.StandingPrediction{}, repositoryErr
				},
			},
			wantErr: repositoryErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewPredictionService(tt.pools, tt.predictions)

			_, err := service.SaveStandingPrediction(context.Background(), ports.SaveStandingPredictionInput{
				PoolID:  "pool-id",
				UserID:  "user-id",
				GroupID: "prediction-group-group-stage-group-a",
				TeamIDs: []string{"team-mexico", "team-canada", "team-usa"},
			})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestPredictionServiceListUserStandingPredictions(t *testing.T) {
	now := time.Date(2026, time.June, 11, 12, 0, 0, 0, time.UTC)
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			if id != "pool-id" || userID != "user-id" {
				t.Fatalf("GetByIDForUser = %q/%q, want pool-id/user-id", id, userID)
			}
			return domain.Pool{ID: id}, nil
		},
	}, predictionRepositoryStub{
		listStandings: func(_ context.Context, poolID string, userID string) ([]domain.StandingPrediction, error) {
			if poolID != "pool-id" || userID != "user-id" {
				t.Fatalf("ListStandingsByPoolUser = %q/%q, want pool-id/user-id", poolID, userID)
			}
			return []domain.StandingPrediction{{ID: "standing-id", UpdatedAt: now}}, nil
		},
	})

	predictions, err := service.ListUserStandingPredictions(context.Background(), " pool-id ", " user-id ")
	if err != nil {
		t.Fatalf("ListUserStandingPredictions returned error: %v", err)
	}
	if len(predictions) != 1 || predictions[0].ID != "standing-id" {
		t.Fatalf("unexpected standing predictions: %#v", predictions)
	}
}

func TestPredictionServiceListUserStandingPredictionsErrors(t *testing.T) {
	_, err := NewPredictionService(predictionPoolRepositoryStub{}, predictionRepositoryStub{}).ListUserStandingPredictions(context.Background(), "", "user-id")
	if !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("blank input error = %v, want ErrUnauthorized", err)
	}

	repositoryErr := errors.New("repository failed")
	service := NewPredictionService(predictionPoolRepositoryStub{
		get: func(context.Context, string, string) (domain.Pool, error) {
			return domain.Pool{}, repositoryErr
		},
	}, predictionRepositoryStub{})
	_, err = service.ListUserStandingPredictions(context.Background(), "pool-id", "user-id")
	if !errors.Is(err, repositoryErr) {
		t.Fatalf("pool error = %v, want %v", err, repositoryErr)
	}
}

func assertPredictionStatus(
	t *testing.T,
	status domain.PredictionMatchStatus,
	matchID string,
	predictionID string,
	code domain.PredictionMatchStatusCode,
	hasPrediction bool,
	closed bool,
	hasOfficialResult bool,
	scored bool,
	points int,
) {
	t.Helper()

	if status.MatchID != matchID ||
		status.PredictionID != predictionID ||
		status.Status != code ||
		status.HasPrediction != hasPrediction ||
		status.Closed != closed ||
		status.HasOfficialResult != hasOfficialResult ||
		status.Scored != scored ||
		status.Points != points {
		t.Fatalf("unexpected status: %#v", status)
	}
}

func standingPredictionMatches() []domain.Match {
	return standingPredictionMatchesStartingAt(time.Date(2026, time.June, 12, 19, 0, 0, 0, time.UTC))
}

func standingPredictionMatchesStartingAt(firstStartsAt time.Time) []domain.Match {
	return []domain.Match{
		{
			ID:       "match-1",
			StageID:  "group-stage",
			GroupID:  "group-a",
			StartsAt: firstStartsAt,
			HomeTeam: domain.Team{
				ID: "team-mexico",
			},
			AwayTeam: domain.Team{
				ID: "team-canada",
			},
		},
		{
			ID:       "match-2",
			StageID:  "group-stage",
			GroupID:  "group-a",
			StartsAt: firstStartsAt.Add(24 * time.Hour),
			HomeTeam: domain.Team{
				ID: "team-usa",
			},
			AwayTeam: domain.Team{
				ID: "team-canada",
			},
		},
	}
}
